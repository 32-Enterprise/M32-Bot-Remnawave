package core_test

import (
	"context"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Автоплатёж: следующее продление спишется в начале окна recurring.before_hours перед окончанием, по цене согласия.
// Окно уже идёт: сейчас.
func TestRenewOfAutopay(t *testing.T) {
	ctx := context.Background()
	e := newRecEnv(t)
	e.subscribe(t, pmRef)
	s := e.sub(t)
	n, err := e.c.RenewOf(ctx, s)
	if err != nil {
		t.Fatal(err)
	}
	if !n.Autopay || n.Amount != price || !n.At.Equal(s.ExpiresAt.Add(-48*time.Hour)) {
		t.Fatalf("автоплатёж: %+v, ждали %d за 48 ч до %v", n, price, s.ExpiresAt)
	}
	e.beforeEnd(t, 10)
	if n, err := e.c.RenewOf(ctx, s); err != nil || !n.Autopay || !n.At.Equal(e.clock.Now()) {
		t.Fatalf("окно уже идёт: %+v %v", n, err)
	}
}

// Автопродление с баланса: цена купленного срока своего тарифа, даже скрытого, с докупленными устройствами,
// списание в конце срока. Без автопродления продление не запланировано. В мягком доступе с баланса подписку
// уже не продлить, и продление не обещается.
func TestRenewOfBalance(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	graceOn(t, e)
	if err := e.cfg.Set("addons.device_month", "3000"); err != nil {
		t.Fatal(err)
	}
	tr, err := e.c.SaveTariff(ctx, core.AsActor(owner), core.Tariff{Name: "Квартал", Active: true, Devices: 3, Squads: []string{"a"},
		Periods: []core.Period{{Days: 30, Price: 30000}, {Days: 90, Price: 80000}}})
	if err != nil {
		t.Fatal(err)
	}
	e.topup(t, 100000)
	if _, err := e.c.Buy(ctx, e.user.ID, tr.ID, 90); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.BuyDevice(ctx, e.user.ID); err != nil {
		t.Fatal(err)
	}
	renew := func() (core.Subscription, core.NextRenew) {
		t.Helper()
		s, err := e.c.Sub(ctx, e.user.ID)
		if err != nil {
			t.Fatal(err)
		}
		n, err := e.c.RenewOf(ctx, s)
		if err != nil {
			t.Fatal(err)
		}
		return s, n
	}
	// 80000 за 90 дней и устройство на 90 дней по 3000 в месяц.
	if _, n := renew(); n.Amount != 89000 || !n.At.IsZero() || n.Autopay {
		t.Fatalf("без автопродления: %+v", n)
	}
	tr.Active = false
	if _, err := e.c.SaveTariff(ctx, core.AsActor(owner), tr); err != nil {
		t.Fatal(err)
	}
	if err := e.c.SetAutoRenew(ctx, e.user.ID, true); err != nil {
		t.Fatal(err)
	}
	if s, n := renew(); n.Amount != 89000 || !n.At.Equal(s.ExpiresAt) || n.Autopay {
		t.Fatalf("автопродление скрытого тарифа: %+v, ждали 89000 в %v", n, s.ExpiresAt)
	}
	e.clock.Add(91 * day)
	if _, err := e.c.ExpireDue(ctx); err != nil {
		t.Fatal(err)
	}
	if s, n := renew(); !s.InGrace(e.clock.Now()) || !n.At.IsZero() {
		t.Fatalf("мягкий доступ: %+v, продление %+v", s, n)
	}
}
