package core

import (
	"cmp"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"
	"unicode/utf8"
)

// ExtVless это подписка на своём сайте владельца, которая переезжает в бота. Пользователь панели тот же, поэтому
// ссылка, срок и лимиты остаются как были и абоненту ничего не надо переподключать.
type ExtVless struct {
	SiteID    int64 // номер подписки на сайте, сайт по нему отмечает переезд
	TgID      int64
	Ref       string // пользователь панели
	Username  string
	ExpiresAt time.Time
}

// ExtItem это услуга абонента на своём сайте, которую бот только показывает.
type ExtItem struct {
	Title     string
	ExpiresAt time.Time
}

// ExtMoved это подписка, которая переехала при входе абонента, и дни, подаренные за переезд (0: без подарка).
type ExtMoved struct {
	Sub  Subscription
	Gift int
}

// ExtSite это свой сайт владельца. Реализует пакет extsite, в тестах фейк.
type ExtSite interface {
	// On говорит, что связь настроена: есть адрес и ключ.
	On() bool
	// Vless отдаёт подписки, готовые к переезду: все (tgID 0) или одного абонента.
	Vless(ctx context.Context, tgID int64) ([]ExtVless, error)
	// Moved говорит сайту, что подписка переехала: дальше её ведёт бот. Повтор безопасен.
	Moved(ctx context.Context, v ExtVless) error
	// Others отдаёт услуги абонента на сайте и адрес сайта для кнопки.
	Others(ctx context.Context, tgID int64) ([]ExtItem, string, error)
}

const (
	// extSkew это насколько срок на сайте может разойтись со сроком в панели. Больше: на сайте правка, которая
	// ещё не доехала до панели, переезд ждёт следующего круга.
	extSkew = 2 * time.Minute
	// extAskEvery это как часто вход в бота спрашивает сайт об одном абоненте.
	extAskEvery = 10 * time.Minute
	// extAskTimeout держит вход в бота: сайт не ответил, бот идёт дальше без переезда.
	extAskTimeout = 4 * time.Second
	// extOthersTTL это сколько живёт показ услуг абонента на сайте, extOthersPause сколько не спрашивать сайт
	// после ошибки, чтобы кабинет не ждал лежащий сайт на каждом открытии.
	extOthersTTL   = 5 * time.Minute
	extOthersPause = time.Minute
	extOthersWait  = 2 * time.Second
	maxExtRef      = 64
	// extRefMark это общая отметка действия сайта: ref продлевает только одного абонента.
	extRefMark = "ext_grant_ref"
	// extGiftMark это отметка подарка за переезд: дни дарятся абоненту один раз.
	extGiftMark = "ext_gift"
)

var (
	errExtSkew     = errors.New("срок на сайте и в панели разошёлся")
	errExtDisabled = errors.New("пользователь панели отключён")
	errExtTaken    = errors.New("пользователь панели уже у другого абонента бота")
	errExtUser     = errors.New("сайт прислал подписку другого абонента")
	errExtName     = errors.New("имя пользователя панели не совпало с именем на сайте")
)

// extMove это итог переезда одной подписки.
type extMove int

const (
	extSkipped  extMove = iota // у абонента живая подписка бота: подписка остаётся на сайте
	extNew                     // завели подписку
	extReplaced                // подписка заменила пробную или закончившуюся подписку бота
	extAlready                 // переехала раньше, сайт не успел узнать
)

// extState это память связи с сайтом в процессе: когда спрашивали об абоненте и что показывать.
type extState struct {
	mu     sync.Mutex
	asked  map[int64]time.Time
	others map[int64]extOthers
	pause  time.Time
}

type extOthers struct {
	items []ExtItem
	url   string
	at    time.Time
}

func (c *Core) extOn() bool { return c.ext != nil && c.ext.On() }

// ExtPull переносит со своего сайта подписки, готовые к переезду, у тех, кто уже есть в боте. Её зовёт фоновая
// задача. Кого в боте нет, тот переезжает при первом /start: бот не может написать человеку первым, и до входа
// подпиской со сроком и напоминаниями занимается сайт. Одна плохая подписка не останавливает остальные: причина
// в журнале процесса, на следующем круге попытка снова.
func (c *Core) ExtPull(ctx context.Context) (int, error) {
	if !c.extOn() {
		return 0, nil
	}
	list, err := c.ext.Vless(ctx, 0)
	if err != nil {
		return 0, err
	}
	moved := 0
	for _, v := range list {
		if _, err := c.store.UserByTg(ctx, v.TgID); errors.Is(err, ErrNotFound) {
			continue
		} else if err != nil {
			return moved, err
		}
		res, _, err := c.extMove(ctx, v, true)
		if err != nil {
			c.log.Warn("подписка с сайта не переехала", "site_id", v.SiteID, "err", err)
			continue
		}
		if res == extNew || res == extReplaced {
			moved++
		}
	}
	return moved, nil
}

// ExtPullUser переносит подписку абонента при входе в бота, раньше пробного периода: человек с подпиской на сайте
// сразу видит её в боте, а не пробный. Сайт не ответил или переносить нечего: moved ложно, вход идёт как обычно.
func (c *Core) ExtPullUser(ctx context.Context, u User) (ExtMoved, bool, error) {
	if !c.extOn() || u.TgID <= 0 || !c.extMayAsk(u.TgID) {
		return ExtMoved{}, false, nil
	}
	ask, cancel := context.WithTimeout(ctx, extAskTimeout)
	defer cancel()
	list, err := c.ext.Vless(ask, u.TgID)
	if err != nil {
		c.log.Warn("сайт не ответил при входе абонента", "user", u.ID, "err", err)
		return ExtMoved{}, false, nil
	}
	for _, v := range list {
		if v.TgID != u.TgID {
			c.log.Warn("подписка с сайта не переехала", "site_id", v.SiteID, "err", errExtUser)
			continue
		}
		res, gift, err := c.extMove(ctx, v, false)
		if err != nil {
			c.log.Warn("подписка с сайта не переехала", "site_id", v.SiteID, "err", err)
			continue
		}
		if res == extNew || res == extReplaced {
			sub, err := c.store.SubByUser(ctx, u.ID)
			return ExtMoved{Sub: sub, Gift: gift}, err == nil, err
		}
	}
	return ExtMoved{}, false, nil
}

// extMayAsk пускает вопрос сайту об абоненте не чаще extAskEvery.
func (c *Core) extMayAsk(tgID int64) bool {
	now := c.clock.Now()
	c.extMem.mu.Lock()
	defer c.extMem.mu.Unlock()
	if c.extMem.asked == nil || len(c.extMem.asked) > 50_000 {
		c.extMem.asked = map[int64]time.Time{}
	}
	if at, ok := c.extMem.asked[tgID]; ok && now.Sub(at) < extAskEvery {
		return false
	}
	c.extMem.asked[tgID] = now
	return true
}

// extMove переносит одну подписку: пользователь панели берётся как есть, без сквадов (их в панели ведёт панель
// и её ограничители), срок обязан совпасть со сроком на сайте. После записи сайт узнаёт о переезде; не узнал,
// узнает на следующем круге: повторный переезд той же подписки только снова говорит сайту. Второе число это
// дни, подаренные за переезд.
func (c *Core) extMove(ctx context.Context, v ExtVless, notify bool) (extMove, int, error) {
	if v.TgID <= 0 || v.Ref == "" {
		return extSkipped, 0, ErrInvalid
	}
	e, err := c.panel.Entry(ctx, v.Ref)
	if err != nil {
		return extSkipped, 0, err
	}
	// Имя сверяем всегда: номер на сайте мог остаться от панели до восстановления из бэкапа и указывать на
	// другого человека, а срок у него случайно может совпасть.
	switch {
	case v.Username == "" || e.Username != v.Username:
		return extSkipped, 0, errExtName
	case e.Status == panelDisabled:
		return extSkipped, 0, errExtDisabled
	case e.ExpireAt.Sub(v.ExpiresAt).Abs() > extSkew:
		return extSkipped, 0, errExtSkew
	}
	e.TgID, e.Squads = v.TgID, nil
	var res extMove
	var gift int
	err = c.tx(ctx, func(tx Tx) error {
		var err error
		res, gift, err = c.extImport(tx, e, notify, c.clock.Now())
		return err
	})
	if err != nil || res == extSkipped {
		return res, 0, err
	}
	if err := c.ext.Moved(ctx, v); err != nil {
		return res, gift, fmt.Errorf("сайт не принял переезд: %w", err)
	}
	if res != extAlready {
		c.log.Info("подписка с сайта переехала", "site_id", v.SiteID, "ref", v.Ref, "until", e.ExpireAt.Format(time.RFC3339), "gift_days", gift)
	}
	return res, gift, nil
}

// extImport заводит перенесённую подписку в одной транзакции. Подписка у абонента одна: пробную или закончившуюся
// подписку бота заменяет перенесённая, живую платную не трогаем, и подписка остаётся на сайте. Второе число это
// дни, подаренные за переезд (extGift).
func (c *Core) extImport(tx Tx, e PanelEntry, notify bool, now time.Time) (extMove, int, error) {
	if s, err := tx.SubByPanel(e.Ref); err == nil {
		u, err := tx.User(s.UserID)
		if err != nil {
			return extSkipped, 0, err
		}
		if u.TgID != e.TgID {
			return extSkipped, 0, errExtTaken
		}
		return extAlready, 0, nil
	} else if !errors.Is(err, ErrNotFound) {
		return extSkipped, 0, err
	}
	res := extNew
	u, err := tx.UserByTg(e.TgID)
	if errors.Is(err, ErrNotFound) {
		u, err = createUserTx(tx, e.TgID, "", cmp.Or(c.cfg.String("lang.default"), "ru"), "", now)
	}
	if err != nil {
		return extSkipped, 0, err
	}
	sub := importedSub(u.ID, e.ExpireAt, true, now)
	old, err := tx.SubByUser(u.ID)
	switch {
	case errors.Is(err, ErrNotFound):
	case err != nil:
		return extSkipped, 0, err
	case old.NextTariffID != 0 || old.AfterTariffID != 0:
		// ждущая смена тарифа уже оплачена: заменить подписку значило бы потерять деньги абонента
		c.log.Info("подписка с сайта остаётся на сайте: у подписки бота ждёт оплаченная смена тарифа", "user", u.ID)
		return extSkipped, 0, nil
	case !old.Trial && old.Live(now):
		c.log.Info("подписка с сайта остаётся на сайте: у абонента живая подписка бота", "user", u.ID)
		return extSkipped, 0, nil
	default:
		sub.ID, sub.CreatedAt, res = old.ID, old.CreatedAt, extReplaced
	}
	sub.PanelUUID, sub.SubURL = e.Ref, e.SubURL
	sub.Own = PanelLimits{Username: e.Username, TrafficBytes: e.TrafficBytes, Devices: e.Devices, Reset: e.Reset}
	gift, err := c.extGift(tx, u.ID, &sub, now)
	if err != nil {
		return extSkipped, 0, err
	}
	if sub.ID, err = tx.SaveSub(sub); err != nil {
		return extSkipped, 0, err
	}
	// Подаренные дни панель узнаёт задачей синхронизации; без подарка срок в панели и так верный.
	if gift > 0 {
		if err := enqueueSync(tx, sub.ID, now); err != nil {
			return extSkipped, 0, err
		}
	}
	// Пробный период тому, кто уже платил на сайте, не положен.
	if err := tx.SetTrialUsed(u.ID); err != nil {
		return extSkipped, 0, err
	}
	if !notify {
		return res, gift, nil
	}
	task := NotifyTask{UserID: u.ID, Key: "notify.ext_moved", Vars: map[string]string{"until": sub.ExpiresAt.Format("02.01.2006")}}
	if gift > 0 {
		task.Key, task.Vars["days"] = "notify.ext_moved_gift", strconv.Itoa(gift)
	}
	return res, gift, enqueueNotify(tx, task, now)
}

// extGift дарит дни за переезд с сайта (ext.gift_days) к сроку перенесённой подписки. Абоненту подарок один раз,
// сколько бы подписок ни переезжало и что бы ни случилось с ними потом.
func (c *Core) extGift(tx Tx, userID int64, sub *Subscription, now time.Time) (int, error) {
	days := int(c.cfg.Int("ext.gift_days"))
	if days <= 0 {
		return 0, nil
	}
	first, err := tx.AddNotice(userID, extGiftMark, "moved", now)
	if err != nil || !first {
		return 0, err
	}
	sub.addFreeDays(days, now)
	return days, nil
}

// ExtAuth проверяет запрос сайта к боту: ключ связи и адрес сервера сайта. Пустой ключ или адрес: связи нет,
// никого не пускаем.
func (c *Core) ExtAuth(key, ip string) bool {
	sec, ok := c.cfg.(interface{ Secret(string) string })
	if !ok {
		return false
	}
	want, wantIP := sec.Secret("ext.key"), c.cfg.String("ext.ip")
	if want == "" || wantIP == "" || key == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(key), []byte(want)) == 1 && ip == wantIP
}

// ExtGrant продлевает подписку абонента по просьбе сайта: например, человек активировал на сайте ключ продления,
// а подписка уже переехала в бота. ref это номер действия на сайте: повтор с тем же ref ничего не добавляет и
// отдаёт подписку как есть, тот же ref у другого абонента это ErrPromoUsed (сайт не дождался ответа и отдал ключ
// второму человеку, а дни уже у первого). Пускать сюда можно только после ExtAuth.
func (c *Core) ExtGrant(ctx context.Context, tgID int64, days int, ref string) (Subscription, error) {
	if tgID <= 0 || days < 1 || days > maxGrantDays || ref == "" || len(ref) > maxExtRef || !utf8.ValidString(ref) {
		return Subscription{}, ErrInvalid
	}
	sum := sha256.Sum256([]byte(ref))
	key := "ext_" + hex.EncodeToString(sum[:20])
	var out Subscription
	err := c.tx(ctx, func(tx Tx) error {
		now := c.clock.Now()
		u, err := tx.UserByTg(tgID)
		if errors.Is(err, ErrNotFound) {
			return ErrNoSub
		}
		if err != nil {
			return err
		}
		if err := seen(tx, u.ID, "ext_grant", key); err != nil {
			return err
		}
		if used, err := tx.HasNotice(0, extRefMark, key); err != nil {
			return err
		} else if used {
			return ErrPromoUsed
		}
		sub, err := tx.SubByUser(u.ID)
		if errors.Is(err, ErrNotFound) {
			return ErrNoSub
		}
		if err != nil {
			return err
		}
		fromGrace := sub.addFreeDays(days, now)
		if _, err := tx.SaveSub(sub); err != nil {
			return err
		}
		if err := syncRenewed(tx, sub, fromGrace, now); err != nil {
			return err
		}
		vars := map[string]string{"days": strconv.Itoa(days), "until": sub.ExpiresAt.Format("02.01.2006")}
		if err := enqueueNotify(tx, NotifyTask{UserID: u.ID, Key: "notify.ext_days", Vars: vars}, now); err != nil {
			return err
		}
		out = sub
		if _, err := tx.AddNotice(0, extRefMark, key, now); err != nil {
			return err
		}
		return claim(tx, u.ID, "ext_grant", key, now)
	})
	if errors.Is(err, errReplayed) {
		u, err := c.store.UserByTg(ctx, tgID)
		if err != nil {
			return Subscription{}, err
		}
		return c.store.SubByUser(ctx, u.ID)
	}
	if err == nil {
		c.log.Info("сайт продлил подписку", "user", out.UserID, "days", days)
	}
	return out, err
}

// ExtOthers отдаёт услуги абонента на своём сайте для показа в Mini App и адрес сайта. Ответ сайта живёт
// extOthersTTL; сайт не ответил: показываем, что было, а следующую минуту сайт не спрашиваем.
func (c *Core) ExtOthers(ctx context.Context, userID int64) ([]ExtItem, string) {
	if !c.extOn() {
		return nil, ""
	}
	u, err := c.store.User(ctx, userID)
	if err != nil || u.TgID <= 0 {
		return nil, ""
	}
	now := c.clock.Now()
	c.extMem.mu.Lock()
	got, ok := c.extMem.others[userID]
	paused := now.Before(c.extMem.pause)
	c.extMem.mu.Unlock()
	if (ok && now.Sub(got.at) < extOthersTTL) || paused {
		return got.items, got.url
	}
	ask, cancel := context.WithTimeout(ctx, extOthersWait)
	defer cancel()
	items, url, err := c.ext.Others(ask, u.TgID)
	c.extMem.mu.Lock()
	defer c.extMem.mu.Unlock()
	if err != nil {
		c.log.Warn("сайт не отдал услуги абонента", "user", userID, "err", err)
		c.extMem.pause = now.Add(extOthersPause)
		return got.items, got.url
	}
	if c.extMem.others == nil || len(c.extMem.others) > 50_000 {
		c.extMem.others = map[int64]extOthers{}
	}
	live := make([]ExtItem, 0, len(items))
	for _, it := range items {
		if it.ExpiresAt.After(now) {
			live = append(live, it)
		}
	}
	c.extMem.others[userID] = extOthers{items: live, url: url, at: now}
	return live, url
}
