package core_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

// firstSub оформляет подписку кассы так, как это делает Platega: абонент выбрал тариф, касса выдала номер подписки,
// и он стал номером платежа в кассе. Отдаёт платёж и номер подписки.
func (e *subEnv) firstSub(t *testing.T) (core.Payment, string) {
	t.Helper()
	ctx := context.Background()
	if err := e.c.RememberBuy(ctx, e.user.ID, e.plan.ID, 30, price); err != nil {
		t.Fatal(err)
	}
	p, _, err := e.c.CreateSavingPayment(ctx, e.user.ID, "fake", price, "", e.req(true))
	if err != nil {
		t.Fatal(err)
	}
	return p, e.st.Payment(p.ID).ExternalID
}

// hookCharge проводит подписанное уведомление кассы о списании по подписке sub: у списания свой номер,
// нашего номера платежа в нём нет.
func (e *subEnv) hookCharge(sub, chargeID string, amount int64) error {
	ev, err := e.sg.Verify(e.sg.HookCharge(0, chargeID, sub, amount))
	if err != nil {
		return err
	}
	return e.c.Credit(context.Background(), "fake", ev)
}

// topups считает зачисления платежа id в истории денег.
func topups(st coretest.Inspect, id int64) int {
	n := 0
	for _, l := range st.AllLedger() {
		if l.RefType == "payment" && l.RefID == id {
			n++
		}
	}
	return n
}

// paidCount считает оплаченные платежи.
func paidCount(st coretest.Inspect) int {
	n := 0
	for _, p := range st.AllPayments() {
		if p.Status == core.PayPaid {
			n++
		}
	}
	return n
}

// Первое списание подписки кассы узнаётся по номеру подписки: ждущий платёж зачисляется один раз и получает
// номер списания, тариф из выбора покупается, автоплатёж включается. Повтор уведомления ничего не меняет,
// следующее списание с новым номером идёт продлением на срок согласия.
func TestSubscriptionFirstCharge(t *testing.T) {
	e := newSubEnv(t)
	p, sub := e.firstSub(t)
	start := e.clock.Now()
	steps := []struct {
		name   string
		at     time.Duration // когда пришло уведомление, от оформления
		charge string
		paid   int // оплаченных платежей после шага
		days   int // срок подписки от оформления
		renews int // сообщений «автоплатёж продлил»
	}{
		{"первое списание", 0, "charge-1", 1, 30, 0},
		{"повтор уведомления", time.Minute, "charge-1", 1, 30, 0},
		{"второе списание", month, "charge-2", 2, 60, 1},
		{"повтор второго списания", month + time.Minute, "charge-2", 2, 60, 1},
	}
	for _, s := range steps {
		e.clock.Add(start.Add(s.at).Sub(e.clock.Now()))
		if err := e.hookCharge(sub, s.charge, price); err != nil {
			t.Fatalf("%s: %v", s.name, err)
		}
		e.process(t)
		if err := moneyOK(t, e.st); err != nil {
			t.Fatalf("%s: %v", s.name, err)
		}
		if got := paidCount(e.st); got != s.paid || len(e.st.AllPayments()) != s.paid {
			t.Fatalf("%s: оплачено %d из %d платежей, ждали %d", s.name, got, len(e.st.AllPayments()), s.paid)
		}
		if got := e.sub(t).ExpiresAt; !got.Equal(start.AddDate(0, 0, s.days)) {
			t.Fatalf("%s: подписка до %v, ждали %d дней", s.name, got, s.days)
		}
		if b := e.balance(t); b != 0 {
			t.Fatalf("%s: на балансе осталось %d", s.name, b)
		}
		if got := e.sent("notify.recurring_ok"); got != s.renews {
			t.Fatalf("%s: сообщений о продлении %d, ждали %d", s.name, got, s.renews)
		}
	}
	first := e.st.Payment(p.ID)
	if first.Status != core.PayPaid || first.ExternalID != "charge-1" || topups(e.st, p.ID) != 1 {
		t.Fatalf("первый платёж: %s, номер %q, зачислений %d", first.Status, first.ExternalID, topups(e.st, p.ID))
	}
	cs := e.consent(t)
	if !cs.Scheduled || cs.Amount != price || cs.Days != 30 || e.sent("notify.recurring_on") != 1 {
		t.Fatalf("согласие: %+v, сообщений о включении %d", cs, e.sent("notify.recurring_on"))
	}
	if got := e.sg.Revoked(); len(got) != 0 {
		t.Fatalf("подписка отменена у кассы: %v", got)
	}
}

// Два одинаковых уведомления о первом списании разом: деньги зачислены один раз, тариф куплен один раз,
// согласие одно. На SQLite это настоящая гонка, на тестовом хранилище транзакции идут по одной.
func TestSubscriptionFirstChargeRace(t *testing.T) {
	e := newSubEnv(t)
	p, sub := e.firstSub(t)
	start := e.clock.Now()
	errs := race(func(int) error { return e.hookCharge(sub, "charge-1", price) })
	for i, err := range errs {
		if err != nil {
			t.Errorf("уведомление %d: %v", i, err)
		}
	}
	e.process(t)
	if err := moneyOK(t, e.st); err != nil {
		t.Fatal(err)
	}
	if n := topups(e.st, p.ID); n != 1 || len(e.st.AllPayments()) != 1 {
		t.Fatalf("зачислений %d, платежей %d", n, len(e.st.AllPayments()))
	}
	if got := e.sub(t).ExpiresAt; !got.Equal(start.AddDate(0, 0, 30)) || e.balance(t) != 0 {
		t.Fatalf("подписка до %v, баланс %d", got, e.balance(t))
	}
	if e.consent(t).Status != core.ConsentActive || e.sent("notify.recurring_on") != 1 || e.sent("notify.topup") != 1 {
		t.Fatalf("согласие включено %d раз, пополнение %d раз", e.sent("notify.recurring_on"), e.sent("notify.topup"))
	}
}

// Края первого списания: зачисляется только ждущий платёж подписки этой кассы на сумму подписки, номер списания
// обязателен. Отказ оставляет платёж с номером подписки, чтобы следующее верное уведомление его нашло.
func TestSubscriptionFirstChargeEdges(t *testing.T) {
	cases := []struct {
		name   string
		prep   func(t *testing.T, e *subEnv, sub string) string // отдаёт номер подписки в уведомлении
		ev     func(sub string) core.GatewayEvent
		err    error // nil: зачислено
		alerts int   // тревог админам о сумме, с ней платёж уходит на проверку
	}{
		{name: "сумма не та", ev: func(sub string) core.GatewayEvent {
			return core.GatewayEvent{ExternalID: "charge-1", ExtAmount: price - 100, Status: core.PayPaid, Subscription: sub}
		}, err: core.ErrAmountMismatch, alerts: 1},
		{name: "без номера списания", ev: func(sub string) core.GatewayEvent {
			return core.GatewayEvent{ExtAmount: price, Status: core.PayPaid, Subscription: sub}
		}, err: core.ErrNotFound},
		{name: "номер обычного платежа вместо подписки", prep: func(t *testing.T, e *subEnv, _ string) string {
			plain, _, err := e.c.CreatePayment(context.Background(), e.user.ID, "fake", price)
			if err != nil {
				t.Fatal(err)
			}
			return e.st.Payment(plain.ID).ExternalID
		}, ev: func(sub string) core.GatewayEvent {
			return core.GatewayEvent{ExternalID: "charge-1", ExtAmount: price, Status: core.PayPaid, Subscription: sub}
		}, err: core.ErrNotFound},
		{name: "способа в уведомлении нет", ev: func(sub string) core.GatewayEvent {
			return core.GatewayEvent{ExternalID: "charge-1", ExtAmount: price, Status: core.PayPaid, Subscription: sub}
		}},
		{name: "платёж уже истёк", prep: func(t *testing.T, e *subEnv, sub string) string {
			if err := e.cfg.Set("pay.pending_hours", "1"); err != nil {
				t.Fatal(err)
			}
			e.clock.Add(2 * time.Hour)
			if _, err := e.c.ReconcilePayments(context.Background()); err != nil {
				t.Fatal(err)
			}
			return sub
		}, ev: func(sub string) core.GatewayEvent {
			return core.GatewayEvent{ExternalID: "charge-1", ExtAmount: price, Status: core.PayPaid, Method: sub, Subscription: sub}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newSubEnv(t)
			p, sub := e.firstSub(t)
			if tc.prep != nil {
				sub = tc.prep(t, e, sub)
			}
			before := e.st.Payment(p.ID)
			for range 2 { // касса повторяет уведомление, пока не получит «принято»
				if err := e.c.Credit(context.Background(), "fake", tc.ev(sub)); !errors.Is(err, tc.err) {
					t.Fatalf("ждали %v, получили %v", tc.err, err)
				}
			}
			e.process(t)
			if err := moneyOK(t, e.st); err != nil {
				t.Fatal(err)
			}
			alerts := 0
			for _, a := range e.notes.ToAdmins {
				if a.Key == "admin.amount_mismatch" {
					alerts++
				}
			}
			if alerts != tc.alerts {
				t.Fatalf("тревог о сумме %d, ждали %d", alerts, tc.alerts)
			}
			got := e.st.Payment(p.ID)
			if tc.err != nil {
				if tc.alerts > 0 {
					before.Status = core.PayReview
				}
				if got.Status != before.Status || got.ExternalID != before.ExternalID || paidCount(e.st) != 0 || e.balance(t) != 0 {
					t.Fatalf("отказ изменил платёж: было %s %q, стало %s %q, баланс %d", before.Status, before.ExternalID,
						got.Status, got.ExternalID, e.balance(t))
				}
				if _, err := e.c.LiveConsent(context.Background(), e.user.ID); !errors.Is(err, core.ErrNoConsent) {
					t.Fatalf("согласие без зачисления: %v", err)
				}
				return
			}
			if got.Status != core.PayPaid || got.ExternalID != "charge-1" || topups(e.st, p.ID) != 1 {
				t.Fatalf("платёж: %s, номер %q, зачислений %d", got.Status, got.ExternalID, topups(e.st, p.ID))
			}
			// Способ подписки кассы это её номер: по нему следующее списание найдёт согласие.
			if err := e.hookCharge(sub, "charge-2", price); err != nil {
				t.Fatal(err)
			}
			if e.consent(t).Status != core.ConsentActive || paidCount(e.st) != 2 {
				t.Fatalf("второе списание по согласию: оплачено %d", paidCount(e.st))
			}
		})
	}
}

// Первый платёж подписки абонент платит сам, как пополнение: «Баланс пополнен», «Автоплатёж подключён» и покупка
// тарифа из выбора. Покупка не вышла (цена выросла, пока абонент подтверждал подписку в банке): деньги на балансе,
// и абонент видит новую цену.
func TestSubscriptionFirstChargeMessages(t *testing.T) {
	cases := []struct {
		name    string
		price   int64 // цена тарифа к первому списанию
		want    []string
		balance int64
	}{
		{"тариф куплен из выбора", price, []string{"notify.topup", "notify.recurring_on", "notify.bought"}, 0},
		{"покупка не вышла", 30000, []string{"notify.topup", "notify.recurring_on", "notify.price_changed"}, price},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newSubEnv(t)
			_, sub := e.firstSub(t)
			if tc.price != price {
				if _, err := e.c.SaveTariff(context.Background(), core.AsActor(owner), core.Tariff{ID: e.plan.ID, Name: "Месяц",
					Active: true, Periods: []core.Period{{Days: 30, Price: tc.price}}, Squads: []string{"a", "b"}, Version: tariffVersion(t, e.c, e.plan.ID)}); err != nil {
					t.Fatal(err)
				}
			}
			e.process(t)
			e.notes.ToUsers = nil
			if err := e.hookCharge(sub, "charge-1", price); err != nil {
				t.Fatal(err)
			}
			e.process(t)
			if err := moneyOK(t, e.st); err != nil {
				t.Fatal(err)
			}
			var keys []string
			for _, n := range e.notes.ToUsers {
				keys = append(keys, n.Key)
			}
			if !slices.Equal(keys, tc.want) || e.balance(t) != tc.balance {
				t.Fatalf("сообщения после первого списания: %v, ждали %v; баланс %d, ждали %d", keys, tc.want, e.balance(t), tc.balance)
			}
		})
	}
}
