package core_test

import (
	"context"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Срок вышел, а прогон истечения ещё не прошёл: период уже закончился. Бесплатные дни, покупка того же
// и другого тарифа начинают новый период от сегодня: докупленное сгорает, а цена продления как у нового
// периода, без докупленных устройств.
func TestOverdueRenewStartsNewPeriod(t *testing.T) {
	cases := []struct {
		name  string
		days  int
		other bool
		price int64 // списано за продление
		do    func(t *testing.T, e *env, tariffID int64)
	}{
		{"дни от админа", 7, false, 0, func(t *testing.T, e *env, _ int64) {
			if _, err := e.c.GrantDays(context.Background(), core.AsActor(owner), e.user.ID, 7); err != nil {
				t.Fatal(err)
			}
		}},
		{"промокод на дни", 7, false, 0, func(t *testing.T, e *env, _ int64) {
			e.promo(t, core.Promo{Code: "WEEK0A", Kind: core.PromoDays, Value: 7, MaxUses: 10})
			if _, err := e.c.ApplyPromo(context.Background(), e.user.ID, "WEEK0A"); err != nil {
				t.Fatal(err)
			}
		}},
		{"покупка того же тарифа", 30, false, 100, func(t *testing.T, e *env, tariffID int64) {
			if _, err := e.c.Buy(context.Background(), e.user.ID, tariffID, 30); err != nil {
				t.Fatal(err)
			}
		}},
		{"покупка другого тарифа", 30, true, 200, func(t *testing.T, e *env, tariffID int64) {
			if _, err := e.c.Buy(context.Background(), e.user.ID, tariffID, 30); err != nil {
				t.Fatal(err)
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t)
			ctx := context.Background()
			if err := e.cfg.Set("addons.device_month", "10000"); err != nil {
				t.Fatal(err)
			}
			sub := e.boughtLimited(t)
			sub.ExtraDevices, sub.ExtraTrafficBytes, sub.ExtraTrafficUntil = 2, 10<<30, sub.ExpiresAt
			e.st.SetSub(sub)
			tariffID := sub.TariffID
			if tc.other {
				other, err := e.c.SaveTariff(ctx, core.AsActor(owner), core.Tariff{Name: "Другой", Active: true, Devices: 3,
					Squads: []string{"sq-main"}, Periods: []core.Period{{Days: 30, Price: 200}}})
				if err != nil {
					t.Fatal(err)
				}
				tariffID = other.ID
			}
			e.clock.Add(sub.ExpiresAt.Sub(t0) + time.Minute)
			now := e.clock.Now()

			if q, err := e.c.Quote(ctx, e.user.ID, tariffID, 30); err != nil || q.Price != map[bool]int64{false: 100, true: 200}[tc.other] || q.Queued {
				t.Fatalf("цена продления %+v (%v): докупленные устройства закончившегося периода не оплачиваются", q, err)
			}
			before := e.balance(t)
			tc.do(t, e, tariffID)

			cur, _ := e.c.Sub(ctx, e.user.ID)
			if !cur.ExpiresAt.Equal(now.Add(time.Duration(tc.days)*day)) || cur.TariffID != tariffID || cur.Status != core.SubActive {
				t.Fatalf("новый период: %+v", cur)
			}
			if cur.ExtraDevices != 0 || !cur.ExtraDevicesUntil.IsZero() || cur.ExtraTrafficBytes != 0 || !cur.ExtraTrafficUntil.IsZero() {
				t.Fatalf("докупленное перешло в новый период: %+v", cur)
			}
			if spent := before - e.balance(t); spent != tc.price {
				t.Fatalf("списано %d, ждали %d", spent, tc.price)
			}
			e.process(t)
			if pu, _ := e.panel.User("u1001"); !pu.Enabled || pu.Devices != 3 {
				t.Fatalf("в панели: включён %v, устройств %d, ждали 3 по тарифу", pu.Enabled, pu.Devices)
			}
		})
	}
}

// Возврат во время мягкого доступа, который баланс не покрыл: дата окончания не сдвигается вперёд,
// мягкий доступ кончается сразу, а следующее продление считается от дня покупки, лишних дней нет.
func TestRefundInGraceEndsGrace(t *testing.T) {
	e := newPayEnv(t)
	ctx := context.Background()
	graceOn(t, e.env)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 30000})
	p, _, err := e.c.CreatePayment(ctx, e.user.ID, "fake", 30000)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.c.Credit(ctx, "fake", core.GatewayEvent{ExternalID: p.ExternalID, ExtAmount: 30000, Status: core.PayPaid}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.Buy(ctx, e.user.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	sub, _ := e.c.Sub(ctx, e.user.ID)
	end := sub.ExpiresAt

	e.clock.Add(end.Sub(t0) + time.Minute)
	if _, err := e.c.ExpireDue(ctx); err != nil {
		t.Fatal(err)
	}
	if s, _ := e.c.Sub(ctx, e.user.ID); !s.InGrace(e.clock.Now()) {
		t.Fatalf("мягкий доступ не начался: %+v", s)
	}
	e.clock.Add(day)
	if err := e.c.Credit(ctx, "fake", core.GatewayEvent{ExternalID: p.ExternalID, ExtAmount: 30000, Status: core.PayRefunded}); err != nil {
		t.Fatal(err)
	}
	cut, _ := e.c.Sub(ctx, e.user.ID)
	if cut.ExpiresAt.After(end) || cut.InGrace(e.clock.Now()) || cut.Live(e.clock.Now()) {
		t.Fatalf("после возврата: до %v (было %v), мягкий до %v", cut.ExpiresAt, end, cut.GraceUntil)
	}
	e.process(t)
	if pu, _ := e.panel.User("u1001"); pu.Enabled {
		t.Fatal("после возврата абонент остался включён в панели")
	}

	e.clock.Add(day)
	e.topup(t, 30000)
	renewed := e.clock.Now()
	if _, err := e.c.Buy(ctx, e.user.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	if s, _ := e.c.Sub(ctx, e.user.ID); !s.ExpiresAt.Equal(renewed.Add(30 * day)) {
		t.Fatalf("продление после возврата до %v, ждали %v", s.ExpiresAt, renewed.Add(30*day))
	}
	if n, err := e.c.ExpireDue(ctx); err != nil || n != 0 {
		t.Fatalf("продлённая подписка истекла: %d %v", n, err)
	}
}
