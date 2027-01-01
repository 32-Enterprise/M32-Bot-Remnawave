package yookassa

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/pay"
	"github.com/32-Enterprise/worker/pay/gatewaytest"
)

type cfg map[string]string

func (c cfg) String(k string) string { return c[k] }
func (c cfg) Secret(k string) string { return c[k] }

type remote struct {
	status   string
	value    string
	meta     string
	refunded string
	method   string // сохранённый способ оплаты
	charge   bool   // автоплатёж: ссылки на оплату у него нет
}

// fakeAPI это поддельный API ЮKassa.
type fakeAPI struct {
	mu      sync.Mutex
	pays    map[string]remote
	created []map[string]any
	idem    []string
	authOK  bool
	nextID  int
	srv     *httptest.Server
}

func newFakeAPI(t *testing.T) *fakeAPI {
	f := &fakeAPI{pays: map[string]remote{}, authOK: true}
	f.srv = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeAPI) serve(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if u, p, ok := r.BasicAuth(); !ok || u != "shop1" || p != "sekret" {
		f.authOK = false
		http.Error(w, "{}", http.StatusUnauthorized)
		return
	}
	switch {
	case r.Method == http.MethodPost && r.URL.Path == "/payments":
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		f.created = append(f.created, body)
		f.idem = append(f.idem, r.Header.Get("Idempotence-Key"))
		amount := body["amount"].(map[string]any)["value"].(string)
		meta := body["metadata"].(map[string]any)["payment_id"].(string)
		if method, ok := body["payment_method_id"].(string); ok {
			// Автоплатёж: тот же ключ даёт тот же платёж, способ declined-pm отклоняется.
			id := "yk-ch-" + r.Header.Get("Idempotence-Key")
			if _, seen := f.pays[id]; !seen {
				status := "succeeded"
				if method == "declined-pm" {
					status = "canceled"
				}
				f.pays[id] = remote{status: status, value: amount, meta: meta, method: method, charge: true}
			}
			writePay(w, id, f.pays[id])
			return
		}
		f.nextID++
		id := fmt.Sprintf("yk-%d", f.nextID)
		f.pays[id] = remote{status: "pending", value: amount, meta: meta}
		writePay(w, id, f.pays[id])
	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/payments/"):
		id := strings.TrimPrefix(r.URL.Path, "/payments/")
		p, ok := f.pays[id]
		if !ok {
			http.Error(w, "{}", http.StatusNotFound)
			return
		}
		writePay(w, id, p)
	default:
		http.NotFound(w, r)
	}
}

func writePay(w http.ResponseWriter, id string, p remote) {
	out := map[string]any{
		"id": id, "status": p.status,
		"amount":          map[string]string{"value": p.value, "currency": "RUB"},
		"metadata":        map[string]string{"payment_id": p.meta},
		"refunded_amount": map[string]string{"value": p.refunded, "currency": "RUB"},
	}
	if !p.charge {
		out["confirmation"] = map[string]string{"type": "redirect", "confirmation_url": "https://pay.test/" + id}
	}
	if p.method != "" {
		out["payment_method"] = map[string]any{"type": "bank_card", "id": p.method, "saved": true}
	}
	if p.status == "canceled" {
		out["cancellation_details"] = map[string]string{"party": "payment_network", "reason": "insufficient_funds"}
	}
	_ = json.NewEncoder(w).Encode(out)
}

func (f *fakeAPI) set(id string, p remote) {
	f.mu.Lock()
	f.pays[id] = p
	f.mu.Unlock()
}

func hook(event, id string) *http.Request {
	body := fmt.Sprintf(`{"type":"notification","event":%q,"object":{"id":%q}}`, event, id)
	return httptest.NewRequest(http.MethodPost, "/pay/yookassa", strings.NewReader(body))
}

func newGateway(f *fakeAPI) *Gateway {
	return New(cfg{"yookassa.shop_id": "shop1", "yookassa.secret_key": "sekret", "yookassa.return_url": "https://t.me/bot"}, f.srv.URL, nil)
}

func TestSuite(t *testing.T) {
	f := newFakeAPI(t)
	g := newGateway(f)
	gatewaytest.Run(t, gatewaytest.Case{
		Gateway:      g,
		Unconfigured: New(cfg{}, f.srv.URL, nil),
		Amount:       30000,
		Paid: func(p core.Payment, ext int64) *http.Request {
			f.set(p.ExternalID, remote{status: "succeeded", value: formatMoney(ext), meta: strconv.FormatInt(p.ID, 10)})
			return hook("payment.succeeded", p.ExternalID)
		},
		Forged: func(core.Payment, int64) *http.Request {
			return hook("payment.succeeded", "yk-unknown")
		},
	})
}

func TestMoneyFormat(t *testing.T) {
	cases := map[int64]string{30000: "300.00", 12345: "123.45", 5: "0.05", 100: "1.00"}
	for cents, want := range cases {
		if got := formatMoney(cents); got != want {
			t.Errorf("formatMoney(%d) = %q, ждали %q", cents, got, want)
		}
		if back, err := pay.Kopecks(want); err != nil || back != cents {
			t.Errorf("pay.Kopecks(%q) = %d %v", want, back, err)
		}
	}
	if _, err := pay.Kopecks("1.234"); err == nil {
		t.Error("три знака после точки должны давать ошибку")
	}
}

func TestCreateRequest(t *testing.T) {
	f := newFakeAPI(t)
	g := newGateway(f)
	for _, amount := range []int64{30000, 12345} {
		inv, err := g.Create(t.Context(), core.Payment{ID: 7, Amount: amount})
		if err != nil {
			t.Fatal(err)
		}
		if inv.ExtAmount != amount || inv.ExtCurrency != "RUB" || inv.URL == "" || inv.ExternalID == "" {
			t.Fatalf("счёт не тот: %+v", inv)
		}
	}
	want := []string{"300.00", "123.45"}
	for i, body := range f.created {
		if got := body["amount"].(map[string]any)["value"]; got != want[i] {
			t.Errorf("в API ушло %v, ждали %s", got, want[i])
		}
		if body["capture"] != true || body["confirmation"].(map[string]any)["return_url"] != "https://t.me/bot" {
			t.Errorf("тело запроса не то: %v", body)
		}
	}
	if f.idem[0] != "worker-7" {
		t.Errorf("Idempotence-Key = %q", f.idem[0])
	}
}

func TestStatus(t *testing.T) {
	f := newFakeAPI(t)
	g := newGateway(f)
	f.set("a", remote{status: "pending", value: "1.00", meta: "1"})
	f.set("b", remote{status: "succeeded", value: "1.00", meta: "1"})
	f.set("c", remote{status: "canceled", value: "1.00", meta: "1"})
	want := map[string]core.PayStatus{"a": core.PayPending, "b": core.PayPaid, "c": core.PayFailed}
	for id, st := range want {
		ev, err := g.Status(t.Context(), core.Payment{ExternalID: id})
		if err != nil || ev.Status != st || ev.ExtAmount != 100 {
			t.Errorf("%s: %+v %v", id, ev, err)
		}
	}
}

func TestVerifyTrustsOnlyAPI(t *testing.T) {
	f := newFakeAPI(t)
	g := newGateway(f)
	f.set("wait", remote{status: "pending", value: "1.00", meta: "1"})
	f.set("paid", remote{status: "succeeded", value: "5.00", meta: "9"})
	if _, err := g.Verify(hook("payment.succeeded", "wait")); err != pay.ErrBadSignature {
		t.Errorf("неоплаченный платёж: %v", err)
	}
	if _, err := g.Verify(hook("payment.succeeded", "nope")); err != pay.ErrBadSignature {
		t.Errorf("неизвестный платёж: %v", err)
	}
	if _, err := g.Verify(hook("payout.succeeded", "paid")); err != pay.ErrBadSignature {
		t.Errorf("чужое событие: %v", err)
	}
	if _, err := g.Verify(httptest.NewRequest(http.MethodPost, "/", io.NopCloser(strings.NewReader("не json")))); err != pay.ErrBadSignature {
		t.Errorf("мусор в теле: %v", err)
	}
	ev, err := g.Verify(hook("payment.succeeded", "paid"))
	if err != nil || ev.Status != core.PayPaid || ev.ExtAmount != 500 || ev.PaymentID != 9 {
		t.Errorf("оплаченный платёж: %+v %v", ev, err)
	}
}

func TestIPRestriction(t *testing.T) {
	f := newFakeAPI(t)
	g := newGateway(f)
	f.set("paid", remote{status: "succeeded", value: "1.00", meta: "1"})
	g.RestrictIPs(OfficialNets())
	r := hook("payment.succeeded", "paid")
	r.RemoteAddr = "203.0.113.5:4000"
	if _, err := g.Verify(r); err != pay.ErrBadSignature {
		t.Errorf("чужой адрес прошёл: %v", err)
	}
	r = hook("payment.succeeded", "paid")
	r.RemoteAddr = net.JoinHostPort("185.71.76.10", "4000")
	if _, err := g.Verify(r); err != nil {
		t.Errorf("адрес ЮKassa не прошёл: %v", err)
	}
}

func TestSecretNotInError(t *testing.T) {
	f := newFakeAPI(t)
	g := New(cfg{"yookassa.shop_id": "shop1", "yookassa.secret_key": "wrong-secret"}, f.srv.URL, nil)
	_, err := g.Create(t.Context(), core.Payment{ID: 1, Amount: 100})
	if err == nil || strings.Contains(err.Error(), "wrong-secret") {
		t.Errorf("ошибка не та: %v", err)
	}
}

func refundHook(paymentID string) *http.Request {
	body := fmt.Sprintf(`{"type":"notification","event":"refund.succeeded","object":{"id":"rf-1","payment_id":%q}}`, paymentID)
	return httptest.NewRequest(http.MethodPost, "/pay/yookassa", strings.NewReader(body))
}

func TestRefund(t *testing.T) {
	f := newFakeAPI(t)
	g := newGateway(f)
	f.set("full", remote{status: "succeeded", value: "5.00", meta: "9", refunded: "5.00"})
	f.set("part", remote{status: "succeeded", value: "5.00", meta: "9", refunded: "1.00"})
	ev, err := g.Verify(refundHook("full"))
	if err != nil || ev.Status != core.PayRefunded || ev.ExternalID != "full" || ev.Refunded != 0 {
		t.Fatalf("полный возврат: %+v %v", ev, err)
	}
	// Частичный возврат приходит с суммой: ядро по ней не отменяет зачисление, а шлёт тревогу админам.
	ev, err = g.Verify(refundHook("part"))
	if err != nil || ev.Status != core.PayRefunded || ev.Refunded != 100 || ev.PaymentID != 9 || ev.ExternalID != "part" {
		t.Fatalf("частичный возврат: %+v %v", ev, err)
	}
	if _, err := g.Verify(refundHook("")); err != pay.ErrBadSignature {
		t.Fatalf("возврат без платежа: %v", err)
	}
}

func FuzzVerify(f *testing.F) {
	gatewaytest.FuzzVerify(f, func(t *testing.T) gatewaytest.Verifier {
		f := newFakeAPI(t)
		g := newGateway(f)
		return g
	})
}

func TestRecurringSuite(t *testing.T) {
	f := newFakeAPI(t)
	g := newGateway(f)
	gatewaytest.RunRecurring(t, gatewaytest.RecurCase{
		Gateway: g, Amount: 25000, Method: "22e18a2f-000f-5000-a000-1db6312b7767", Declined: "declined-pm",
		Saved: func(p core.Payment, ext int64, method string) *http.Request {
			f.set(p.ExternalID, remote{status: "succeeded", value: formatMoney(ext), meta: strconv.FormatInt(p.ID, 10), method: method})
			return hook("payment.succeeded", p.ExternalID)
		},
		Charged: func(p core.Payment, ext int64) *http.Request {
			// Касса подтверждает списание: сумма в ответе API та, что пришла в вебхуке.
			cur := f.get(p.ExternalID)
			cur.value = formatMoney(ext)
			f.set(p.ExternalID, cur)
			return hook("payment.succeeded", p.ExternalID)
		},
		Charges: f.charges,
	})
}

// charges считает запросы автоплатежа: создание платежа по сохранённому способу.
func (f *fakeAPI) charges() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, b := range f.created {
		if _, ok := b["payment_method_id"]; ok {
			n++
		}
	}
	return n
}

func (f *fakeAPI) get(id string) remote {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.pays[id]
}

func TestCreateSavingAsksToSave(t *testing.T) {
	f := newFakeAPI(t)
	g := newGateway(f)
	if _, err := g.CreateSaving(t.Context(), core.Payment{ID: 3, Amount: 25000}); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Create(t.Context(), core.Payment{ID: 4, Amount: 25000}); err != nil {
		t.Fatal(err)
	}
	if f.created[0]["save_payment_method"] != true {
		t.Error("счёт с автоплатежом не просит сохранить способ")
	}
	if _, ok := f.created[1]["save_payment_method"]; ok {
		t.Error("обычный счёт просит сохранить способ оплаты")
	}
}

func TestSavedMethodOnlyFromSucceeded(t *testing.T) {
	f := newFakeAPI(t)
	g := newGateway(f)
	f.set("a", remote{status: "pending", value: "1.00", meta: "1", method: "pm-a"})
	f.set("b", remote{status: "succeeded", value: "1.00", meta: "1", method: "pm-b"})
	f.set("c", remote{status: "succeeded", value: "1.00", meta: "1", method: "плохой/способ"})
	for id, want := range map[string]string{"a": "", "b": "pm-b", "c": ""} {
		ev, err := g.Status(t.Context(), core.Payment{ExternalID: id})
		if err != nil || ev.Method != want {
			t.Errorf("%s: способ %q, ждали %q (%v)", id, ev.Method, want, err)
		}
	}
}

func TestChargeRequest(t *testing.T) {
	f := newFakeAPI(t)
	g := newGateway(f)
	res, err := g.Charge(t.Context(), "pm-ok", core.Payment{ID: 9, Amount: 25050}, "recurring:1:2:1", gatewaytest.Allow)
	if err != nil || res.Declined || res.ExternalID == "" {
		t.Fatalf("списание: %+v %v", res, err)
	}
	body := f.created[0]
	if body["payment_method_id"] != "pm-ok" || body["capture"] != true || body["amount"].(map[string]any)["value"] != "250.50" {
		t.Errorf("тело списания: %v", body)
	}
	if _, ok := body["confirmation"]; ok {
		t.Error("автоплатёж просит подтверждения абонента")
	}
	if f.idem[0] != "recurring:1:2:1" {
		t.Errorf("ключ идемпотентности: %q", f.idem[0])
	}
	if res, err := g.Charge(t.Context(), "declined-pm", core.Payment{ID: 10, Amount: 100}, "k2", gatewaytest.Allow); err != nil || !res.Declined || res.Reason == "" {
		t.Errorf("отказ: %+v %v", res, err)
	}
	for _, bad := range []string{"", "a/b", "с пробелом "} {
		if _, err := g.Charge(t.Context(), bad, core.Payment{ID: 1, Amount: 100}, "k", gatewaytest.Allow); err == nil {
			t.Errorf("способ %q принят", bad)
		}
	}
	if len(f.created) != 2 {
		t.Errorf("в API ушло %d запросов, ждали 2", len(f.created))
	}
}

func TestChargeErrorHasNoMethod(t *testing.T) {
	f := newFakeAPI(t)
	g := New(cfg{"yookassa.shop_id": "shop1", "yookassa.secret_key": "wrong"}, f.srv.URL, nil)
	_, err := g.Charge(t.Context(), "pm-secret-xyz", core.Payment{ID: 1, Amount: 100}, "k", gatewaytest.Allow)
	if err == nil || strings.Contains(err.Error(), "pm-secret-xyz") || strings.Contains(err.Error(), "wrong") {
		t.Fatalf("ошибка выдаёт секрет: %v", err)
	}
}

func FuzzChargeResponse(f *testing.F) {
	for _, s := range []string{`{"id":"a","status":"succeeded"}`, `{"id":"a","status":"canceled","cancellation_details":{"reason":"x"}}`,
		`{"id":"a","confirmation":{"confirmation_url":"u"}}`, `{}`, `[`, `{"id":1}`} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		r, err := decodePayment(raw)
		if err != nil {
			return
		}
		res := chargeResult(r)
		if !res.Declined && res.ExternalID == "" {
			t.Fatalf("принято списание без номера платежа: %q", raw)
		}
		if ev := r.PaymentMethod.ID; ev != "" && validMethod(ev) && strings.ContainsAny(ev, "/ ?#") {
			t.Fatalf("способ с лишними знаками прошёл проверку: %q", ev)
		}
	})
}
