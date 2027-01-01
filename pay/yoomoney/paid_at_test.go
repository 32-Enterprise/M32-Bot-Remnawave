package yoomoney

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/pay/gatewaytest"
)

// Уведомление о переводе, проведённом больше чем за 5 минут до создания платежа, не зачисляется: это оплата другого
// счёта с тем же label. Платёж ждёт. Перевод в пределах 5 минут (часы кассы спешат) зачисляется.
func TestHookPaidBeforePayment(t *testing.T) {
	srv := httptest.NewServer(fakeAPI(nil))
	defer srv.Close()
	e := gatewaytest.NewEnv(t, New(full, srv.URL, srv.Client()))
	p, _, err := e.Core.CreatePayment(t.Context(), e.User.ID, "yoomoney", 30000)
	if err != nil {
		t.Fatal(err)
	}
	at := func(d time.Duration) url.Values {
		return url.Values{"datetime": {e.Store.Payment(p.ID).CreatedAt.Add(d).UTC().Format(time.RFC3339)}}
	}
	if w := e.Post(hook(labelOf(p.ID), 30000, testSecret, at(-time.Hour))); w.Code == http.StatusOK || e.Balance(t) != 0 {
		t.Fatalf("перевод за час до платежа: код %d, баланс %d", w.Code, e.Balance(t))
	}
	if st := e.Store.Payment(p.ID).Status; st != core.PayPending {
		t.Fatalf("платёж %s, ждали pending", st)
	}
	if w := e.Post(hook(labelOf(p.ID), 30000, testSecret, at(-4*time.Minute))); w.Code != http.StatusOK || e.Balance(t) != 30000 {
		t.Fatalf("перевод за 4 минуты до платежа: код %d, баланс %d", w.Code, e.Balance(t))
	}
}
