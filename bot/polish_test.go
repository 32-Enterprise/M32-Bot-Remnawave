package bot

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

// После статуса платежа есть следующий шаг: оплачено ведёт к подписке, не прошёл и истёк к пополнению,
// истёкший ещё и в поддержку, если деньги ушли.
func TestPaidScreens(t *testing.T) {
	e := payEnv(t)
	e.press(t, userTg, 5, "tpg:fake:30000")
	e.api.take()
	for _, c := range []struct {
		status string
		want   []string
	}{
		{"pending", []string{"→ pchk:1]", "[В меню → m]"}},
		{"failed", []string{"Попробуйте ещё раз", "[Пополнить → tp]", "[В меню → m]"}},
		{"expired", []string{"[Пополнить → tp]", "[Поддержка → help]"}},
		{"paid", []string{"[(primary) Моя подписка → sub]", "[В меню → m]"}},
		{"review", []string{"на проверке", "[Поддержка → help]", "[В меню → m]"}},
	} {
		if _, err := e.db.W.Exec(`UPDATE payments SET status = CASE ?1 WHEN 'review' THEN 'failed' ELSE ?1 END, review = (?1 = 'review') WHERE id = 1`, c.status); err != nil {
			t.Fatal(err)
		}
		e.text(t, userTg, "/start paid_1")
		calls := e.api.take()
		got := render(calls)
		for _, w := range c.want {
			if !strings.Contains(got, w) {
				t.Errorf("%s: нет %q в\n%s", c.status, w, got)
			}
		}
		if c.status == "paid" {
			golden(t, "paid_done", calls)
		}
	}
}

// Пока ссылки нет, экран подключения и экран подписки говорят, что она оформляется, и дают «Обновить».
func TestPendingLinkRefresh(t *testing.T) {
	e := newEnv(t)
	u := e.start(t)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	e.topup(t, u.ID, 1000)
	if _, err := coretest.Buy(context.Background(), e.c, u.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	e.press(t, userTg, 5, "con")
	golden(t, "connect_pending", e.api.take())
	e.press(t, userTg, 5, "sub")
	if got := render(e.api.take()); !strings.Contains(got, "Подписка оформляется") || !strings.Contains(got, "[Обновить → sub]") {
		t.Fatalf("на подписке без ссылки нечем обновить: %s", got)
	}
}

// Пробный период включается одним сообщением: первая строка экрана подключения, под ней шаги и кнопки.
func TestTrialDoneOneMessage(t *testing.T) {
	e := newEnv(t)
	e.set(t, "trial.enabled", "true", "trial.days", "3")
	e.start(t)
	e.press(t, userTg, 5, "trial")
	calls := e.api.take()
	for _, c := range calls {
		if c.method == "send" {
			t.Fatalf("пробный период пришёл отдельным сообщением:\n%s", render(calls))
		}
	}
	if got := render(calls); !strings.Contains(got, "Пробный период на 3 дня включён") {
		t.Fatalf("нет строки о пробном периоде: %s", got)
	}
}

// На экране подписки одна кнопка «Автопродление», внутри выбор: с баланса и автоплатёж.
func TestAutoRenewScreen(t *testing.T) {
	e, tr := recEnv(t)
	u, _ := e.c.UserByTg(context.Background(), userTg)
	e.topup(t, u.ID, 30000)
	if _, err := coretest.Buy(context.Background(), e.c, u.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	e.sync(t)
	e.press(t, userTg, 5, "sub")
	if got := render(e.api.take()); strings.Count(got, "→ auto]") != 1 || strings.Contains(got, "→ rec]") || !strings.Contains(got, "[Автопродление → auto]") {
		t.Fatalf("на подписке не одна кнопка автопродления: %s", got)
	}
	e.press(t, userTg, 5, "auto")
	golden(t, "auto_screen", e.api.take())
	e.press(t, userTg, 5, "ar:1")
	if got := render(e.api.take()); !strings.Contains(got, "включено") || !strings.Contains(got, "→ ar:0]") {
		t.Fatalf("после включения не экран автопродления: %s", got)
	}
}

// Счёт с автоплатежом, как обычный, даёт проверить оплату.
func TestAutopayInvoiceCheck(t *testing.T) {
	e, tr := recEnv(t)
	e.press(t, userTg, 5, "bp:"+itoa(tr.ID)+":30")
	e.press(t, userTg, 5, "tpa:fake:25000:25000")
	if got := render(e.api.take()); !strings.Contains(got, "[Проверить оплату → pchk:") {
		t.Fatalf("на счёте с автоплатежом нет проверки оплаты: %s", got)
	}
}

// Итог входа на сайт и привязки не тупик: под ним кнопка меню.
func TestOutcomeScreensHaveMenu(t *testing.T) {
	for _, name := range []string{"link_no", "link_ok", "web_login_ok"} {
		raw, err := os.ReadFile(filepath.Join("testdata", name+".golden"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(raw), "[В меню → m]") {
			t.Errorf("%s: итог без кнопки меню:\n%s", name, raw)
		}
	}
}

// Пригласивший видит, что получит за друга.
func TestRefShowsBonus(t *testing.T) {
	e := newEnv(t)
	e.start(t)
	e.set(t, "ref.first_percent", "10", "ref.first_fixed", "0")
	e.press(t, userTg, 5, "ref")
	if got := render(e.api.take()); !strings.Contains(got, "10%") {
		t.Fatalf("нет бонуса за друга: %s", got)
	}
	e.set(t, "ref.first_percent", "0", "ref.first_fixed", "5000")
	e.press(t, userTg, 5, "ref")
	if got := render(e.api.take()); !strings.Contains(got, "50 ₽") {
		t.Fatalf("нет фиксированного бонуса за друга: %s", got)
	}
	// Дни в режиме денег не обещаются, в режиме дней деньги не обещаются, хотя сумма задана.
	e.set(t, "ref.days", "7")
	e.press(t, userTg, 5, "ref")
	if got := render(e.api.take()); !strings.Contains(got, "50 ₽") || strings.Contains(got, "7 дней") {
		t.Fatalf("в режиме денег: %s", got)
	}
	e.set(t, "ref.reward", "days")
	e.press(t, userTg, 5, "ref")
	if got := render(e.api.take()); strings.Contains(got, "на баланс") || !strings.Contains(got, "продлится на 7 дней") ||
		strings.Contains(got, "Заработано") || !strings.Contains(got, "| Получено дней | 0 |") {
		t.Fatalf("в режиме дней: %s", got)
	}
}
