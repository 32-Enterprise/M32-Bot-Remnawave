package yookassa

import (
	"net/http"
	"strconv"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/pay/gatewaytest"
)

// Частичный возврат в ЮKassa: refunded_amount платежа меньше суммы. Зачисление остаётся, админы получают одну
// тревогу admin.partial_refund, повтор уведомления её не повторяет. Возврат всей суммы отменяет зачисление, как раньше.
func TestPartialRefundKeepsCredit(t *testing.T) {
	f := newFakeAPI(t)
	e := gatewaytest.NewEnv(t, newGateway(f))
	p, _, err := e.Core.CreatePayment(t.Context(), e.User.ID, "yookassa", 30000)
	if err != nil {
		t.Fatal(err)
	}
	paid := remote{status: "succeeded", value: "300.00", meta: strconv.FormatInt(p.ID, 10)}
	f.set(p.ExternalID, paid)
	if w := e.Post(hook("payment.succeeded", p.ExternalID)); w.Code != http.StatusOK || e.Balance(t) != 30000 {
		t.Fatalf("оплата: код %d, баланс %d", w.Code, e.Balance(t))
	}
	paid.refunded = "100.00"
	f.set(p.ExternalID, paid)
	for range 2 {
		if w := e.Post(refundHook(p.ExternalID)); w.Code != http.StatusOK {
			t.Fatalf("частичный возврат: код %d", w.Code)
		}
	}
	if b, st := e.Balance(t), e.Store.Payment(p.ID).Status; b != 30000 || st != core.PayPaid {
		t.Fatalf("возврат 100 из 300: баланс %d, платёж %s, ждали 30000 и paid", b, st)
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
	paid.refunded = "300.00"
	f.set(p.ExternalID, paid)
	if w := e.Post(refundHook(p.ExternalID)); w.Code != http.StatusOK {
		t.Fatalf("полный возврат: код %d", w.Code)
	}
	if b, st := e.Balance(t), e.Store.Payment(p.ID).Status; b != 0 || st != core.PayRefunded {
		t.Fatalf("полный возврат: баланс %d, платёж %s", b, st)
	}
}
