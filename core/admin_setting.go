package core

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/32-Enterprise/worker/settings"
)

// ConfigAdmin это настройки глазами админки: список, проверка, запись и сброс. Реализует его пакет settings.
type ConfigAdmin interface {
	Validate(key, raw string) error
	// PrepareSet, PrepareSecret и PrepareReset проверяют и готовят запись, ничего не меняя. Ядро пишет её своей
	// транзакцией вместе с журналом, после коммита зовёт Apply.
	PrepareSet(key, raw string) (settings.Change, error)
	PrepareSecret(key, raw string) (settings.Change, error)
	PrepareReset(key string) (settings.Change, error)
	Apply(ch settings.Change)
	Current(key string) (value string, changed bool)
	Masked(key string) settings.Masked
}

// SettingResult это итог правки настройки. Pending значит, что настройка секретная или денежная: она применится
// только после «Да» владельца в Telegram (заявка ConfirmID до ExpiresAt), до тех пор действует старое значение.
type SettingResult struct {
	Pending   bool
	ConfirmID int64
	ExpiresAt time.Time
}

func settingWaits(p Pending) SettingResult {
	return SettingResult{Pending: true, ConfirmID: p.ID, ExpiresAt: p.ExpiresAt}
}

// settingPayload это то, что владелец подтверждает кнопкой «Да»: настройка и новое значение (или сброс).
// Items это несколько настроек одной правкой (SetSettings): применяются все вместе одной транзакцией.
type settingPayload struct {
	Key   string           `json:"key,omitempty"`
	Value string           `json:"value,omitempty"`
	Reset bool             `json:"reset,omitempty"`
	Items []settingPayload `json:"items,omitempty"`
}

func (c *Core) configAdmin() (ConfigAdmin, error) {
	cfg, ok := c.cfg.(ConfigAdmin)
	if !ok {
		return nil, ErrInternal
	}
	return cfg, nil
}

// settingErr делает из ошибки настроек ответ админу: что не так, без самого значения.
func settingErr(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, settings.ErrUnknownKey):
		return ErrNotFound
	}
	// Пояснение ядро собирает из типа настройки или подсказки её проверки, а подсказка у settings только константой:
	// значения настройки (оно может быть секретом) в ответе нет.
	var bad *settings.BadValue
	switch {
	case !errors.As(err, &bad):
		return err
	case bad.Hint != "":
		return WithDetail(ErrBadSetting, bad.Hint)
	}
	return WithDetail(ErrBadSetting, "нужен тип "+bad.Kind.String())
}

// SetSetting меняет настройку. Только владелец. Значение проверяется по типу и своей проверке настройки.
// Обычная настройка применяется сразу и пишется в журнал. Секретная идёт через RequestSecret, денежная и
// admin.allow_ips через RequestAction: применяются после «Да» владельца, до того действует старое значение.
func (c *Core) SetSetting(ctx context.Context, actor Actor, key, value string) (SettingResult, error) {
	return c.changeSetting(ctx, actor, settingPayload{Key: key, Value: value})
}

// ResetSetting возвращает настройку к умолчанию. Только владелец. Сброс секретной и денежной настройки тоже
// ждёт «Да».
func (c *Core) ResetSetting(ctx context.Context, actor Actor, key string) (SettingResult, error) {
	return c.changeSetting(ctx, actor, settingPayload{Key: key, Reset: true})
}

func (c *Core) changeSetting(ctx context.Context, actor Actor, p settingPayload) (SettingResult, error) {
	var res SettingResult
	cfg, err := c.configAdmin()
	if err != nil {
		return res, err
	}
	if _, err := c.readAs(ctx, actor, PermOwner, "setting.set"); err != nil {
		return res, err
	}
	def, ok := settingDef(p.Key)
	if !ok {
		return res, ErrNotFound
	}
	if err := settingElsewhere(p.Key); err != nil {
		return res, err
	}
	if !p.Reset {
		if err := cfg.Validate(p.Key, p.Value); err != nil {
			return res, settingErr(err)
		}
	}
	if err := c.checkLinked(p, c.cfg); err != nil {
		return res, err
	}
	var wait Pending
	switch {
	case def.Secret && !p.Reset:
		wait, err = c.requestSecret(ctx, actor, p.Key, p.Value)
		res = settingWaits(wait)
	case settings.NeedsConfirm(p.Key):
		wait, err = c.requestAction(ctx, actor, "setting", p)
		res = settingWaits(wait)
	default:
		err = c.applySettings(ctx, actor, cfg, []settingPayload{p})
	}
	if err != nil {
		return SettingResult{}, err
	}
	return res, nil
}

// checkLinked проверяет настройку вместе с теми, от которых она зависит: касса без ключей, минимум кассы больше
// максимума, мягкий доступ без сквада, режим Mini App без раздела, вид «Свой» без источника, почта без шифрования
// с чужим сервером. Связанные настройки
// читаются из cfg: сохранённые или, при правке нескольких сразу, какими они станут.
func (c *Core) checkLinked(p settingPayload, cfg Config) error {
	if err := c.checkGatewayKeys(p); err != nil {
		return err
	}
	if err := checkGatewayLimits(p, cfg); err != nil {
		return err
	}
	if err := c.checkGraceSquads(p, cfg); err != nil {
		return err
	}
	if err := c.checkBotMode(p, cfg); err != nil {
		return err
	}
	if err := c.checkDesign(p, cfg); err != nil {
		return err
	}
	if err := c.checkMailSecurity(p, cfg); err != nil {
		return err
	}
	// Тему «Безопасность» выключить нельзя ни здесь, ни в чужой проверке: о входах и смене ключей владелец знает всегда.
	if p.Key == "notify.security" && !p.Reset && p.Value != "true" {
		return WithDetail(ErrBadSetting, "тему безопасности выключить нельзя")
	}
	return nil
}

// settingElsewhere не пускает общим путём настроек то, что меняет своё действие. bot.token меняет только
// RequestBotToken, который проверяет его в Telegram и после «Да» ставит вебхук: сохранённый без вебхука токен
// выключил бы бота. app.design_sha ставит только «Сделать активным»: архив с таким sha должен быть в базе.
// setup.done и setup.checked_at ставит только первая настройка: кнопка «Скрыть настройку» и проверка бота.
func settingElsewhere(key string) error {
	switch key {
	case "bot.token":
		return ErrTokenOnBotScreen
	case "app.design_sha":
		return ErrDesignShaElsewhere
	case "setup.done", "setup.checked_at":
		return ErrSetupElsewhere
	}
	return nil
}

// settingDef находит настройку в реестре.
func settingDef(key string) (settings.Def, bool) {
	for _, d := range settings.Registry() {
		if d.Key == key {
			return d, true
		}
	}
	return settings.Def{}, false
}

// applySetting пишет настройку в транзакцию и отдаёт, что писать в журнал: прежнее и новое значение. Значение
// секрета в журнал не попадает.
func (c *Core) applySetting(tx Tx, cfg ConfigAdmin, p settingPayload, now time.Time, res *ownerResult) error {
	if p.Key == "yookassa.shop_id" && !p.Reset {
		// Сменился магазин: пара «магазин:ключ» для Basic меняется, новую тоже вычищаем из журнала.
		if sec, ok := c.cfg.(interface{ Secret(string) string }); ok {
			c.rememberSecret(p.Value + ":" + sec.Secret("yookassa.secret_key"))
		}
	}
	def, _ := settingDef(p.Key)
	old, _ := cfg.Current(p.Key)
	var ch settings.Change
	var err error
	switch {
	case p.Reset:
		ch, err = cfg.PrepareReset(p.Key)
	case def.Secret:
		return ErrInvalid // секрет меняет только RequestSecret
	default:
		ch, err = cfg.PrepareSet(p.Key, p.Value)
	}
	if err != nil {
		return settingErr(err)
	}
	if err := c.writeChange(tx, cfg, ch, now, res); err != nil {
		return err
	}
	res.Target, res.Details = p.Key, map[string]string{"old": old, "new": ch.Value}
	if def.Secret {
		res.Details = map[string]string{"reset": "true"}
	}
	return nil
}

// onSettingApproved выполняет настройку, которую владелец подтвердил кнопкой «Да». Пока заявка ждала, связанные
// настройки могли поменяться: правка проверяется с ними заново.
func (c *Core) onSettingApproved(ctx context.Context, payload []byte) error {
	var p settingPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		return err
	}
	cfg, err := c.configAdmin()
	if err != nil {
		return err
	}
	if len(p.Items) > 0 {
		return c.onSettingsApproved(ctx, cfg, p.Items)
	}
	// Каждая настройка ждёт своего «Да», и за это время могли сохранить связанную: проверка повторяется по тому,
	// что сохранено сейчас, как у правки нескольких сразу.
	if err := c.checkLinked(p, c.cfg); err != nil {
		return err
	}
	return c.applySettings(ctx, c.ownerActor(), cfg, []settingPayload{p})
}

// SettingInfo это настройка для экрана: описание, умолчание, текущее значение (у секрета маска).
type SettingInfo struct {
	Key     string
	Kind    string
	Group   string
	Desc    string
	Default string
	Value   string // у секрета маска: ••••1a2b
	Changed bool
	Secret  bool
	Confirm bool              // меняется только через «Да» владельца
	Restart bool              // новое значение действует после перезапуска службы
	Screen  string            // экран админки, где настройку правят; пусто: общие «Настройки»
	Choices []settings.Choice // варианты настройки-выбора
	When    string            // «ключ=значение»: настройка действует только при таком значении выбора
	Forced  string            // значение, которое действует вместо Value (app.miniapp в режиме Mini App), пусто: Value
}

// maskText показывает секрет маской: четыре точки и последние 4 символа длинного секрета.
func maskText(m settings.Masked) string {
	if !m.IsSet {
		return ""
	}
	return "••••" + m.Last4
}

// SettingList отдаёт все настройки реестра для экрана. Только владелец. Секреты только маской.
func (c *Core) SettingList(ctx context.Context, actor Actor) ([]SettingInfo, error) {
	cfg, err := c.configAdmin()
	if err != nil {
		return nil, err
	}
	if _, err := c.readAs(ctx, actor, PermOwner, "setting.list"); err != nil {
		return nil, err
	}
	var out []SettingInfo
	for _, d := range settings.Registry() {
		v, changed := cfg.Current(d.Key)
		if d.Secret {
			v = maskText(cfg.Masked(d.Key))
		}
		out = append(out, SettingInfo{Key: d.Key, Kind: d.Kind.String(), Group: d.Group, Desc: d.Desc, Default: d.Default,
			Value: v, Changed: changed, Secret: d.Secret, Confirm: settings.NeedsConfirm(d.Key), Restart: d.Restart, Screen: d.Screen,
			Choices: d.Choices, When: d.When, Forced: c.forcedSetting(d.Key)})
	}
	return out, nil
}

// AllowAllAdminIPs сбрасывает список адресов админки (admin.allow_ips). Его зовёт только команда на сервере
// `worker admin allow-all`: владелец, запершийся своим списком, не может войти в админку, а из админки
// сброс идёт через «Да». Запись о сбросе идёт в журнал действий от имени владельца.
func (c *Core) AllowAllAdminIPs(ctx context.Context) error {
	cfg, err := c.configAdmin()
	if err != nil {
		return err
	}
	return c.ownerAction(ctx, c.ownerActor(), "admin.allow_all", func(tx Tx, now time.Time, res *ownerResult) error {
		old, _ := cfg.Current("admin.allow_ips")
		ch, err := cfg.PrepareReset("admin.allow_ips")
		if err != nil {
			return err
		}
		res.Target, res.Details = "admin.allow_ips", map[string]string{"old": old}
		return c.writeChange(tx, cfg, ch, now, res)
	})
}
