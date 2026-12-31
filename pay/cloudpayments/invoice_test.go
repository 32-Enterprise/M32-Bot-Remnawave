package cloudpayments

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/pay"
	"github.com/32-Enterprise/worker/pay/gatewaytest"
)

// findAPI отвечает на payments/find одним и тем же телом.
func findAPI(t *testing.T, body string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if u, p, ok := r.BasicAuth(); !ok || u != testID || p != testSecret || r.URL.Path != "/payments/find" {
			http.NotFound(w, r)
			return
		}
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// Номер счёта в CloudPayments это наш номер платежа, а payments/find отдаёт последнюю операцию с этим номером.
// Операция другого абонента или созданная до нашего платежа относится к другому счёту и не засчитывается.
func TestStatusOtherInvoice(t *testing.T) {
	created := time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)
	p := core.Payment{ID: 5, UserID: 1, ExternalID: "5", ExtAmount: 30000, CreatedAt: created}
	old := sample(t, "find_paid_old.json", 5, 30000)
	for _, tc := range []struct {
		name, account, at string
		paid              bool
	}{
		{"другой абонент до платежа", "99", "2026-11-19T08:02:30", false},
		{"другой абонент", "99", "2026-11-20T10:01:00", false},
		{"тот же абонент до платежа", "1", "2026-11-19T08:02:30", false},
		{"тот же абонент после платежа", "1", "2026-11-20T10:01:00", true},
		{"часы кассы отстают на минуту", "1", "2026-11-20T09:59:00", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := strings.NewReplacer(`"AccountId":"99"`, `"AccountId":"`+tc.account+`"`,
				`"CreatedDateIso":"2026-11-19T08:02:30"`, `"CreatedDateIso":"`+tc.at+`"`).Replace(old)
			srv := findAPI(t, body)
			ev, err := New(good(), srv.URL, srv.Client()).Status(t.Context(), p)
			if paid := ev.Status == core.PayPaid; paid != tc.paid {
				t.Fatalf("оплачен %v, ждали %v: %+v %v", paid, tc.paid, ev, err)
			}
			if tc.paid && (err != nil || ev.ExtAmount != 30000) || !tc.paid && !errors.Is(err, pay.ErrOtherInvoice) {
				t.Fatalf("ответ сверки: %+v %v", ev, err)
			}
		})
	}
}

// Ядро со сверкой и проверкой из кабинета: старая оплата с тем же номером счёта не пополняет баланс,
// платёж ждёт и в срок истекает.
func TestCoreOtherInvoice(t *testing.T) {
	ctx := t.Context()
	srv := fakeAPIWith(t, func(int64) (string, int64) { return "find_paid_old.json", 30000 })
	e := gatewaytest.NewEnv(t, New(good(), srv.URL, srv.Client()))
	p, _, err := e.Core.CreatePayment(ctx, e.User.ID, "cloudpayments", 30000)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Core.MyPayment(ctx, e.User.ID, p.ID); err != nil {
		t.Fatal(err)
	}
	e.Clock.Add(2 * time.Minute)
	if _, err := e.Core.ReconcilePayments(ctx); err != nil {
		t.Fatal(err)
	}
	if b, st := e.Balance(t), e.Store.Payment(p.ID).Status; b != 0 || st != core.PayPending {
		t.Fatalf("старая оплата: баланс %d, платёж %s", b, st)
	}
	if slices.Contains(e.NotifyKeys(t), "notify.topup") {
		t.Fatalf("абоненту ушло «Баланс пополнен»: %v", e.NotifyKeys(t))
	}
	e.Clock.Add(25 * time.Hour)
	if _, err := e.Core.ReconcilePayments(ctx); err != nil {
		t.Fatal(err)
	}
	if st := e.Store.Payment(p.ID).Status; st != core.PayExpired {
		t.Fatalf("неоплаченный счёт не истёк: %s", st)
	}
}
