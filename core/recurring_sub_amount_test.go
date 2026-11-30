package core_test

import (
	"context"
	"errors"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Подписка кассы получает цену продления, а не сумму пополнения, которую ввёл абонент: касса спишет её
// и за первый период, и за каждый следующий, а согласие ждёт ровно её.
func TestSubscriptionGetsRenewPrice(t *testing.T) {
	e := newSubEnv(t)
	ctx := context.Background()
	p, _, err := e.c.CreateSavingPayment(ctx, e.user.ID, "fake", price-15000, "", e.req(true))
	if err != nil {
		t.Fatal(err)
	}
	if p.Amount != price || e.st.Payment(p.ID).Amount != price {
		t.Fatalf("сумма подписки %d, цена продления %d", p.Amount, price)
	}
	saved := e.st.Payment(p.ID)
	if err := e.c.Credit(ctx, "fake", core.GatewayEvent{PaymentID: p.ID, ExternalID: saved.ExternalID, ExtAmount: price,
		Status: core.PayPaid, Method: subRef, Subscription: subRef}); err != nil {
		t.Fatal(err)
	}
	if cs := e.consent(t); cs.Amount != price || cs.Status != core.ConsentActive {
		t.Fatalf("согласие: %+v", cs)
	}
}

// Платный пробный стоит меньше продления, а подписка кассы списывает одну сумму за каждый период:
// через такую кассу его не оформить, деньги не уходят.
func TestSubscriptionRefusesPaidTrial(t *testing.T) {
	e := newSubEnv(t)
	req := e.req(true)
	req.Trial = true
	if _, _, err := e.c.CreateSavingPayment(context.Background(), e.user.ID, "fake", 1000, "", req); !errors.Is(err, core.ErrNotRecurring) {
		t.Fatalf("платный пробный через подписку кассы: %v", err)
	}
}
