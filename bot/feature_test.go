package bot

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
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

// taps это данные всех кнопок-нажатий в вызовах.
func taps(calls []call) []string {
	var out []string
	for _, c := range calls {
		if c.markup == nil {
			continue
		}
		for _, row := range c.markup.InlineKeyboard {
			for _, btn := range row {
				if btn.CallbackData != "" {
					out = append(out, btn.CallbackData)
				}
			}
		}
	}
	return out
}

// Баланс выключен: ни одна кнопка уведомлений о деньгах, экрана касс под покупку и статуса неудачного счёта
// не ведёт в «Раздел недоступен». «Баланс» и «Пополнить» без суммы не ставятся, шаг назад с касс ведёт в меню.
func TestBalanceOffNoDeadEnds(t *testing.T) {
	ctx := context.Background()
	e := payEnv(t)
	u, err := e.c.UserByTg(ctx, userTg)
	if err != nil {
		t.Fatal(err)
	}
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 30000})
	e.set(t, "feature.balance", "false")
	vars := map[string]string{"amount": "30000", "missing": "30000", "gateway": "fake", "payment_id": "1"}
	for _, key := range []string{"notify.topup", "notify.refunded", "notify.pay_expired", "notify.autorenew_fail"} {
		if err := e.b.User(ctx, core.NotifyTask{UserID: u.ID, Key: key, Vars: vars}); err != nil {
			t.Fatal(err)
		}
	}
	seen := e.api.take()
	e.press(t, userTg, 5, "bp:"+strconv.FormatInt(tr.ID, 10)+":30")
	e.press(t, userTg, 5, "tp:30000")
	seen = append(seen, e.api.take()...)
	e.press(t, userTg, 5, "tpg:fake:30000")
	e.api.take()
	for _, status := range []string{"failed", "expired"} {
		if _, err := e.db.W.Exec(`UPDATE payments SET status = ? WHERE id = 1`, status); err != nil {
			t.Fatal(err)
		}
		e.text(t, userTg, "/start paid_1")
		seen = append(seen, e.api.take()...)
	}
	for _, d := range taps(seen) {
		if strings.HasPrefix(d, "tpg:") {
			continue // касса выставляет счёт, а не открывает раздел
		}
		e.press(t, userTg, 5, d)
		if got := render(e.api.take()); strings.Contains(got, "E1007") {
			t.Errorf("кнопка %s ведёт в выключенный раздел: %s", d, got)
		}
	}
}
