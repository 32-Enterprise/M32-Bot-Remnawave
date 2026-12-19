package core_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
	"github.com/32-Enterprise/worker/pay/gatewaytest"
)

// unsubscribe отписывает почтового абонента от писем: дальше ему идут только служебные.
func (e *emailEnv) unsubscribe(t *testing.T) {
	t.Helper()
	if err := e.c.SetMailSubscription(context.Background(), e.u.ID, false); err != nil {
		t.Fatal(err)
	}
}

// mailsSince отдаёт ключи писем, ушедших после первых n.
func mailsSince(m *coretest.Mailer, n int) []string {
	var keys []string
	for _, msg := range m.Messages()[n:] {
		keys = append(keys, msg.Key)
	}
	return keys
}

// Письма об автопродлении с баланса служебные, как чек о покупке: они приходят и после отписки.
func TestUnsubscribedGetsAutoRenewMail(t *testing.T) {
	cases := []struct {
		name  string
		spare int64 // сколько остаётся на балансе после покупки
		cut   bool  // у тарифа больше нет срока подписки
		want  string
	}{
		{"продлено", 100, false, "notify.autorenew_ok"},
		{"не хватило денег", 0, false, "notify.autorenew_fail"},
		{"срока у тарифа больше нет", 100, true, "notify.autorenew_off"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newEmailEnv(t)
			ctx := context.Background()
			tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
			if _, err := e.c.AdminAdjust(ctx, core.AsActor(owner), e.u.ID, 100+tc.spare, "тест"); err != nil {
				t.Fatal(err)
			}
			if _, err := e.c.Buy(ctx, e.u.ID, tr.ID, 30); err != nil {
				t.Fatal(err)
			}
			if err := e.c.SetAutoRenew(ctx, e.u.ID, true); err != nil {
				t.Fatal(err)
			}
			e.unsubscribe(t)
			if tc.cut {
				tr.Periods = []core.Period{{Days: 90, Price: 300}}
				if _, err := e.c.SaveTariff(ctx, core.AsActor(owner), tr); err != nil {
					t.Fatal(err)
				}
			}
			e.process(t)
			before := len(e.mail.Messages())
			e.clock.Add(29 * 24 * time.Hour)
			if _, err := e.c.AutoRenewDue(ctx); err != nil {
				t.Fatal(err)
			}
			e.process(t)
			if got := mailsSince(e.mail, before); !slices.Equal(got, []string{tc.want}) {
				t.Fatalf("письма после автопродления: %v, ждали %s", got, tc.want)
			}
		})
	}
}

// newMailRecEnv это почтовый абонент с кассой автоплатежа картой, отписанный от писем.
func newMailRecEnv(t *testing.T) (*recEnv, *coretest.Mailer) {
	t.Helper()
	em := newEmailEnv(t)
	gw := gatewaytest.NewFakeRecurrer("s")
	for k, v := range map[string]string{"fake.enabled": "true", "recurring.enabled": "true", "legal.offer_url": ""} {
		if err := em.cfg.Set(k, v); err != nil {
			t.Fatal(err)
		}
	}
	em.c = core.New(core.Deps{Store: em.st, Clock: em.clock, Config: em.cfg, Panel: em.panel, Notifier: em.notes, Mailer: em.mail,
		OwnerID: owner, Gateways: []core.Gateway{gw}, Methods: em.cfg})
	e := &recEnv{env: em.env, gw: gw, plan: em.tariff(t, "Месяц", core.Period{Days: 30, Price: price})}
	e.subscribe(t, pmRef)
	em.unsubscribe(t)
	return e, em.mail
}

// Списание автоплатежа картой: абонент получает одно письмо о том, что стало с подпиской, и после отписки тоже.
// Деньги списания ушли на продление, поэтому письма «Баланс пополнен» нет. Подписку уже продлили с баланса:
// деньги остались на балансе, и письмо говорит об этом.
func TestUnsubscribedGetsAutopayMail(t *testing.T) {
	cases := []struct {
		name string
		meet func(t *testing.T, e *recEnv) // пока касса не ответила на списание
		want string
	}{
		{"продлено", func(*testing.T, *recEnv) {}, "notify.recurring_ok"},
		{"продлить нельзя", func(t *testing.T, e *recEnv) {
			tr := e.plan
			tr.Periods = []core.Period{{Days: 90, Price: 3 * price}}
			if _, err := e.c.SaveTariff(context.Background(), core.AsActor(owner), tr); err != nil {
				t.Fatal(err)
			}
		}, "notify.recurring_failed"},
		{"уже продлено с баланса", func(t *testing.T, e *recEnv) {
			e.topup(t, price)
			if _, err := e.c.Buy(context.Background(), e.user.ID, e.plan.ID, 30); err != nil {
				t.Fatal(err)
			}
		}, "notify.topup"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e, mail := newMailRecEnv(t)
			e.beforeEnd(t, 47)
			if n := e.charge(t); n != 1 {
				t.Fatalf("списаний %d, ждали 1", n)
			}
			tc.meet(t, e)
			e.process(t)
			before := len(mail.Messages())
			e.confirmCharge(t)
			e.process(t)
			if got := mailsSince(mail, before); !slices.Equal(got, []string{tc.want}) {
				t.Fatalf("письма после списания: %v, ждали %s", got, tc.want)
			}
		})
	}
}

// Списание подписки, которую ведёт касса: в Telegram одно сообщение о продлении, без «Баланс пополнен».
func TestSubscriptionChargeOneMessage(t *testing.T) {
	e := newSubEnv(t)
	e.subscribe(t)
	end := e.sub(t).ExpiresAt
	e.clock.Add(end.Sub(e.clock.Now()))
	e.notes.ToUsers = nil
	if err := e.renewal("charge-2", price); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	var keys []string
	for _, n := range e.notes.ToUsers {
		keys = append(keys, n.Key)
	}
	if !slices.Equal(keys, []string{"notify.recurring_ok"}) {
		t.Fatalf("сообщения после списания: %v", keys)
	}
}
