package stripe

import (
	"net/http"
	"slices"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/pay/gatewaytest"
)

// Счёт выставлен в валюте, которая стояла в stripe.currency при его создании, и она сохранена у платежа.
// Оплата сверяется с ней, поэтому сессия в этой валюте зачисляется и после смены настройки: вебхуком и сверкой.
func TestOldCurrencySessionCredited(t *testing.T) {
	for _, via := range []string{"вебхук", "сверка"} {
		t.Run(via, func(t *testing.T) {
			srv := fakeAPI(t)
			c := good()
			e := gatewaytest.NewEnv(t, newGateway(c, srv.URL))
			p, _, err := e.Core.CreatePayment(t.Context(), e.User.ID, "stripe", 30000)
			if err != nil || p.ExtCurrency != "USD" || p.ExtAmount != 316 {
				t.Fatalf("счёт: %+v %v", p, err)
			}
			c[keyCurrency] = "eur"
			if via == "вебхук" {
				if w := e.Post(paidHook(t, testHook)(p, 316)); w.Code != http.StatusOK {
					t.Fatalf("вебхук: код %d", w.Code)
				}
			} else if _, err := e.Core.MyPayment(t.Context(), e.User.ID, p.ID); err != nil {
				t.Fatal(err)
			}
			if b, st := e.Balance(t), e.Store.Payment(p.ID).Status; b != 30000 || st != core.PayPaid {
				t.Fatalf("оплата в валюте счёта: баланс %d, платёж %s", b, st)
			}
		})
	}
}

// Сессия в другой валюте, чем выставлен счёт, не зачисляется: суммы в разных валютах не сравнить.
// Админы получают тревогу о сумме.
func TestOtherCurrencySessionRejected(t *testing.T) {
	srv := fakeAPI(t)
	e := gatewaytest.NewEnv(t, newGateway(good(), srv.URL))
	p, _, err := e.Core.CreatePayment(t.Context(), e.User.ID, "stripe", 30000)
	if err != nil {
		t.Fatal(err)
	}
	r := hook(t, "event_session.tmpl", p, 316, testHook, "{{TYPE}}", "checkout.session.completed", "{{STATUS}}", "paid",
		`"currency":"usd"`, `"currency":"eur"`)
	if w := e.Post(r); w.Code != http.StatusBadRequest || e.Balance(t) != 0 {
		t.Fatalf("оплата в другой валюте: код %d, баланс %d", w.Code, e.Balance(t))
	}
	if keys := e.AdminKeys(t); !slices.Contains(keys, "admin.amount_mismatch") {
		t.Fatalf("админам не ушла тревога о сумме: %v", keys)
	}
}

// Оплаченная сессия без валюты не зачисляется: сравнить её сумму с суммой счёта нельзя.
func TestPaidSessionWithoutCurrency(t *testing.T) {
	r := hook(t, "event_session.tmpl", core.Payment{ID: 7, ExternalID: testSession}, 316, testHook,
		"{{TYPE}}", "checkout.session.completed", "{{STATUS}}", "paid", `"currency":"usd",`, "")
	if ev, err := newGateway(good(), "").Verify(r); err == nil {
		t.Fatalf("оплата без валюты принята: %+v", ev)
	}
}
