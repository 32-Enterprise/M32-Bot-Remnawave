package core_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Касса сообщила, что оплата проведена больше чем за 5 минут до создания платежа: это оплата другого счёта с тем же
// номером, она не зачисляется, платёж ждёт. В пределах 5 минут (часы кассы спешат) оплата зачисляется.
func TestCreditPaidBeforePayment(t *testing.T) {
	ctx := context.Background()
	e := newPayEnv(t)
	p, _, err := e.c.CreatePayment(ctx, e.user.ID, "fake", 30000)
	if err != nil {
		t.Fatal(err)
	}
	ev := core.GatewayEvent{ExternalID: p.ExternalID, ExtAmount: 30000, Status: core.PayPaid, ExtPaidAt: t0.Add(-time.Hour)}
	if err := e.c.Credit(ctx, "fake", ev); !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("оплата за час до платежа: ждали ErrInvalid, получили %v", err)
	}
	if got := e.st.Payment(p.ID); got.Status != core.PayPending || e.balance(t) != 0 {
		t.Fatalf("после отказа: платёж %s, баланс %d", got.Status, e.balance(t))
	}
	ev.ExtPaidAt = t0.Add(-4 * time.Minute)
	if err := e.c.Credit(ctx, "fake", ev); err != nil || e.balance(t) != 30000 {
		t.Fatalf("оплата за 4 минуты до платежа: %v, баланс %d", err, e.balance(t))
	}
}
