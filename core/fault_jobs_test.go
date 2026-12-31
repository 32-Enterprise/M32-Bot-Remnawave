package core_test

import (
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

// recCharged это абонент с согласием, у которого подошло окно списания (за 47 часов до конца).
func recCharged(t *testing.T) *recEnv {
	t.Helper()
	e := newRecEnv(t)
	e.subscribe(t, pmRef)
	e.beforeEnd(t, 47)
	return e
}

// TestFaultRecurring: сбой хранилища в автоплатеже не списывает дважды и не теряет деньги, следующий прогон
// задачи доводит списание, отказ и разбор зависшей попытки до того же итога, что без сбоя.
func TestFaultRecurring(t *testing.T) {
	sweep(t, []sweepCase{
		{name: "списание в окне", swallow: true, heal: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := recCharged(t)
			return e.st, func() error { _, err := e.c.ChargeDue(ctxBg); return err }
		}},
		{name: "отказ кассы", swallow: true, heal: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := recCharged(t)
			e.gw.Decline[pmRef] = true
			return e.st, func() error { _, err := e.c.ChargeDue(ctxBg); return err }
		}},
		{name: "зависшая попытка", swallow: true, heal: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := recCharged(t)
			e.gw.Down = true
			e.charge(t)
			e.gw.Down = false
			e.clock.Add(3 * time.Hour)
			return e.st, func() error { _, err := e.c.ChargeDue(ctxBg); return err }
		}},
		{name: "оплаченная попытка без вебхука", swallow: true, heal: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := recCharged(t)
			e.charge(t)
			for _, ch := range e.gw.Charges() {
				e.gw.Paid[e.st.Payment(ch.PaymentID).ExternalID] = true
			}
			e.clock.Add(3 * time.Hour)
			return e.st, func() error { _, err := e.c.ChargeDue(ctxBg); return err }
		}},
		{name: "возвращённая попытка", swallow: true, heal: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := recCharged(t)
			e.gw.LoseResponse = true
			e.charge(t)
			p := e.st.Payment(e.gw.Charges()[0].PaymentID)
			if err := e.c.Credit(ctxBg, "fake", core.GatewayEvent{PaymentID: p.ID, ExternalID: p.ExternalID, Status: core.PayRefunded}); err != nil {
				t.Fatal(err)
			}
			return e.st, func() error { _, err := e.c.ChargeDue(ctxBg); return err }
		}},
		{name: "возврат видит сверка", swallow: true, heal: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := recCharged(t)
			e.gw.LoseResponse = true
			e.charge(t)
			e.gw.Refunded = map[string]bool{e.st.Payment(e.gw.Charges()[0].PaymentID).ExternalID: true}
			e.clock.Add(3 * time.Hour)
			return e.st, func() error { _, err := e.c.ChargeDue(ctxBg); return err }
		}},
		{name: "вебхук списания", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := recCharged(t)
			e.charge(t)
			ch := e.gw.Charges()[0]
			p := e.st.Payment(ch.PaymentID)
			return e.st, func() error {
				return e.c.Credit(ctxBg, "fake", core.GatewayEvent{PaymentID: p.ID, ExternalID: p.ExternalID, ExtAmount: p.ExtAmount, Status: core.PayPaid})
			}
		}},
		{name: "оплата с согласием", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newRecEnv(t)
			p, _, err := e.c.CreateSavingPayment(ctxBg, e.user.ID, "fake", price, "", e.req(true))
			if err != nil {
				t.Fatal(err)
			}
			saved := e.st.Payment(p.ID)
			return e.st, func() error {
				return e.c.Credit(ctxBg, "fake", core.GatewayEvent{PaymentID: p.ID, ExternalID: saved.ExternalID, ExtAmount: saved.ExtAmount,
					Status: core.PayPaid, Method: pmRef})
			}
		}},
		{name: "отключение абонентом", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newRecEnv(t)
			e.subscribe(t, pmRef)
			return e.st, func() error { return e.c.DisableRecurring(ctxBg, e.user.ID) }
		}},
		{name: "отключение админом", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newRecEnv(t)
			e.subscribe(t, pmRef)
			return e.st, func() error { return e.c.AdminDisableRecurring(ctxBg, core.AsActor(owner), e.user.ID) }
		}},
		{name: "бан отзывает согласие", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newRecEnv(t)
			e.subscribe(t, pmRef)
			return e.st, func() error { return e.c.Ban(ctxBg, core.AsActor(owner), e.user.ID, "тест") }
		}},
		{name: "согласие на новую цену", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newRecEnv(t)
			e.subscribe(t, pmRef)
			if _, err := e.c.SaveTariff(ctxBg, core.AsActor(owner), core.Tariff{ID: e.plan.ID, Name: "Месяц", Active: true,
				Periods: []core.Period{{Days: 30, Price: 30000}}, Squads: []string{"a", "b"}, Version: tariffVersion(t, e.c, e.plan.ID)}); err != nil {
				t.Fatal(err)
			}
			e.beforeEnd(t, 47)
			e.charge(t) // смена цены приостанавливает согласие
			return e.st, func() error { _, err := e.c.ConfirmConsent(ctxBg, e.user.ID, e.plan.ID, 30000); return err }
		}},
		// heal: касса повторяет уведомление, пока не получит «принято», и повтор доводит продление.
		{name: "списание подписки кассы", heal: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newSubEnv(t)
			e.subscribe(t)
			end := e.sub(t).ExpiresAt
			e.clock.Add(end.Sub(e.clock.Now()))
			return e.st, func() error { return e.renewal("charge-2", price) }
		}},
		{name: "первое списание подписки кассы", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newSubEnv(t)
			_, sub := e.firstSub(t)
			return e.st, func() error { return e.hookCharge(sub, "charge-1", price) }
		}},
		{name: "позднее списание подписки после ручного продления", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newSubEnv(t)
			e.subscribe(t)
			e.clock.Add(e.sub(t).ExpiresAt.Sub(e.clock.Now()) + time.Minute)
			if err := e.hookState(subRef, "past_due"); err != nil {
				t.Fatal(err)
			}
			e.topup(t, price)
			if _, err := e.c.Buy(ctxBg, e.user.ID, e.plan.ID, 30); err != nil {
				t.Fatal(err)
			}
			return e.st, func() error { return e.renewal("charge-late", price) }
		}},
		{name: "списание подписки без согласия", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newSubEnv(t)
			e.subscribe(t)
			if err := e.c.DisableRecurring(ctxBg, e.user.ID); err != nil {
				t.Fatal(err)
			}
			return e.st, func() error { return e.renewal("charge-2", price) }
		}},
		{name: "закрытие предложения подписки кассы", swallow: true, heal: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newSubEnv(t)
			e.firstSub(t)
			e.clock.Add(25 * time.Hour)
			return e.st, func() error { _, err := e.c.ChargeDue(ctxBg); return err }
		}},
		{name: "первое списание после закрытого предложения", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newSubEnv(t)
			_, sub := e.firstSub(t)
			e.clock.Add(25 * time.Hour)
			e.charge(t)
			return e.st, func() error { return e.hookCharge(sub, "charge-1", price) }
		}},
		{name: "продление с баланса после просрочки кассы", swallow: true, heal: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newSubEnv(t)
			e.subscribe(t)
			if err := e.c.SetAutoRenew(ctxBg, e.user.ID, true); err != nil {
				t.Fatal(err)
			}
			e.clock.Add(e.sub(t).ExpiresAt.Sub(e.clock.Now()) + time.Minute)
			if _, err := e.c.ExpireDue(ctxBg); err != nil {
				t.Fatal(err)
			}
			if err := e.hookState(subRef, "past_due"); err != nil {
				t.Fatal(err)
			}
			e.topup(t, price)
			return e.st, func() error { _, err := e.c.AutoRenewDue(ctxBg); return err }
		}},
		{name: "сверка подписки без уведомления о продлении", swallow: true, heal: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newSubEnv(t)
			e.subscribe(t)
			e.sg.Sub[subRef] = core.GatewayEvent{ChargedUnseen: true}
			e.clock.Add(e.sub(t).ExpiresAt.Sub(e.clock.Now()) + time.Hour)
			return e.st, func() error { _, err := e.c.ReconcilePayments(ctxBg); return err }
		}},
		{name: "отмена подписки у кассы", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newSubEnv(t)
			_, sub := e.firstSub(t)
			if err := e.hookCharge(sub, "charge-1", price); err != nil {
				t.Fatal(err)
			}
			return e.st, func() error { return e.hookState(sub, "cancelled") }
		}},
		{name: "просрочка подписки у кассы", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newSubEnv(t)
			_, sub := e.firstSub(t)
			if err := e.hookCharge(sub, "charge-1", price); err != nil {
				t.Fatal(err)
			}
			return e.st, func() error { return e.hookState(sub, "past_due") }
		}},
		{name: "сверка платежа подписки", swallow: true, heal: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newSubEnv(t)
			_, sub := e.firstSub(t)
			e.sg.Sub[sub] = core.GatewayEvent{Status: core.PayFailed}
			e.clock.Add(2 * time.Minute)
			return e.st, func() error { _, err := e.c.ReconcilePayments(ctxBg); return err }
		}},
	})
}

// TestFaultJobs: сбой хранилища в фоновой задаче не теряет деньги, следующий прогон доводит её до того же итога.
func TestFaultJobs(t *testing.T) {
	sweep(t, []sweepCase{
		{name: "истечение", swallow: true, heal: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newEnv(t)
			e.bought(t)
			e.clock.Add(31 * 24 * time.Hour)
			return e.st, func() error { _, err := e.c.ExpireDue(ctxBg); return err }
		}},
		{name: "напоминания", swallow: true, heal: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newEnv(t)
			e.bought(t)
			e.clock.Add(28 * 24 * time.Hour)
			return e.st, func() error { _, err := e.c.RemindDue(ctxBg); return err }
		}},
		{name: "напоминание конца пробного", swallow: true, heal: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newEnv(t)
			if _, err := e.c.Trial(ctxBg, e.user.ID); err != nil {
				t.Fatal(err)
			}
			e.clock.Add(3*24*time.Hour - 2*time.Hour)
			return e.st, func() error { _, err := e.c.RemindDue(ctxBg); return err }
		}},
		{name: "автопродление с баланса", swallow: true, heal: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newEnv(t)
			e.bought(t)
			if err := e.c.SetAutoRenew(ctxBg, e.user.ID, true); err != nil {
				t.Fatal(err)
			}
			e.clock.Add(29 * 24 * time.Hour)
			return e.st, func() error { _, err := e.c.AutoRenewDue(ctxBg); return err }
		}},
		{name: "возврат подарков по сроку", swallow: true, heal: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e, tr := boughtEnv(t)
			giftFor(t, e, tr, 30, giftKey)
			e.clock.Add(31 * 24 * time.Hour)
			return e.st, func() error { _, err := e.c.RefundDueGifts(ctxBg); return err }
		}},
		{name: "сверка платежей", swallow: true, heal: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newPayEnv(t)
			paid, _, err := e.c.CreatePayment(ctxBg, e.user.ID, "fake", 30000)
			if err != nil {
				t.Fatal(err)
			}
			if _, _, err := e.c.CreatePayment(ctxBg, e.user.ID, "fake", 20000); err != nil {
				t.Fatal(err)
			}
			e.fake.Paid[paid.ExternalID] = true
			e.clock.Add(25 * time.Hour)
			return e.st, func() error { _, err := e.c.ReconcilePayments(ctxBg); return err }
		}},
		{name: "очередь", swallow: true, heal: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e, tr := boughtEnv(t)
			if _, err := e.c.Buy(ctxBg, e.user.ID, tr.ID, 30); err != nil {
				t.Fatal(err)
			}
			return e.st, func() error { _, err := e.c.ProcessDue(ctxBg); return err }
		}},
		{name: "звёзды: продление и отмена при бане", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e, _ := newStarSubsEnv(t)
			return e.st, func() error { return e.c.Ban(ctxBg, core.AsActor(owner), e.user.ID, "тест") }
		}},
		{name: "звёзды: возврат с подарком", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newStarsEnv(t)
			p, inv, err := e.c.CreatePayment(ctxBg, e.user.ID, "stars", 30000)
			if err != nil {
				t.Fatal(err)
			}
			if err := e.c.Credit(ctxBg, "stars", core.GatewayEvent{PaymentID: p.ID, ExternalID: "charge-9", ExtAmount: inv.ExtAmount, Status: core.PayPaid}); err != nil {
				t.Fatal(err)
			}
			giftFor(t, e.env, e.tariff, 30, giftKey)
			return e.st, func() error { return e.c.RefundStars(ctxBg, core.AsActor(owner), p.ID) }
		}},
	})
}

// Сбой базы, когда согласие перечитывается перед вызовом кассы, не расходует попытку: она ждёт, и следующий прогон
// отправляет списание тем же ключом первой попытки. Отказ кассы после этого ещё оставляет вторую попытку через сутки.
func TestFaultConsentRecheckKeepsAttempt(t *testing.T) {
	f := &fault{}
	faults.Store(t, f)
	t.Cleanup(func() { faults.Delete(t) })
	e := recCharged(t)
	e.gw.Decline[pmRef] = true
	f.armName("Tx.Consent", 1) // первое чтение согласия в chargeOne, второе перед кассой
	if _, err := e.c.ChargeDue(ctxBg); err != nil {
		t.Fatal(err)
	}
	if where, ok := f.fired(); !ok || where != "Tx.Consent" {
		t.Fatalf("сбой не сработал на перечитывании согласия: %q", where)
	}
	f.arm(0)
	if n := e.gw.Calls(); n != 0 {
		t.Fatalf("при сбое касса получила %d списаний", n)
	}
	if got := e.payments()[core.PayPending]; got != 1 {
		t.Fatalf("ждущих платежей %d, ждали 1: попытка закрыта сбоем", got)
	}
	e.clock.Add(2 * time.Minute)
	e.charge(t) // первая попытка уходит кассе и получает отказ
	if n := e.gw.Calls(); n != 1 {
		t.Fatalf("после сбоя ждали одно обращение к кассе, было %d", n)
	}
	e.gw.Decline[pmRef] = false
	e.clock.Add(25 * time.Hour)
	e.charge(t)
	list := e.gw.Charges()
	if len(list) != 1 || !strings.HasSuffix(list[0].Key, ":2") {
		t.Fatalf("после отказа ждали списание второй попытки, получили %+v", list)
	}
}
