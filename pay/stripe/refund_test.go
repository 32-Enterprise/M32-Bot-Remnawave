package stripe

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/pay/gatewaytest"
)

// Частичный возврат в Stripe: charge.refunded с refunded=false и amount_refunded меньше суммы. Зачисление остаётся,
// админы получают одну тревогу admin.partial_refund, повтор события её не повторяет. Возврат всей суммы отменяет
// зачисление остатка: 100 центов из 316 это 94,93 ₽ из 300 ₽, снимаются остальные 205,07 ₽.
func TestPartialRefundKeepsCredit(t *testing.T) {
	srv := fakeAPI(t)
	e := gatewaytest.NewEnv(t, newGateway(good(), srv.URL))
	p, _, err := e.Core.CreatePayment(t.Context(), e.User.ID, "stripe", 30000)
	if err != nil {
		t.Fatal(err)
	}
	if w := e.Post(paidHook(t, testHook)(p, 316)); w.Code != http.StatusOK || e.Balance(t) != 30000 {
		t.Fatalf("оплата: код %d, баланс %d", w.Code, e.Balance(t))
	}
	refund := func(refunded, full string) *httptest.ResponseRecorder {
		return e.Post(hook(t, "event_refund.tmpl", p, 0, testHook, "{{REFUNDED}}", refunded, "{{FULL}}", full))
	}
	for range 2 {
		if w := refund("100", "false"); w.Code != http.StatusOK {
			t.Fatalf("частичный возврат: код %d", w.Code)
		}
	}
	if b, st := e.Balance(t), e.Store.Payment(p.ID).Status; b != 30000 || st != core.PayPaid {
		t.Fatalf("возврат 100 из 316 центов: баланс %d, платёж %s, ждали 30000 и paid", b, st)
	}
	alerts := 0
	for _, k := range e.AdminKeys(t) {
		if k == "admin.partial_refund" {
			alerts++
		}
	}
	if alerts != 1 {
		t.Fatalf("тревог о частичном возврате %d, ждали 1: %v", alerts, e.AdminKeys(t))
	}
	if w := refund("316", "true"); w.Code != http.StatusOK {
		t.Fatalf("полный возврат: код %d", w.Code)
	}
	if b, st := e.Balance(t), e.Store.Payment(p.ID).Status; b != 9493 || st != core.PayRefunded {
		t.Fatalf("полный возврат: баланс %d, платёж %s, ждали 9493 и refunded", b, st)
	}
}
