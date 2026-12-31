package core_test

import (
	"context"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Подарок своего тарифа на другой срок добавляет дни, а продление остаётся таким, какое выбрал абонент: автопродление
// с баланса списывает цену его срока, согласие на автоплатёж действует дальше.
func TestGiftKeepsOwnRenewal(t *testing.T) {
	const year = 365 * day
	setup := func(t *testing.T) (*recEnv, core.Tariff) {
		e := newRecEnv(t)
		tr := e.plan
		tr.Periods = []core.Period{{Days: 30, Price: price}, {Days: 365, Price: 10 * price}}
		if _, err := e.c.SaveTariff(context.Background(), core.AsActor(owner), tr); err != nil {
			t.Fatal(err)
		}
		return e, tr
	}
	// gift забирает подарок друга на год тарифа tr.
	gift := func(t *testing.T, e *recEnv, tr core.Tariff) {
		t.Helper()
		ctx := context.Background()
		friend := newEnvUser(t, e.env, 2002)
		if _, err := e.c.AdminAdjust(ctx, core.AsActor(owner), friend, 10*price, "тест"); err != nil {
			t.Fatal(err)
		}
		out, err := e.c.BuyGift(ctx, friend, tr.ID, 365, 10*price, giftKey)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := e.c.ClaimGift(ctx, e.user.ID, out.Code); err != nil {
			t.Fatal(err)
		}
	}
	t.Run("автопродление с баланса", func(t *testing.T) {
		e, tr := setup(t)
		ctx := context.Background()
		e.topup(t, 3*price)
		if _, err := e.c.Buy(ctx, e.user.ID, tr.ID, 30); err != nil {
			t.Fatal(err)
		}
		if err := e.c.SetAutoRenew(ctx, e.user.ID, true); err != nil {
			t.Fatal(err)
		}
		gift(t, e, tr)
		end := t0.Add(30*day + year)
		if s := e.sub(t); !s.ExpiresAt.Equal(end) || s.PeriodDays != 30 || s.Price != price {
			t.Fatalf("после подарка: %+v", s)
		}
		e.beforeEnd(t, 12)
		if n, err := e.c.AutoRenewDue(ctx); err != nil || n != 1 {
			t.Fatalf("автопродление: %d %v", n, err)
		}
		if s := e.sub(t); !s.ExpiresAt.Equal(end.Add(30*day)) || e.balance(t) != price {
			t.Fatalf("продлено до %v, баланс %d", s.ExpiresAt, e.balance(t))
		}
	})
	t.Run("согласие на автоплатёж", func(t *testing.T) {
		e, tr := setup(t)
		e.subscribe(t, "pm-1")
		e.clock.Add(2 * time.Hour)
		gift(t, e, tr)
		e.charge(t)
		if cs := e.consent(t); cs.Status != core.ConsentActive || cs.Days != 30 {
			t.Fatalf("согласие после подарка: %+v", cs)
		}
	})
	t.Run("своей покупки не было", func(t *testing.T) {
		e, tr := setup(t)
		e.promo(t, core.Promo{Code: "FREE07", Kind: core.PromoDays, Value: 7, MaxUses: 1, TariffID: tr.ID})
		if _, err := e.c.ApplyPromo(context.Background(), e.user.ID, "FREE07"); err != nil {
			t.Fatal(err)
		}
		gift(t, e, tr)
		if s := e.sub(t); s.PeriodDays != 365 || s.Price != 10*price {
			t.Fatalf("срок и цена продления: %+v, ждали срок подарка", s)
		}
	})
}
