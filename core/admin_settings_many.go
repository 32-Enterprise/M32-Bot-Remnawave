package core

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strconv"
	"time"

	"github.com/32-Enterprise/worker/settings"
)

// maxSettingsAtOnce это предел настроек в одной правке: «Оформление» пишет меню, свои пункты, кнопки и выключатели
// разделов, это меньше двадцати ключей.
const maxSettingsAtOnce = 32

// SettingProblem это что не так с одной настройкой черновика: ключ, код ошибки и пояснение владельцу.
type SettingProblem struct {
	Key  string
	Code string
	Text string
}

// SetSettings меняет несколько настроек одной транзакцией: применяются все или ни одной. Только владелец.
// Каждая настройка проверяется как в SetSetting, а связанные (режим Mini App и раздел Mini App, мягкий доступ
// и его сквады) по тому, какими они станут вместе. Значение, равное умолчанию, сбрасывает настройку: так
// «Меню по умолчанию» сбрасывает bot.menu и bot.custom вместе. Секреты сюда не входят, они меняются по одному
// через «Да». Если среди настроек есть денежная или admin.allow_ips, вся правка ждёт одного «Да» владельца
// и применяется после него целиком, до того действуют старые значения. В журнал каждая настройка идёт своей
// записью setting.set, как при правке по одной.
func (c *Core) SetSettings(ctx context.Context, actor Actor, values map[string]string) (SettingResult, error) {
	cfg, err := c.configAdmin()
	if err != nil {
		return SettingResult{}, err
	}
	if _, err := c.readAs(ctx, actor, PermOwner, "setting.set"); err != nil {
		return SettingResult{}, err
	}
	if err := settingsCount(values); err != nil {
		return SettingResult{}, err
	}
	items, err := c.checkSettings(cfg, values)
	if err != nil {
		return SettingResult{}, err
	}
	if slices.ContainsFunc(items, func(p settingPayload) bool { return settings.NeedsConfirm(p.Key) }) {
		wait, err := c.requestAction(ctx, actor, "setting", settingPayload{Items: items})
		if err != nil {
			return SettingResult{}, err
		}
		return settingWaits(wait), nil
	}
	return SettingResult{}, c.applySettings(ctx, actor, cfg, items)
}

// CheckSettings проверяет черновик настроек теми же проверками, что и SetSettings, и отдаёт все проблемы
// по алфавиту ключей. Ничего не пишет. Только владелец. Пусто: черновик можно сохранять.
func (c *Core) CheckSettings(ctx context.Context, actor Actor, values map[string]string) ([]SettingProblem, error) {
	cfg, err := c.configAdmin()
	if err != nil {
		return nil, err
	}
	if _, err := c.readAs(ctx, actor, PermOwner, "setting.check"); err != nil {
		return nil, err
	}
	if len(values) > maxSettingsAtOnce {
		return nil, settingsCount(values)
	}
	out := []SettingProblem{}
	errs, _ := c.settingsProblems(cfg, values)
	for _, key := range slices.Sorted(maps.Keys(errs)) {
		out = append(out, problemOf(key, errs[key]))
	}
	return out, nil
}

func settingsCount(values map[string]string) error {
	if len(values) == 0 || len(values) > maxSettingsAtOnce {
		return WithDetail(ErrInvalid, "за раз от 1 до "+strconv.Itoa(maxSettingsAtOnce)+" настроек")
	}
	return nil
}

// checkSettings проверяет правку и отдаёт её по алфавиту ключей с приведёнными значениями или первую проблему.
func (c *Core) checkSettings(cfg ConfigAdmin, values map[string]string) ([]settingPayload, error) {
	errs, norm := c.settingsProblems(cfg, values)
	keys := slices.Sorted(maps.Keys(values))
	for _, key := range keys {
		if err := errs[key]; err != nil {
			return nil, err
		}
	}
	items := make([]settingPayload, 0, len(keys))
	for _, key := range keys {
		items = append(items, settingPayload{Key: key, Value: norm[key]})
	}
	return items, nil
}

// settingsProblems проверяет каждую настройку по типу и своей проверке, потом связанные по тому, какими они станут
// вместе. Отдаёт ошибки по ключам и приведённые значения (true вместо 1), их и пишет правка.
func (c *Core) settingsProblems(cfg ConfigAdmin, values map[string]string) (map[string]error, map[string]string) {
	errs, norm := map[string]error{}, map[string]string{}
	for key, raw := range values {
		def, ok := settingDef(key)
		switch {
		case !ok:
			errs[key] = ErrNotFound
			continue
		case settingElsewhere(key) != nil:
			errs[key] = settingElsewhere(key)
			continue
		case def.Secret:
			errs[key] = WithDetail(ErrInvalid, "секретная настройка меняется отдельно, через «Да» в Telegram")
			continue
		}
		ch, err := cfg.PrepareSet(key, raw)
		if err != nil {
			errs[key] = settingErr(err)
			continue
		}
		norm[key] = ch.Value
	}
	view := draftConfig{base: c.cfg, over: norm}
	for key, v := range norm {
		if err := c.checkLinked(settingPayload{Key: key, Value: v}, view); err != nil {
			errs[key] = err
		}
	}
	return errs, norm
}

// applySettings пишет проверенную правку одной транзакцией: журнал по записи setting.set на настройку
// и синхронизация панели тем, чьи лимиты правка меняет (syncSettingSubs). Правку одной настройки пишет тоже она.
func (c *Core) applySettings(ctx context.Context, actor Actor, cfg ConfigAdmin, items []settingPayload) error {
	return c.ownerAction(ctx, actor, "setting.set", func(tx Tx, now time.Time, res *ownerResult) error {
		for i, p := range items {
			if i > 0 {
				// Последнюю запись пишет ownerAction, остальные здесь, в той же транзакции.
				if err := c.audit(ctx, tx, actor.tg, "setting.set", res.Target, res.Details, now); err != nil {
					return err
				}
			}
			if err := c.applySetting(tx, cfg, p, now, res); err != nil {
				return err
			}
		}
		return syncSettingSubs(tx, items, now)
	})
}

// onSettingsApproved применяет правку нескольких настроек после «Да». Пока заявка ждала, настройки могли
// поменяться: правка проверяется заново и не применяется, если вместе с ними стала негодной.
func (c *Core) onSettingsApproved(ctx context.Context, cfg ConfigAdmin, items []settingPayload) error {
	values := map[string]string{}
	for _, p := range items {
		values[p.Key] = p.Value
	}
	if err := settingsCount(values); err != nil {
		return err
	}
	checked, err := c.checkSettings(cfg, values)
	if err != nil {
		return err
	}
	return c.applySettings(ctx, c.ownerActor(), cfg, checked)
}

// problemOf делает из ошибки проверки строку для админки: код и пояснение без введённого значения.
func problemOf(key string, err error) SettingProblem {
	var ce *Error
	if !errors.As(err, &ce) {
		ce = ErrInternal
	}
	text := ce.msg
	var d interface{ Detail() string }
	if errors.As(err, &d) {
		text = d.Detail()
	}
	return SettingProblem{Key: key, Code: ce.Code, Text: text}
}

// draftConfig это настройки, какими они станут после правки: значения правки поверх сохранённых.
type draftConfig struct {
	base Config
	over map[string]string
}

func (d draftConfig) String(key string) string {
	if v, ok := d.over[key]; ok {
		return v
	}
	return d.base.String(key)
}

func (d draftConfig) Bool(key string) bool {
	if v, ok := d.over[key]; ok {
		b, _ := strconv.ParseBool(v)
		return b
	}
	return d.base.Bool(key)
}

func (d draftConfig) Int(key string) int64 {
	if v, ok := d.over[key]; ok {
		n, _ := strconv.ParseInt(v, 10, 64)
		return n
	}
	return d.base.Int(key)
}
