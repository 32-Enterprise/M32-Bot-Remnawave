package yoomoney

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/pay"
	"github.com/32-Enterprise/worker/pay/gatewaytest"
)

// op это входящая операция в записанном ответе operation-history: номер платежа в label, время и сумма на кошельке.
type op struct {
	id         int64
	at, amount string
}

// historyAPI изображает operation-history: отдаёт записанный ответ (testdata/history.json) с операциями из set.
func historyAPI(t *testing.T) (*httptest.Server, func(ops ...op)) {
	t.Helper()
	raw, err := os.ReadFile("testdata/history.json")
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var all []json.RawMessage
	set := func(ops ...op) {
		var list []json.RawMessage
		for _, o := range ops {
			body := strings.NewReplacer("{{ID}}", strconv.FormatInt(o.id, 10), "{{DATETIME}}", o.at,
				"{{AMOUNT}}", o.amount).Replace(string(raw))
			var one struct {
				Operations []json.RawMessage `json:"operations"`
			}
			if err := json.Unmarshal([]byte(body), &one); err != nil {
				t.Fatal(err)
			}
			list = append(list, one.Operations...)
		}
		mu.Lock()
		all = list
		mu.Unlock()
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/operation-history" || r.Header.Get("Authorization") != "Bearer tok-api" {
			http.Error(w, "no", http.StatusUnauthorized)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		_ = json.NewEncoder(w).Encode(map[string]any{"operations": all})
	}))
	t.Cleanup(srv.Close)
	return srv, set
}

// label это наш номер платежа, поэтому в истории под ним бывает и операция другого счёта с тем же номером.
// Операция до создания платежа к нему не относится: сверка её не засчитывает.
func TestStatusOldOperation(t *testing.T) {
	created := time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)
	p := core.Payment{ID: 5, ExternalID: "worker-5", ExtAmount: 30000, CreatedAt: created}
	old := op{5, "2026-11-19T11:02:30.000+03:00", "300.00"}
	fresh := op{5, "2026-11-20T13:01:00.000+03:00", "300.00"}
	for _, tc := range []struct {
		name string
		ops  []op
		paid bool
	}{
		{"только операция до платежа", []op{old}, false},
		{"операция после платежа", []op{fresh}, true},
		{"обе операции", []op{old, fresh}, true},
		{"часы кассы отстают на минуту", []op{{5, "2026-11-20T12:59:00.000+03:00", "300.00"}}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv, set := historyAPI(t)
			set(tc.ops...)
			ev, err := New(full, srv.URL, srv.Client()).Status(t.Context(), p)
			if paid := ev.Status == core.PayPaid; paid != tc.paid || !tc.paid && !errors.Is(err, pay.ErrOtherInvoice) {
				t.Fatalf("оплачен %v, ждали %v: %+v %v", paid, tc.paid, ev, err)
			}
		})
	}
}

// Ядро со сверкой: операция другого счёта с тем же label не пополняет баланс, платёж ждёт и в срок истекает.
func TestCoreOldOperation(t *testing.T) {
	ctx := t.Context()
	srv, set := historyAPI(t)
	e := gatewaytest.NewEnv(t, New(full, srv.URL, srv.Client()))
	p, _, err := e.Core.CreatePayment(ctx, e.User.ID, "yoomoney", 30000)
	if err != nil {
		t.Fatal(err)
	}
	set(op{p.ID, "2026-11-19T11:02:30.000+03:00", "300.00"})
	if _, err := e.Core.MyPayment(ctx, e.User.ID, p.ID); err != nil {
		t.Fatal(err)
	}
	e.Clock.Add(2 * time.Minute)
	if _, err := e.Core.ReconcilePayments(ctx); err != nil {
		t.Fatal(err)
	}
	if b, st := e.Balance(t), e.Store.Payment(p.ID).Status; b != 0 || st != core.PayPending {
		t.Fatalf("операция другого счёта: баланс %d, платёж %s", b, st)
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
