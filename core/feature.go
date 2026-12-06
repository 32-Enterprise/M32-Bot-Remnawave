package core

import "slices"

// Разделы, которые владелец выключает. Пробный и подарки идут своими настройками, остальные feature.<имя>.
const (
	FeatureTrial     = "trial"
	FeatureReferrals = "referrals"
	FeaturePromo     = "promo"
	FeatureGifts     = "gifts"
	FeatureBalance   = "balance"
	FeatureLang      = "lang"
	FeatureSupport   = "support"
	FeatureApp       = "app"
	FeatureDevices   = "devices"
)

// featureNames это все разделы по алфавиту.
var featureNames = []string{FeatureApp, FeatureBalance, FeatureDevices, FeatureGifts, FeatureLang, FeaturePromo,
	FeatureReferrals, FeatureSupport, FeatureTrial}

// AllFeatures отдаёт все разделы по алфавиту: выключатели в «Оформлении».
func AllFeatures() []string { return slices.Clone(featureNames) }

// Feature говорит, включён ли раздел. Неизвестный раздел выключен: опечатка не открывает ничего. Ключи настроек
// строками, чтобы сторож архитектуры проверил их по реестру.
func (c *Core) Feature(name string) bool {
	switch name {
	case FeatureTrial:
		return c.cfg.Bool("trial.enabled")
	case FeatureGifts:
		return c.cfg.Bool("gifts.enabled")
	case FeatureReferrals:
		return c.cfg.Bool("feature.referrals")
	case FeaturePromo:
		return c.cfg.Bool("feature.promo")
	case FeatureBalance:
		return c.cfg.Bool("feature.balance")
	case FeatureLang:
		return c.cfg.Bool("feature.lang")
	case FeatureSupport:
		return c.cfg.Bool("feature.support")
	case FeatureApp:
		return c.cfg.Bool("feature.app")
	case FeatureDevices:
		return c.cfg.Bool("feature.devices")
	}
	return false
}

// Need отдаёт ErrFeatureOff, если раздел выключен. Сценарий раздела зовёт её первой, до любых изменений.
func (c *Core) Need(name string) error {
	if !c.Feature(name) {
		return ErrFeatureOff
	}
	return nil
}

// Features отдаёт включённые разделы по алфавиту: по ним Mini App и кабинет прячут выключенное.
func (c *Core) Features() []string {
	out := make([]string, 0, len(featureNames))
	for _, name := range featureNames {
		if c.Feature(name) {
			out = append(out, name)
		}
	}
	return out
}

// FeatureSetting отдаёт ключ настройки, которым включается раздел: по нему превью «Оформления» подставляет
// несохранённый выключатель. Неизвестный раздел: пусто.
func FeatureSetting(name string) string {
	switch name {
	case FeatureTrial:
		return "trial.enabled"
	case FeatureGifts:
		return "gifts.enabled"
	case FeatureReferrals, FeaturePromo, FeatureBalance, FeatureLang, FeatureSupport, FeatureApp, FeatureDevices:
		return "feature." + name
	}
	return ""
}
