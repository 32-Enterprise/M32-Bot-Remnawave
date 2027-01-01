package core_test

import (
	"context"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// refundCharge возвращает последнее списание автоплатежа до его подтверждения: вебхуком возврата или так,
// что возврат видит только сверка зависшей попытки через 2 часа.
func (e *recEnv) refundCharge(t *testing.T, hook bool) core.Payment {
	t.Helper()
	ch := e.gw.Charges()
	if len(ch) != 1 {
		t.Fatalf("списаний %d, ждали одно", len(ch))
	}
	p := e.st.Payment(ch[0].PaymentID)
	if hook {
		err := e.c.Credit(context.Background(), "fake", core.GatewayEvent{PaymentID: p.ID, ExternalID: p.ExternalID,
			Status: core.PayRefunded})
		if err != nil {
			t.Fatal(err)
		}
	} else {
		e.gw.Refunded = map[string]bool{p.ExternalID: true}
		e.clock.Add(2*time.Hour + time.Minute)
	}
	e.charge(t)
	if st := e.st.Payment(p.ID).Status; st != core.PayRefunded {
		t.Fatalf("платёж списания %s, ждали refunded", st)
	}
	return p
}

// Списание автоплатежа вернули до подтверждения: попытка закрывается без отказа, возвращённое в этом периоде
// не списывается снова, а платный пробный дальше идёт как без автоплатежа: тариф с баланса или окончание.
func TestRefundedAttemptIsClosed(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name  string
		hook  bool
		money int64 // на балансе к концу пробного
	}{
		{name: "вебхук возврата, денег нет", hook: true},
		{name: "вебхук возврата, тариф с баланса", hook: true, money: price},
		{name: "возврат увидела сверка", hook: false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newTrialEnv(t, "paid")
			p, _, err := e.c.CreateSavingPayment(ctx, e.user.ID, "fake", trialPrice, "",
				core.ConsentRequest{TariffID: e.plan.ID, Days: 30, Agree: true, Amount: price, Trial: true})
			if err != nil {
				t.Fatal(err)
			}
			e.paid(t, p, pmRef)
			if _, err := e.buyTrial(t, "trial-key-00000104"); err != nil {
				t.Fatal(err)
			}
			e.gw.LoseResponse = true
			e.beforeEnd(t, 30)
			e.charge(t)
			e.refundCharge(t, c.hook)
			e.clock.Add(25 * time.Hour) // повтор после отказа уже прошёл бы
			e.charge(t)
			if n := len(e.gw.Charges()); n != 1 || e.sent("notify.recurring_retry") != 0 {
				t.Fatalf("списаний %d, сообщений о повторе %d: возвращённое списание повторили", n, e.sent("notify.recurring_retry"))
			}
			if cs := e.consent(t); cs.Status != core.ConsentActive || cs.Fails != 0 {
				t.Fatalf("согласие после возврата: %+v", cs)
			}
			if c.money > 0 {
				e.topup(t, c.money)
			}
			e.clock.Add(6 * time.Hour) // пробный кончился
			if _, err := e.c.ExpireDue(ctx); err != nil {
				t.Fatal(err)
			}
			e.process(t)
			s := e.sub(t)
			if c.money > 0 {
				if s.Trial || s.TariffID != e.plan.ID || e.sent("notify.after_trial") != 1 {
					t.Fatalf("тариф после пробного не включился с баланса: %+v", s)
				}
			} else if s.Status != core.SubExpired || e.sent("notify.trial_expired") != 1 {
				t.Fatalf("пробный не закончился: %+v, сообщений %d", s, e.sent("notify.trial_expired"))
			}
			if e.balance(t) != 0 {
				t.Fatalf("баланс %d", e.balance(t))
			}
			if err := moneyOK(t, e.st); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// У обычной подписки после возврата списания продлевает баланс, как после отказа, повтор которого не успевает.
func TestRefundedAttemptBalanceRenews(t *testing.T) {
	e := newRecEnv(t)
	e.subscribe(t, pmRef)
	ctx := context.Background()
	if err := e.c.SetAutoRenew(ctx, e.user.ID, true); err != nil {
		t.Fatal(err)
	}
	e.topup(t, price)
	end := e.sub(t).ExpiresAt
	e.gw.LoseResponse = true
	e.beforeEnd(t, 20)
	e.charge(t)
	if n, _ := e.c.AutoRenewDue(ctx); n != 0 {
		t.Fatal("баланс продлил, пока списание ждёт ответа кассы")
	}
	e.refundCharge(t, true)
	if n, _ := e.c.AutoRenewDue(ctx); n != 1 || !e.sub(t).ExpiresAt.Equal(end.Add(month)) {
		t.Fatalf("после возврата списания баланс не продлил: %d, до %v", n, e.sub(t).ExpiresAt)
	}
	e.clock.Add(25 * time.Hour)
	e.charge(t)
	if n := len(e.gw.Charges()); n != 1 || e.balance(t) != 0 {
		t.Fatalf("списаний %d, баланс %d", n, e.balance(t))
	}
	if err := moneyOK(t, e.st); err != nil {
		t.Fatal(err)
	}
}

// Списание этого срока вернули, подписка ушла в мягкий доступ: автоплатёж в мягком доступе тот же срок не списывает.
func TestRefundedAttemptNotRetriedInGrace(t *testing.T) {
	e := newRecEnv(t)
	graceOn(t, e.env)
	e.subscribe(t, pmRef)
	ctx := context.Background()
	end := e.sub(t).ExpiresAt
	e.gw.LoseResponse = true
	e.beforeEnd(t, 20)
	e.charge(t)
	e.refundCharge(t, true)
	e.clock.Add(end.Sub(e.clock.Now()) + time.Minute)
	if n, err := e.c.ExpireDue(ctx); err != nil || n != 0 {
		t.Fatalf("подписка не ушла в мягкий доступ: %d %v", n, err)
	}
	if s := e.sub(t); !s.InGrace(e.clock.Now()) {
		t.Fatalf("подписка не в мягком доступе: %+v", s)
	}
	for range 3 {
		e.charge(t)
		e.clock.Add(25 * time.Hour)
	}
	if n := len(e.gw.Charges()); n != 1 || e.sent("notify.recurring_retry") != 0 {
		t.Fatalf("списаний %d, сообщений о повторе %d: возвращённое списание повторили в мягком доступе", n, e.sent("notify.recurring_retry"))
	}
	if cs := e.consent(t); cs.Status != core.ConsentActive || cs.Fails != 0 {
		t.Fatalf("согласие: %+v", cs)
	}
}
