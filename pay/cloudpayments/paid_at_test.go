package cloudpayments

import (
	"net/http"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/pay/gatewaytest"
)

// Уведомление Pay об оплате, проведённой больше чем за 5 минут до создания платежа, не зачисляется: это оплата другого
// счёта с тем же InvoiceId. Платёж ждёт. Оплата в пределах 5 минут (часы кассы спешат) зачисляется.
func TestHookPaidBeforePayment(t *testing.T) {
	srv := fakeAPI(t, nil)
	e := gatewaytest.NewEnv(t, New(good(), srv.URL, srv.Client()))
	p, _, err := e.Core.CreatePayment(t.Context(), e.User.ID, "cloudpayments", 30000)
	if err != nil {
		t.Fatal(err)
	}
	at := func(d time.Duration) *http.Request {
		return signed(sampleAt(t, "notify_pay.form", p.ID, 30000, e.Store.Payment(p.ID).CreatedAt.Add(d)), testSecret)
	}
	if w := e.Post(at(-time.Hour)); w.Code == http.StatusOK || e.Balance(t) != 0 {
		t.Fatalf("оплата за час до платежа: код %d, баланс %d", w.Code, e.Balance(t))
	}
	if st := e.Store.Payment(p.ID).Status; st != core.PayPending {
		t.Fatalf("платёж %s, ждали pending", st)
	}
	if w := e.Post(at(-4 * time.Minute)); w.Code != http.StatusOK || e.Balance(t) != 30000 {
		t.Fatalf("оплата за 4 минуты до платежа: код %d, баланс %d", w.Code, e.Balance(t))
	}
}
