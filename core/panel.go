package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// PanelUser это состояние абонента, к которому ядро хочет привести панель.
type PanelUser struct {
	Ref      string // идентификатор в панели, пустой, если абонента там ещё нет
	Username string
	// AltUsername это второе имя, под которым абонент может быть в панели: почтовое e<номер> у аккаунта с почтой и
	// Telegram. Панель имя при обновлении не меняет, и привязавший Telegram остаётся под почтовым. Пусто: его нет.
	AltUsername  string
	TgID         int64
	ExpireAt     time.Time
	TrafficBytes int64 // 0 значит без лимита
	Reset        string
	Devices      int // 0 значит без лимита
	Squads       []string
	Enabled      bool
	Description  string
	// StaleDescription это служебная подпись, которую писали прежние версии («worker user <id>»): найденную в панели
	// ровно такой сверка стирает, чужое описание не трогает.
	StaleDescription string
}

// PanelResult это то, что панель знает об абоненте.
type PanelResult struct {
	Ref      string
	SubURL   string
	ExpireAt time.Time
	Enabled  bool
	Devices  int      // лимит устройств в панели, 0 без лимита
	Squads   []string // сквады абонента в панели
	// FirstConnectedAt это первое подключение абонента к серверам. Нулевое время: ни разу не подключался.
	FirstConnectedAt time.Time
	// ConnectKnown говорит, что панель сообщает первое подключение. Ложно у панели без этого поля: о том,
	// подключался ли абонент, судить не по чему.
	ConnectKnown bool
}

// PanelDevice это устройство абонента в панели.
type PanelDevice struct {
	HWID      string
	Platform  string
	Model     string
	UserAgent string // что приложение сообщило о себе; из него ядро выводит название приложения
	CreatedAt time.Time
	UpdatedAt time.Time // последнее подключение; нулевое время, если панель его не отдаёт

	// Name и App ставит ядро: своё имя абонента и приложение из белого списка. Панель их не знает.
	Name string
	App  string
}

// Panel это панель Remnawave глазами ядра. Реализует её пакет panel, в тестах стоит фейк.
// Пользователь под сохранённым идентификатором u.Ref это абонент u, только если совпадает имя, второе имя или
// Telegram ID: панель могли восстановить из копии или сменить на новую, и номер в 3.x мог достаться другому.
type Panel interface {
	// Sync приводит абонента к состоянию u. Повторный вызов с тем же u ничего не меняет. Другого пользователя под
	// u.Ref не трогает: ищет абонента по имени, а нет его, заводит заново.
	Sync(ctx context.Context, u PanelUser) (PanelResult, error)
	// Get читает абонента u по u.Ref. Под ним другой пользователь: ErrNotFound, как будто абонента нет.
	Get(ctx context.Context, u PanelUser) (PanelResult, error)
	Devices(ctx context.Context, ref string) ([]PanelDevice, error)
	DeleteDevice(ctx context.Context, ref, hwid string) error
	ResetDevices(ctx context.Context, ref string) error
	RevokeLink(ctx context.Context, ref string) (PanelResult, error)
	// ResetTraffic обнуляет счётчик израсходованного трафика абонента u: того, кого нашла бы Sync. Нет его: ErrNotFound.
	ResetTraffic(ctx context.Context, u PanelUser) error
	// EachUser читает всех пользователей панели страницами. Только чтение, для импорта.
	EachUser(ctx context.Context, fn func(PanelPage) error) error
}

const gib = 1 << 30

// panelUser собирает состояние абонента в панели из подписки. Пробный период берёт лимиты из настроек,
// перенесённая из панели подписка свой снимок, платная лимиты тарифа. Имя из панели остаётся навсегда,
// чтобы сверка не переименовывала перенесённых пользователей. Описание не пишется: панель может показать его
// абоненту в приложении строкой объявления, а служебная подпись там не нужна. Подпись прежних версий стирается.
func (c *Core) panelUser(s Subscription, u User, t Tariff, now time.Time) PanelUser {
	p := PanelUser{
		Ref:              s.PanelUUID,
		Username:         panelName(u),
		TgID:             u.TgID,
		ExpireAt:         s.EndsAt(),
		Enabled:          s.Live(now) && u.BannedAt.IsZero(),
		StaleDescription: fmt.Sprintf("worker user %d", u.ID),
	}
	if s.Own.Username != "" { // перенесён из панели: имя там остаётся своё
		p.Username = s.Own.Username
	} else if u.TgID != 0 && u.Email != "" {
		p.AltUsername = mailName(u.ID)
	}
	if s.InGrace(now) {
		return c.graceUser(p, s, t)
	}
	if s.Imported {
		p.Reset, p.Squads = s.Own.Reset, s.Own.Squads
		p.TrafficBytes, p.Devices = Limits(s, t)
		p.Squads = keptSquads(p.Squads, s)
		return p
	}
	if s.Trial {
		p.TrafficBytes = c.cfg.Int("trial.traffic_gb") * gib
		p.Devices = int(c.cfg.Int("trial.devices"))
		p.Reset = "NO_RESET"
		p.Squads = c.trialSquads()
		return p
	}
	p.Reset, p.Squads = t.Reset, t.Squads
	p.TrafficBytes, p.Devices = Limits(s, t)
	p.Squads = keptSquads(p.Squads, s)
	return p
}

// keptSquads отдаёт сквады, которые были у абонента в панели до мягкого доступа, если у тарифа своих нет:
// пустой список панель не меняет, и абонент остался бы на скваде мягкого доступа.
func keptSquads(own []string, s Subscription) []string {
	if len(own) == 0 && s.GraceSquadsKept {
		return s.GraceSquads
	}
	return own
}

// Limits это лимиты трафика и устройств платной или перенесённой подписки, 0 значит без лимита.
// Перенесённая берёт снимок из панели, платная лимиты тарифа с докупленным. К безлимиту добавлять
// нечего: 0 так и остаётся «без лимита». Пробный период сюда не относится: его лимиты в настройках.
func Limits(s Subscription, t Tariff) (trafficBytes int64, devices int) {
	if s.Imported {
		return s.Own.TrafficBytes, s.Own.Devices
	}
	trafficBytes, devices = t.TrafficBytes, t.Devices
	if trafficBytes > 0 {
		trafficBytes += s.ExtraTrafficBytes
	}
	if devices > 0 {
		devices += s.ExtraDevices
	}
	return trafficBytes, devices
}

// loadWant читает подписку и собирает по ней состояние абонента в панели.
func (c *Core) loadWant(ctx context.Context, subID int64) (PanelUser, Subscription, error) {
	var want PanelUser
	var sub Subscription
	err := c.store.Tx(ctx, func(tx Tx) error {
		var err error
		if sub, err = tx.Sub(subID); err != nil {
			return err
		}
		u, err := tx.User(sub.UserID)
		if err != nil {
			return err
		}
		var t Tariff
		if !sub.Trial && !sub.Imported {
			if t, err = tx.Tariff(sub.TariffID); err != nil {
				return err
			}
		}
		want = c.panelUser(sub, u, t, c.clock.Now())
		return nil
	})
	return want, sub, err
}

// keepSquads снимает сквады абонента в панели перед тем, как мягкий доступ их заменит. Снимок один на мягкий доступ.
func (c *Core) keepSquads(ctx context.Context, want PanelUser, sub Subscription) error {
	var squads []string
	if sub.PanelUUID != "" {
		got, err := c.panel.Get(ctx, want)
		if err != nil && !errors.Is(err, ErrNotFound) {
			return err
		}
		squads = got.Squads
	}
	return c.store.Tx(ctx, func(tx Tx) error {
		s, err := tx.Sub(sub.ID)
		if err != nil {
			return err
		}
		s.GraceSquads, s.GraceSquadsKept = squads, true
		_, err = tx.SaveSub(s)
		return err
	})
}

// dropKeptSquads стирает снимок сквадов, когда мягкий доступ кончился и панель уже приведена к тарифу.
func (c *Core) dropKeptSquads(ctx context.Context, subID int64) error {
	return c.store.Tx(ctx, func(tx Tx) error {
		s, err := tx.Sub(subID)
		if err != nil || !s.GraceSquadsKept || s.InGrace(c.clock.Now()) {
			return err
		}
		s.GraceSquads, s.GraceSquadsKept = nil, false
		_, err = tx.SaveSub(s)
		return err
	})
}

// syncSub приводит панель к состоянию подписки из базы и запоминает ссылку и идентификатор в панели.
// Состояние читается в момент выполнения, поэтому повтор задачи безопасен.
func (c *Core) syncSub(ctx context.Context, subID int64) error {
	want, sub, err := c.loadWant(ctx, subID)
	if err == nil && sub.InGrace(c.clock.Now()) && !sub.GraceSquadsKept {
		if err = c.keepSquads(ctx, want, sub); err == nil {
			want, sub, err = c.loadWant(ctx, subID)
		}
	}
	if errors.Is(err, ErrNotFound) {
		return nil // подписку удалили, синхронизировать нечего
	}
	if err != nil {
		return err
	}

	res, err := c.panel.Sync(ctx, want)
	if err != nil {
		return err
	}
	if sub.GraceSquadsKept && !sub.InGrace(c.clock.Now()) {
		if err := c.dropKeptSquads(ctx, subID); err != nil {
			return err
		}
	}
	if res.Ref == sub.PanelUUID && res.SubURL == sub.SubURL {
		return nil
	}
	return c.store.Tx(ctx, func(tx Tx) error {
		s, err := tx.Sub(subID)
		if err != nil {
			return err
		}
		first := s.PanelUUID == "" // абонент впервые в панели: позже проверить, подключился ли он
		s.PanelUUID, s.SubURL = res.Ref, res.SubURL
		if _, err = tx.SaveSub(s); err != nil || !first {
			return err
		}
		return c.enqueueConnectCheck(tx, subID, c.clock.Now())
	})
}

// resetGiveUp это после скольких неудачных попыток задача перестаёт ждать сброса счётчика трафика: подписка
// всё равно приводится к состоянию, а админы узнают о сбое.
const resetGiveUp = 5

func runPanelSync(ctx context.Context, c *Core, payload []byte, attempts int) error {
	var t PanelSyncTask
	if err := json.Unmarshal(payload, &t); err != nil {
		return err
	}
	if t.ResetTraffic {
		if err := c.resetTraffic(ctx, t, attempts); err != nil {
			return err
		}
	}
	return c.syncSub(ctx, t.SubID)
}

// resetTraffic обнуляет счётчик трафика до синхронизации, если подписка всё ещё в том положении, ради которого
// сброс ставили: тот же мягкий доступ идёт (вход) или он тот же закончился продлением (выход). Иначе ничего не
// делает. После resetGiveUp неудач сбрасывать перестаёт и зовёт админов.
func (c *Core) resetTraffic(ctx context.Context, t PanelSyncTask, attempts int) error {
	want, sub, err := c.loadWant(ctx, t.SubID)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	same := sub.GraceUntil.Unix() == t.Grace
	if t.Leave {
		same = sub.GraceUntil.IsZero() && sub.GraceEndedAt.Unix() == t.Grace
	}
	if !same || sub.PanelUUID == "" {
		return nil // положение изменилось или абонента в панели ещё нет: сбрасывать нечего
	}
	err = c.panel.ResetTraffic(ctx, want)
	if err == nil || errors.Is(err, ErrNotFound) {
		return nil
	}
	if attempts < resetGiveUp {
		return err
	}
	c.log.Warn("счётчик трафика не сброшен", "sub", sub.ID, "err", c.shortErr(err))
	return c.ReportError(ctx, "admin.traffic_reset_failed", map[string]string{"user_id": itoa(sub.UserID)})
}

// splitList разбирает «a, b,,c» в [a b c].
func splitList(raw string) []string {
	var out []string
	for _, part := range strings.Split(raw, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

// panelName это имя абонента в панели: u<Telegram ID>, а у абонента без Telegram почтовое e<номер>.
// Имя задаётся при создании, при обновлении панель его не меняет: привязавший Telegram остаётся под почтовым
// именем. Подписку в панели находят по её идентификатору, а если он не годится, по имени и по AltUsername.
// У перенесённой подписки имя своё и остаётся.
func panelName(u User) string {
	if u.TgID == 0 {
		return mailName(u.ID)
	}
	return fmt.Sprintf("u%d", u.TgID)
}

// mailName это почтовое имя абонента в панели: e<номер>, не короче трёх знаков, как требует панель: e01-e09,
// дальше e10, e11 и так далее.
func mailName(id int64) string { return fmt.Sprintf("e%02d", id) }
