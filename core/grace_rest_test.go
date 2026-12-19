package core_test

import (
	"context"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Короткое продление в мягком доступе не отнимает его остаток: дни от админа или покупка, которые кончаются раньше
// конца мягкого доступа, после себя возвращают абонента в мягкий доступ до прежнего конца, а не отключают.
// Нового полного мягкого доступа на новую дату нет: один раз на окончание.
func TestGraceShortRenewalKeepsRest(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name  string
		grace int // дней мягкого доступа
		at    time.Duration
		renew func(t *testing.T, e *env) // продление в мягком доступе в момент end+at
	}{
		{name: "день от админа", grace: 3, at: 12 * time.Hour, renew: func(t *testing.T, e *env) {
			if _, err := e.c.GrantDays(ctx, core.AsActor(owner), e.user.ID, 1); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "покупка трёх дней", grace: 10, at: 5 * gDay, renew: func(t *testing.T, e *env) {
			tr, err := e.c.SaveTariff(ctx, core.AsActor(owner), core.Tariff{Name: "Три дня", Active: true, Devices: 3,
				TrafficBytes: 100 << 30, Squads: []string{"sq-main"}, Periods: []core.Period{{Days: 3, Price: 100}}})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := e.c.Buy(ctx, e.user.ID, tr.ID, 3); err != nil {
				t.Fatal(err)
			}
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newEnv(t)
			graceOn(t, e)
			if err := e.cfg.Set("grace.days", itoa(c.grace)); err != nil {
				t.Fatal(err)
			}
			end := e.boughtLimited(t).ExpiresAt
			rest := end.Add(time.Duration(c.grace) * gDay)
			e.clock.Add(end.Add(time.Minute).Sub(e.clock.Now()))
			e.c.ExpireDue(ctx)
			e.clock.Add(end.Add(c.at).Sub(e.clock.Now()))
			c.renew(t, e)
			got, _ := e.c.Sub(ctx, e.user.ID)
			if !got.ExpiresAt.Before(rest) || !got.GraceUntil.IsZero() {
				t.Fatalf("после продления: %+v", got)
			}

			e.clock.Add(got.ExpiresAt.Add(time.Minute).Sub(e.clock.Now()))
			if n, err := e.c.ExpireDue(ctx); err != nil || n != 0 {
				t.Fatalf("продление кончилось раньше мягкого доступа, а подписка истекла: %d %v", n, err)
			}
			got, _ = e.c.Sub(ctx, e.user.ID)
			if !got.Live(e.clock.Now()) || !got.EndsAt().Equal(rest) {
				t.Fatalf("доступ до %v, ждали до %v: %+v", got.EndsAt(), rest, got)
			}
			e.process(t)
			if pu, _ := e.panel.User("u1001"); !pu.Enabled || !pu.ExpireAt.Equal(rest) {
				t.Fatalf("абонент в панели: %+v", pu)
			}

			e.clock.Add(rest.Add(time.Minute).Sub(e.clock.Now()))
			if n, _ := e.c.ExpireDue(ctx); n != 1 {
				t.Fatalf("остаток мягкого доступа кончился, а подписка не истекла: %d", n)
			}
		})
	}
}
