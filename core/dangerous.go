package core

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/32-Enterprise/worker/settings"
	"slices"
	"time"
)

// ConfigWriter это запись настроек. Нужна ядру только для опасных действий: смены ключей и токена.
type ConfigWriter interface {
	PrepareSecret(key, raw string) (settings.Change, error)
	Apply(ch settings.Change)
	IsSecret(key string) bool
}

// TelegramAPI это то, что ядру нужно от Telegram при смене токена бота. Реализует бот.
type TelegramAPI interface {
	// CheckToken спрашивает Telegram, рабочий ли токен (метод getMe).
	CheckToken(ctx context.Context, token string) error
	// SetWebhook ставит вебхук на новый токен.
	SetWebhook(ctx context.Context, token string) error
	// TokenChanged зовётся после сохранения нового токена: снять вебхук у старого бота, перезапустить опрос, узнать имя.
	TokenChanged(ctx context.Context, token string)
}

type secretPayload struct {
	Key string `json:"key"`
}

type adminPayload struct {
	TgID  int64  `json:"tg_id"`
	Perms []Perm `json:"perms,omitempty"`
	Hash  string `json:"hash,omitempty"`
}

// request создаёт подтверждение опасного действия для владельца. Само действие выполнится после «Да».
// Заявка и запись в журнал идут через asAdmin: право автора p проверяется в той же транзакции.
func (c *Core) request(ctx context.Context, actor Actor, p Perm, kind string, payload any, vars map[string]string, secret string) (Pending, error) {
	return c.requestPreview(ctx, actor, p, kind, payload, vars, secret, nil)
}

// requestPreview как request, но перед кнопками владелец получает сообщение так, как его увидят абоненты.
func (c *Core) requestPreview(ctx context.Context, actor Actor, p Perm, kind string, payload any, vars map[string]string, secret string, preview *Preview) (Pending, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return Pending{}, err
	}
	// Хвост ключа нужен только в сообщении владельцу. В журнал действий, который хранится вечно, он не идёт.
	logged := map[string]string{}
	for k, v := range vars {
		if k != "tail" {
			logged[k] = v
		}
	}
	var cf Confirm
	err = c.asAdmin(ctx, actor, p, "request:"+kind, func(tx Tx, _ Admin, now time.Time) (string, map[string]string, error) {
		var err error
		if cf, err = c.newConfirm(tx, c.owner, actor.tg, kind, body, requestVars(ctx, actor, vars), preview, now); err != nil {
			return "", nil, err
		}
		return itoa(cf.ID), logged, nil
	})
	if err == nil && secret != "" {
		c.secrets.put(cf.ID, secret, cf.ExpiresAt, c.clock.Now())
	}
	if err != nil {
		return Pending{}, err
	}
	return pendingOf(cf), nil
}

// requestVars дополняет сообщение владельцу: кто просит и с какого IP. Владелец видит, на что жмёт «Да».
func requestVars(ctx context.Context, actor Actor, vars map[string]string) map[string]string {
	out := map[string]string{"by": itoa(actor.tg), "ip": ipOf(ctx)}
	for k, v := range vars {
		out[k] = v
	}
	return out
}

// tail отдаёт последние 4 символа длинного секрета: по ним владелец узнаёт свой ключ.
func tail(v string) string {
	r := []rune(v)
	if len(r) < 16 {
		return ""
	}
	return string(r[len(r)-4:])
}

// RequestSecret просит сменить секретную настройку (ключ кассы, секрет вебхука). Только владелец,
// и только после его «Да» в Telegram: угнанная сессия одна ключ не поменяет.
func (c *Core) RequestSecret(ctx context.Context, actor Actor, key, value string) (Pending, error) {
	if _, err := c.readAs(ctx, actor, PermOwner, "secret:"+key); err != nil {
		return Pending{}, err
	}
	if err := settingElsewhere(key); err != nil {
		return Pending{}, err
	}
	return c.requestSecret(ctx, actor, key, value)
}

// requestSecret это заявка на секрет после проверки права: её зовёт и правка настройки владельцем.
func (c *Core) requestSecret(ctx context.Context, actor Actor, key, value string) (Pending, error) {
	w, ok := c.cfg.(ConfigWriter)
	if !ok || !w.IsSecret(key) || value == "" {
		return Pending{}, ErrInvalid
	}
	return c.request(ctx, actor, PermOwner, "secret", secretPayload{Key: key}, map[string]string{"key": key, "tail": tail(value)}, value)
}

// RequestBotToken просит заменить токен бота. Новый токен сначала проверяется в Telegram:
// неверный не сохраняется, бот продолжает работать на старом.
func (c *Core) RequestBotToken(ctx context.Context, actor Actor, token string) (Pending, error) {
	if _, err := c.readAs(ctx, actor, PermOwner, "bot_token"); err != nil {
		return Pending{}, err
	}
	// Токен уходит в адрес запроса к Telegram и может оказаться в тексте ошибки: в фильтр журнала его кладём заранее.
	c.rememberSecret(token)
	if c.telegram == nil || c.telegram.CheckToken(ctx, token) != nil {
		return Pending{}, ErrBadToken
	}
	return c.request(ctx, actor, PermOwner, "bot_token", struct{}{}, map[string]string{"tail": tail(token)}, token)
}

// RequestAddHelper просит добавить помощника с правами и паролем. Пароль хэшируется сразу,
// в подтверждении лежит только хэш. Повторное добавление того же помощника меняет ему пароль и права
// и закрывает его открытые сессии.
func (c *Core) RequestAddHelper(ctx context.Context, actor Actor, helperTg int64, perms []Perm, password string) (Pending, error) {
	if _, err := c.readAs(ctx, actor, PermOwner, "admins.add"); err != nil {
		return Pending{}, err
	}
	if helperTg <= 0 || c.isOwner(helperTg) || len([]rune(password)) < minPassword || len(perms) == 0 {
		return Pending{}, ErrInvalid
	}
	for _, p := range perms {
		if !slices.Contains(HelperPerms, p) {
			return Pending{}, ErrInvalid
		}
	}
	return c.request(ctx, actor, PermOwner, "add_admin", adminPayload{TgID: helperTg, Perms: perms, Hash: hashPassword(password)},
		map[string]string{"admin": itoa(helperTg)}, "")
}

// RequestRemoveHelper просит отключить помощника. Все его сессии закрываются.
func (c *Core) RequestRemoveHelper(ctx context.Context, actor Actor, helperTg int64) (Pending, error) {
	if _, err := c.readAs(ctx, actor, PermOwner, "admins.remove"); err != nil {
		return Pending{}, err
	}
	return c.request(ctx, actor, PermOwner, "remove_admin", adminPayload{TgID: helperTg}, map[string]string{"admin": itoa(helperTg)}, "")
}

// action это внешнее опасное действие: какое право нужно автору и кто его выполняет. fn выполняется сразу после «Да».
// У долгого действия (импорт, переезд) вместо fn есть start: он сразу проверяет, можно ли начать, а работа идёт
// в фоне (runLong).
type action struct {
	perm  Perm
	fn    func(ctx context.Context, payload []byte) error
	start func(ctx context.Context, payload []byte) (longWork, error)
}

// actionPayload это запрос внешнего действия: кто просит и с чем. Автор нужен, чтобы после «Да»
// проверить его права ещё раз: за 2 минуты помощника могли отключить.
type actionPayload struct {
	By   int64           `json:"by"`
	Data json.RawMessage `json:"data"`
}

// maxDetails это предел текста действия. Владелец видит в Telegram всё, что подтверждает, без обрезки,
// а длиннее сообщение Telegram не уместит.
const maxDetails = 3000

// OnApproved подключает исполнителя для опасного действия, которое ядро само не делает
// (выгрузка базы, рассылка всем), и право, которое нужно, чтобы его попросить. Зовётся при старте.
func (c *Core) OnApproved(kind string, perm Perm, fn func(ctx context.Context, payload []byte) error) {
	c.actions[kind] = action{perm: perm, fn: fn}
}

// RequestAction просит владельца подтвердить внешнее опасное действие (выгрузка базы, рассылка всем).
// Владелец видит данные действия целиком: что видит, то и подтверждает. Действие с сообщением абонентам
// (previewer) владелец получает ещё и таким, каким его увидят абоненты.
func (c *Core) RequestAction(ctx context.Context, actor Actor, kind string, payload any) (Pending, error) {
	act, ok := c.actions[kind]
	if !ok {
		return Pending{}, ErrInvalid
	}
	if _, err := c.readAs(ctx, actor, act.perm, kind); err != nil {
		return Pending{}, err
	}
	return c.requestAction(ctx, actor, kind, payload)
}

// requestAction это заявка на внешнее действие после проверки права: её зовут сценарии, которые уже проверили
// право своим действием (правка тарифа, текста, настройки). Право автора ещё раз проверяет asAdmin заявки.
func (c *Core) requestAction(ctx context.Context, actor Actor, kind string, payload any) (Pending, error) {
	act, ok := c.actions[kind]
	if !ok {
		return Pending{}, ErrInvalid
	}
	data, err := marshalPlain(payload)
	if err != nil {
		return Pending{}, err
	}
	details := string(data)
	if len([]rune(details)) > maxDetails {
		// Значение заявки хранится целиком, а в сообщении владельцу только начало и длина. Предел относится к сообщению.
		var what, value string
		switch p := payload.(type) {
		case textPayload:
			what, value = p.Key+" "+p.Lang, p.Value
		case maintenancePayload: // целиком текст идёт владельцу следом, отдельным сообщением (preview)
			what, value = "текст техработ", p.Text
		default:
			return Pending{}, ErrTooLong
		}
		r := []rune(value)
		details = fmt.Sprintf("%s: %s … (всего %d знаков)", what, string(r[:min(len(r), maxTextPreview)]), len(r))
	}
	var preview *Preview
	if p, ok := payload.(previewer); ok {
		pv := p.preview()
		preview = &pv
	}
	return c.requestPreview(ctx, actor, act.perm, kind, actionPayload{By: actor.tg, Data: data}, map[string]string{"details": details}, "", preview)
}

// previewer это данные действия, которое уходит абонентам сообщением. Владелец видит это сообщение перед «Да».
type previewer interface {
	preview() Preview
}

// maxTextPreview это сколько знаков правки текста видно в сообщении владельцу, если правка длинная.
const maxTextPreview = 1500

// marshalPlain пишет JSON без экранирования <, > и &: владелец видит текст так, как он будет у абонента.
func marshalPlain(v any) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(b.Bytes(), "\n"), nil
}

// saveSecret записывает подтверждённый секрет: строка в базе и запись в журнал одной транзакцией, потом кэш.
// В журнале только имя ключа.
func (c *Core) saveSecret(ctx context.Context, w ConfigWriter, key, value string) error {
	return c.saveSecrets(ctx, w, key, [2]string{key, value})
}

// saveSecrets записывает несколько секретов одной транзакцией с одной записью журнала (target), потом кэш
// в том же порядке, в каком они перечислены.
func (c *Core) saveSecrets(ctx context.Context, w ConfigWriter, target string, kv ...[2]string) error {
	chs := make([]settings.Change, 0, len(kv))
	for _, p := range kv {
		ch, err := w.PrepareSecret(p[0], p[1])
		if err != nil {
			return settingErr(err)
		}
		chs = append(chs, ch)
	}
	err := c.asAdmin(ctx, c.ownerActor(), PermOwner, "secret.set", func(tx Tx, _ Admin, now time.Time) (string, map[string]string, error) {
		for _, ch := range chs {
			var err error
			if ch.Delete {
				err = tx.DeleteSetting(ch.Key)
			} else {
				err = tx.SaveSetting(ch.Key, ch.Stored, now)
			}
			if err != nil {
				return target, nil, err
			}
		}
		return target, nil, nil
	})
	if err == nil {
		for _, ch := range chs {
			w.Apply(ch)
		}
	}
	return err
}

func (c *Core) execute(ctx context.Context, cf Confirm, now time.Time) error {
	switch cf.Kind {
	case "secret":
		var p secretPayload
		if err := json.Unmarshal(cf.Payload, &p); err != nil {
			return err
		}
		value, ok := c.secrets.take(cf.ID, now)
		w, can := c.cfg.(ConfigWriter)
		if !ok || !can {
			return ErrConfirmGone
		}
		c.rememberSecret(value)
		if p.Key == "yookassa.secret_key" {
			// ЮKassa шлёт пару «магазин:ключ» в Basic: в журнал она попадает целиком, поэтому пара тоже в фильтре.
			c.rememberSecret(c.cfg.String("yookassa.shop_id") + ":" + value)
		}
		return c.saveSecret(ctx, w, p.Key, value)
	case "bot_token":
		token, ok := c.secrets.take(cf.ID, now)
		w, can := c.cfg.(ConfigWriter)
		if !ok || !can || c.telegram == nil {
			return ErrConfirmGone
		}
		c.rememberSecret(token)
		if err := c.telegram.SetWebhook(ctx, token); err != nil {
			// Текст ошибки может содержать адрес с токеном: наружу только код, подробности в журнал через фильтр.
			c.log.Error("вебхук на новый токен не поставлен", "err", err)
			return ErrBadToken
		}
		// Отпечаток окружения той же транзакцией и раньше токена в кэше: процесс не выбирает между новым токеном
		// и старым отпечатком ни на миг (settings.BotToken).
		if err := c.saveSecrets(ctx, w, "bot.token", [2]string{settings.KeyBotTokenEnv, c.envMark}, [2]string{"bot.token", token}); err != nil {
			return err
		}
		c.telegram.TokenChanged(ctx, token)
		return nil
	case "add_admin", "remove_admin":
		var p adminPayload
		if err := json.Unmarshal(cf.Payload, &p); err != nil {
			return err
		}
		return c.tx(ctx, func(tx Tx) error { return c.changeAdmin(tx, cf.Kind, p, now) })
	case "add_read_key":
		return c.addReadKey(ctx, cf, now)
	}
	act, ok := c.actions[cf.Kind]
	if !ok {
		return ErrInvalid
	}
	data, err := c.approvedData(ctx, cf, act)
	if err != nil {
		return err
	}
	return act.fn(ctx, data)
}

// approvedData это данные внешнего действия из заявки. За время до «Да» автора могли лишить права или отключить:
// право проверяется заново, отказ в журнал.
func (c *Core) approvedData(ctx context.Context, cf Confirm, act action) ([]byte, error) {
	var p actionPayload
	if err := json.Unmarshal(cf.Payload, &p); err != nil {
		return nil, err
	}
	if _, err := c.readAs(ctx, actorOf(p.By), act.perm, cf.Kind); err != nil {
		return nil, err
	}
	return p.Data, nil
}

// rememberSecret добавляет новый секрет в фильтр журнала до того, как с ним что-то случится.
func (c *Core) rememberSecret(v string) {
	if c.filter != nil {
		c.filter.Add(v)
	}
}

func (c *Core) changeAdmin(tx Tx, kind string, p adminPayload, now time.Time) error {
	if kind == "remove_admin" {
		a, err := tx.Admin(p.TgID)
		if err != nil {
			return err
		}
		a.DisabledAt = now
		if err := tx.SaveAdmin(a); err != nil {
			return err
		}
		return tx.CloseAdminSessions(p.TgID, now)
	}
	if err := tx.SaveAdmin(Admin{TgID: p.TgID, PassHash: p.Hash, Perms: p.Perms, CreatedAt: now}); err != nil {
		return err
	}
	// Сессии, открытые с прежним паролем и правами, закрываются той же транзакцией.
	return tx.CloseAdminSessions(p.TgID, now)
}
