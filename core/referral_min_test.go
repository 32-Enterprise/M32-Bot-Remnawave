package core_test

import (
	"context"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Бонусы рефералки открываются, только когда приглашённый оплатил настоящими деньгами не меньше ref.min_paid:
// копеечная оплата не даёт ни приветственного бонуса, ни процента пригласившему.
func TestReferralMinPaid(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	for k, v := range map[string]string{"ref.welcome_bonus": "5000", "ref.min_paid": "10000"} {
		if err := e.cfg.Set(k, v); err != nil {
			t.Fatal(err)
		}
	}
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 5000})
	friend, _ := e.c.RegisterRef(ctx, 2002, "petr", "ru", e.user.RefCode)
	e.pay(t, friend.ID, 100)
	if b := balance(t, e.st, friend.ID); b != 100 {
		t.Fatalf("приветственный бонус за 1 ₽: баланс %d", b)
	}
	if _, err := e.c.AdminAdjust(ctx, core.AsActor(owner), friend.ID, 5000, "тест"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.Buy(ctx, friend.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	if b := balance(t, e.st, e.user.ID); b != 0 {
		t.Fatalf("пригласивший получил бонус за абонента, оплатившего 1 ₽: %d", b)
	}
	// Оплаты набрали порог: приветственный бонус один раз, процент со следующей покупки.
	e.pay(t, friend.ID, 9900)
	e.pay(t, friend.ID, 100)
	if b := balance(t, e.st, friend.ID); b != 100+9900+100+5000 {
		t.Fatalf("после порога баланс приглашённого %d", b)
	}
	if _, err := e.c.Buy(ctx, friend.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	if b := balance(t, e.st, e.user.ID); b != 500 {
		t.Fatalf("10%% от 5000 после порога: ждали 500, получили %d", b)
	}
}

// Без настройки ref.min_paid порог всё равно не меньше бонуса приглашённому: оплата 1 ₽ не приносит 50 ₽.
func TestReferralThresholdAtLeastWelcome(t *testing.T) {
	e := newEnv(t)
	if err := e.cfg.Set("ref.welcome_bonus", "5000"); err != nil {
		t.Fatal(err)
	}
	friend, _ := e.c.RegisterRef(context.Background(), 2002, "petr", "ru", e.user.RefCode)
	e.pay(t, friend.ID, 100)
	if b := balance(t, e.st, friend.ID); b != 100 {
		t.Fatalf("бонус за оплату меньше бонуса: баланс %d", b)
	}
	e.pay(t, friend.ID, 4900)
	if b := balance(t, e.st, friend.ID); b != 5000+5000 {
		t.Fatalf("после оплаты на сумму бонуса: баланс %d", b)
	}
}

// Процент пригласившему считается только от настоящих денег приглашённого: деньги админа и промокода
// в покупке процента не дают, настоящие деньги в счёт процента идут один раз.
func TestReferralPercentOnlyFromRealMoney(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	for k, v := range map[string]string{"ref.first_percent": "10", "ref.each_percent": "10"} {
		if err := e.cfg.Set(k, v); err != nil {
			t.Fatal(err)
		}
	}
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 50000})
	friend, _ := e.c.RegisterRef(ctx, 2002, "petr", "ru", e.user.RefCode)
	e.pay(t, friend.ID, 5000)
	if _, err := e.c.AdminAdjust(ctx, core.AsActor(owner), friend.ID, 95000, "тест"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.Buy(ctx, friend.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	if b := balance(t, e.st, e.user.ID); b != 500 {
		t.Fatalf("10%% от 50 ₽ настоящих денег: ждали 500, получили %d", b)
	}
	// Остаток после первой покупки целиком от админа: настоящие 50 ₽ уже учтены.
	if _, err := e.c.Buy(ctx, friend.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	if b := balance(t, e.st, e.user.ID); b != 500 {
		t.Fatalf("процент с денег админа: %d", b)
	}
	e.pay(t, friend.ID, 50000)
	if _, err := e.c.Buy(ctx, friend.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	if b := balance(t, e.st, e.user.ID); b != 500+5000 {
		t.Fatalf("10%% от настоящих 500 ₽: %d", b)
	}
}
