package core_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// pay пополняет баланс через кассу, как настоящий платёж.
func (e *payEnv) pay(t *testing.T, amount int64) {
	t.Helper()
	ctx := context.Background()
	p, _, err := e.c.CreatePayment(ctx, e.user.ID, "fake", amount)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.c.Credit(ctx, "fake", core.GatewayEvent{ExternalID: p.ExternalID, ExtAmount: amount, Status: core.PayPaid}); err != nil {
		t.Fatal(err)
	}
}

func notified(e *env, key string) int {
	n := 0
	for _, u := range e.notes.ToUsers {
		if u.Key == key {
			n++
		}
	}
	return n
}

func TestSmartCart(t *testing.T) {
	e := newPayEnv(t)
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 15000})
	e.pay(t, 5000)
	if err := e.c.RememberBuy(ctx, e.user.ID, tr.ID, 30, 15000); err != nil {
		t.Fatal(err)
	}
	e.pay(t, 10000)
	e.process(t)
	sub, err := e.c.Sub(ctx, e.user.ID)
	if err != nil || sub.Status != core.SubActive {
		t.Fatalf("после пополнения подписка не куплена: %+v (%v)", sub, err)
	}
	if b := balance(t, e.st, e.user.ID); b != 0 {
		t.Fatalf("баланс %d, ждали 0", b)
	}
	if notified(e.env, "notify.bought") != 1 {
		t.Fatalf("абонент не получил уведомление о покупке: %+v", e.notes.ToUsers)
	}
	e.pay(t, 15000)
	if b := balance(t, e.st, e.user.ID); b != 15000 {
		t.Fatalf("корзина сработала второй раз: баланс %d", b)
	}
}

func TestSmartCartWaitsForEnoughMoney(t *testing.T) {
	e := newPayEnv(t)
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 15000})
	if err := e.c.RememberBuy(ctx, e.user.ID, tr.ID, 30, 15000); err != nil {
		t.Fatal(err)
	}
	e.pay(t, 10000)
	if _, err := e.c.Sub(ctx, e.user.ID); err == nil {
		t.Fatal("подписка куплена без денег")
	}
	e.pay(t, 5000)
	if _, err := e.c.Sub(ctx, e.user.ID); err != nil {
		t.Fatalf("после второго пополнения подписка не куплена: %v", err)
	}
}

func TestSmartCartExpires(t *testing.T) {
	e := newPayEnv(t)
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 15000})
	if err := e.c.RememberBuy(ctx, e.user.ID, tr.ID, 30, 15000); err != nil {
		t.Fatal(err)
	}
	e.clock.Add(25 * time.Hour)
	e.pay(t, 15000)
	if _, err := e.c.Sub(ctx, e.user.ID); err == nil {
		t.Fatal("устаревший выбор купился сам")
	}
	if b := balance(t, e.st, e.user.ID); b != 15000 {
		t.Fatalf("деньги должны остаться на балансе, баланс %d", b)
	}
}

func TestAutoRenewEnoughMoney(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	sub := e.bought(t) // 30 дней за 100, на балансе 9900
	if err := e.c.SetAutoRenew(ctx, e.user.ID, true); err != nil {
		t.Fatal(err)
	}
	e.clock.Add(29 * 24 * time.Hour) // остался 1 день
	for range 2 {
		if _, err := e.c.AutoRenewDue(ctx); err != nil {
			t.Fatal(err)
		}
	}
	e.process(t)
	after, _ := e.c.Sub(ctx, e.user.ID)
	if !after.ExpiresAt.Equal(sub.ExpiresAt.Add(30*24*time.Hour)) || balance(t, e.st, e.user.ID) != 9800 {
		t.Fatalf("ждали одно продление на 30 дней за 100: срок %v, баланс %d", after.ExpiresAt, balance(t, e.st, e.user.ID))
	}
	if notified(e, "notify.autorenew_ok") != 1 {
		t.Fatalf("нет уведомления о продлении: %+v", e.notes.ToUsers)
	}
}

func TestAutoRenewNotEnoughMoney(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 15000})
	e.topup(t, 15000)
	if _, err := e.c.Buy(ctx, e.user.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	if err := e.c.SetAutoRenew(ctx, e.user.ID, true); err != nil {
		t.Fatal(err)
	}
	e.topup(t, 5000)
	e.clock.Add(29 * 24 * time.Hour)
	for range 3 {
		if _, err := e.c.AutoRenewDue(ctx); err != nil {
			t.Fatal(err)
		}
	}
	e.process(t)
	if notified(e, "notify.autorenew_fail") != 1 {
		t.Fatalf("ждали одно уведомление о нехватке: %+v", e.notes.ToUsers)
	}
	for _, u := range e.notes.ToUsers {
		if u.Key == "notify.autorenew_fail" && u.Vars["missing"] != "10000" {
			t.Fatalf("не хватает 10000, а в уведомлении %q", u.Vars["missing"])
		}
	}
	if b := balance(t, e.st, e.user.ID); b != 5000 {
		t.Fatalf("деньги списались без продления: %d", b)
	}
}

func TestAutoRenewOffByDefault(t *testing.T) {
	e := newEnv(t)
	e.bought(t)
	e.clock.Add(29 * 24 * time.Hour)
	if n, _ := e.c.AutoRenewDue(context.Background()); n != 0 {
		t.Fatalf("продлено без включённого автопродления: %d", n)
	}
}

func TestAutoRenewRetriesAfterTopup(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 15000})
	e.topup(t, 15000)
	if _, err := e.c.Buy(ctx, e.user.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	if err := e.c.SetAutoRenew(ctx, e.user.ID, true); err != nil {
		t.Fatal(err)
	}
	e.clock.Add(29 * 24 * time.Hour)
	if n, _ := e.c.AutoRenewDue(ctx); n != 0 {
		t.Fatal("продлено без денег")
	}
	e.topup(t, 15000)
	e.clock.Add(10 * time.Minute)
	if n, _ := e.c.AutoRenewDue(ctx); n != 1 {
		t.Fatal("после пополнения автопродление не повторилось")
	}
}

func TestAutoRenewWindowNotTwice(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	if err := e.cfg.Set("autorenew.days_before", "3"); err != nil {
		t.Fatal(err)
	}
	tr := e.tariff(t, "День", core.Period{Days: 1, Price: 100})
	e.topup(t, 10000)
	if _, err := e.c.Buy(ctx, e.user.ID, tr.ID, 1); err != nil {
		t.Fatal(err)
	}
	if err := e.c.SetAutoRenew(ctx, e.user.ID, true); err != nil {
		t.Fatal(err)
	}
	e.clock.Add(13 * time.Hour) // осталось 11 часов, окно половина дня
	for range 5 {
		if _, err := e.c.AutoRenewDue(ctx); err != nil {
			t.Fatal(err)
		}
		e.clock.Add(10 * time.Minute)
	}
	if b := balance(t, e.st, e.user.ID); b != 10000-100-100 {
		t.Fatalf("подписка на день продлилась несколько раз подряд: баланс %d", b)
	}
}

func TestAutoRenewOffOnPermanentError(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	e.topup(t, 1000)
	if _, err := e.c.Buy(ctx, e.user.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	if err := e.c.SetAutoRenew(ctx, e.user.ID, true); err != nil {
		t.Fatal(err)
	}
	tr.Periods = []core.Period{{Days: 90, Price: 300}} // срок 30 дней убрали
	if _, err := e.c.SaveTariff(ctx, core.AsActor(owner), tr); err != nil {
		t.Fatal(err)
	}
	e.clock.Add(29 * 24 * time.Hour)
	if _, err := e.c.AutoRenewDue(ctx); err != nil {
		t.Fatal(err)
	}
	sub, _ := e.c.Sub(ctx, e.user.ID)
	e.process(t)
	if sub.AutoRenew || notified(e, "notify.autorenew_off") != 1 {
		t.Fatalf("автопродление не выключено или абонент не знает: %+v %+v", sub, e.notes.ToUsers)
	}
}

func TestPromoSubCannotAutoRenewWithoutPeriod(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	e.promo(t, core.Promo{Code: "FREE07", Kind: core.PromoDays, Value: 7, MaxUses: 10, TariffID: tr.ID})
	if _, err := e.c.ApplyPromo(ctx, e.user.ID, "FREE07"); err != nil {
		t.Fatal(err)
	}
	if err := e.c.SetAutoRenew(ctx, e.user.ID, true); !errors.Is(err, core.ErrNoPeriod) {
		t.Fatalf("автопродление на 7 дней без такого срока: ждали ErrNoPeriod, получили %v", err)
	}
}

func TestAutoRenewSkipsIfUserRenewedMeanwhile(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	e.topup(t, 1000)
	if _, err := e.c.Buy(ctx, e.user.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	if err := e.c.SetAutoRenew(ctx, e.user.ID, true); err != nil {
		t.Fatal(err)
	}
	e.clock.Add(29 * 24 * time.Hour)
	if _, err := e.c.Buy(ctx, e.user.ID, tr.ID, 30); err != nil { // абонент продлил сам
		t.Fatal(err)
	}
	if n, _ := e.c.AutoRenewDue(ctx); n != 0 {
		t.Fatal("автопродление списало второй раз после ручного продления")
	}
	if b := balance(t, e.st, e.user.ID); b != 800 {
		t.Fatalf("баланс %d, ждали 800", b)
	}
}

func TestBanDoesNotTurnOffAutoRenew(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.bought(t)
	if err := e.c.SetAutoRenew(ctx, e.user.ID, true); err != nil {
		t.Fatal(err)
	}
	u := e.user
	u.BannedAt = t0
	e.st.SetUser(u)
	e.clock.Add(29 * 24 * time.Hour)
	if _, err := e.c.AutoRenewDue(ctx); err != nil {
		t.Fatal(err)
	}
	if sub, _ := e.c.Sub(ctx, e.user.ID); !sub.AutoRenew {
		t.Fatal("бан выключил автопродление навсегда")
	}
}

func TestBuyClearsCart(t *testing.T) {
	ctx := context.Background()
	e := newPayEnv(t)
	tr := e.tariff(t, "Месяц", core.Period{Days: 7, Price: 100}, core.Period{Days: 30, Price: 30000})
	if err := e.c.RememberBuy(ctx, e.user.ID, tr.ID, 30, 30000); err != nil {
		t.Fatal(err)
	}
	e.topup(t, 100)
	if _, err := e.c.Buy(ctx, e.user.ID, tr.ID, 7); err != nil {
		t.Fatal(err)
	}
	before, _ := e.c.Sub(ctx, e.user.ID)
	e.pay(t, 30000)
	after, _ := e.c.Sub(ctx, e.user.ID)
	if !after.ExpiresAt.Equal(before.ExpiresAt) || e.balance(t) != 30000 {
		t.Fatalf("старая корзина купила после пополнения: срок %v → %v, баланс %d", before.ExpiresAt, after.ExpiresAt, e.balance(t))
	}
}

// Корзина при живой подписке на другой тариф встаёт сменой: уведомление говорит, когда она включится,
// а не что срок уже продлён.
func TestSmartCartQueuedPlanNotice(t *testing.T) {
	e := newPayEnv(t)
	ctx := context.Background()
	month := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	year := e.tariff(t, "Год", core.Period{Days: 365, Price: 1000})
	e.pay(t, 100)
	if _, err := e.c.Buy(ctx, e.user.ID, month.ID, 30); err != nil {
		t.Fatal(err)
	}
	if err := e.c.RememberBuy(ctx, e.user.ID, year.ID, 365, 1000); err != nil {
		t.Fatal(err)
	}
	e.pay(t, 1000)
	e.process(t)
	if sub, _ := e.c.Sub(ctx, e.user.ID); sub.NextTariffID != year.ID {
		t.Fatalf("корзина не встала сменой: %+v", sub)
	}
	if notified(e.env, "notify.bought_queued") != 1 || notified(e.env, "notify.bought") != 0 {
		t.Fatalf("уведомления: %+v", e.notes.ToUsers)
	}
}

// 0 дней, записанный в базу до проверки настройки, не выключает продление с баланса: окно не меньше дня.
func TestAutoRenewDaysBeforeZero(t *testing.T) {
	ctx := context.Background()
	for _, v := range []int64{0, -1} {
		e := newEnv(t)
		e.c = core.New(core.Deps{Store: e.st, Clock: e.clock, Config: oldDays{e.cfg, v}, Panel: e.panel, Notifier: e.notes, OwnerID: owner})
		tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
		e.topup(t, 1000)
		sub, err := e.c.Buy(ctx, e.user.ID, tr.ID, 30)
		if err != nil {
			t.Fatal(err)
		}
		if err := e.c.SetAutoRenew(ctx, e.user.ID, true); err != nil {
			t.Fatal(err)
		}
		e.clock.Add(sub.ExpiresAt.Sub(t0) - time.Hour)
		if n, err := e.c.AutoRenewDue(ctx); err != nil || n != 1 {
			t.Fatalf("days_before %d: продлено %d, %v", v, n, err)
		}
	}
}

// oldDays это настройки с autorenew.days_before, который сегодня уже не сохранить.
type oldDays struct {
	core.Config
	days int64
}

func (o oldDays) Int(key string) int64 {
	if key == "autorenew.days_before" {
		return o.days
	}
	return o.Config.Int(key)
}

// Бот лежал всё окно автопродления, и срок подписки вышел: после запуска она продлевается с баланса от этого момента,
// в каком бы порядке ни прошли истечение и автопродление, а «Подписка закончилась» абоненту не приходит. Денег не
// хватает: подписка заканчивается, как обычно.
func TestAutoRenewAfterDowntimePastWindow(t *testing.T) {
	expire := func(e *env) error { _, err := e.c.ExpireDue(context.Background()); return err }
	renew := func(e *env) error { _, err := e.c.AutoRenewDue(context.Background()); return err }
	cases := []struct {
		name  string
		money int64 // на балансе после первой покупки
		grace bool
		jobs  []func(*env) error
		renew bool
	}{
		{"сначала истечение", 15000, false, []func(*env) error{expire, renew, expire}, true},
		{"сначала автопродление", 15000, false, []func(*env) error{renew, expire, renew}, true},
		{"с мягким доступом", 15000, true, []func(*env) error{expire, renew}, true},
		{"не хватает денег", 14999, false, []func(*env) error{expire, renew}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t)
			if tc.grace {
				graceOn(t, e)
			}
			ctx := context.Background()
			tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 15000})
			e.topup(t, 15000+tc.money)
			if _, err := e.c.Buy(ctx, e.user.ID, tr.ID, 30); err != nil {
				t.Fatal(err)
			}
			if err := e.c.SetAutoRenew(ctx, e.user.ID, true); err != nil {
				t.Fatal(err)
			}
			e.clock.Add(30*24*time.Hour + time.Hour)
			for _, job := range tc.jobs {
				if err := job(e); err != nil {
					t.Fatal(err)
				}
			}
			e.process(t)
			sub, _ := e.c.Sub(ctx, e.user.ID)
			if !tc.renew {
				if sub.Status != core.SubExpired || balance(t, e.st, e.user.ID) != tc.money || notified(e, "notify.expired") != 1 {
					t.Fatalf("без денег подписка должна закончиться: %+v, баланс %d", sub, balance(t, e.st, e.user.ID))
				}
				return
			}
			if want := e.clock.Now().Add(30 * 24 * time.Hour); sub.Status != core.SubActive || !sub.ExpiresAt.Equal(want) || !sub.GraceUntil.IsZero() {
				t.Fatalf("подписка %+v, ждали активную до %v", sub, want)
			}
			if b := balance(t, e.st, e.user.ID); b != 0 {
				t.Fatalf("баланс %d, ждали одно списание", b)
			}
			if notified(e, "notify.autorenew_ok") != 1 || notified(e, "notify.expired") != 0 || notified(e, "notify.grace_started") != 0 {
				t.Fatalf("уведомления: %+v", e.notes.ToUsers)
			}
		})
	}
}
