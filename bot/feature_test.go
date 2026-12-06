package bot

import (
	"strings"
	"testing"
)

// Всё выключено: в меню только подписка, подключение и покупка, в таблице нет баланса.
func TestMenuFeaturesOff(t *testing.T) {
	e := newEnv(t)
	e.set(t, "feature.referrals", "false", "feature.promo", "false", "feature.balance", "false", "feature.lang", "false",
		"feature.support", "false", "gifts.enabled", "false", "trial.enabled", "false")
	e.start(t)
	e.press(t, userTg, 5, "m")
	golden(t, "menu_features_off", e.api.take())
}

// Старые кнопки выключенных разделов: «недоступно» с кодом и меню, ничего не спрошено и не показано.
func TestOldButtonsOfOffFeatures(t *testing.T) {
	e := newEnv(t)
	e.start(t)
	e.set(t, "feature.referrals", "false", "feature.promo", "false", "feature.balance", "false", "feature.lang", "false",
		"feature.support", "false", "feature.devices", "false")
	for _, act := range []string{"ref", "promo", "bal", "tp", "tpown", "lang", "help", "dev"} {
		e.press(t, userTg, 5, act)
		got := render(e.api.take())
		if !strings.Contains(got, "Этот раздел сейчас недоступен") || !strings.Contains(got, "Код E1007") {
			t.Errorf("%s: нет «недоступно» с кодом: %s", act, got)
		}
	}
	e.text(t, userTg, "вопрос в поддержку")
	if got := render(e.api.take()); !strings.Contains(got, "Код E1007") || strings.Contains(got, "== copy") {
		t.Errorf("вопрос при выключенной поддержке: %s", got)
	}
}
