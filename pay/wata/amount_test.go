package wata

import (
	"testing"

	"github.com/32-Enterprise/worker/pay/gatewaytest"
)

// Вебхук называет сумму счёта, а API кассы меньшую: ядру уходит сумма -1, и оплата не зачисляется.
func TestHookAmountMismatchNotCredited(t *testing.T) {
	api, g := newLinkAPI(t)
	body := sample(t, "webhook_paid.json", 7, 30000)
	api.paid.Store(7)
	api.amount.Store(10000)
	if ev, err := g.Verify(hookReq(body, sign(t, api.key.Load(), body))); err != nil || ev.ExtAmount != -1 {
		t.Errorf("вебхук на 300 ₽, в API 100 ₽: %+v (%v)", ev, err)
	}
	e := gatewaytest.NewEnv(t, g)
	p, _, err := e.Core.CreatePayment(t.Context(), e.User.ID, "wata", 30000)
	if err != nil {
		t.Fatal(err)
	}
	api.paid.Store(p.ID)
	api.amount.Store(10000)
	body = sample(t, "webhook_paid.json", p.ID, 30000)
	e.Post(hookReq(body, sign(t, api.key.Load(), body)))
	if b := e.Balance(t); b != 0 {
		t.Fatalf("зачислено %d по сумме вебхука", b)
	}
}
