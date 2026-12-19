package platega

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/pay"
	"github.com/32-Enterprise/worker/pay/gatewaytest"
)

type cfg map[string]string

func (c cfg) String(k string) string { return c[k] }
func (c cfg) Bool(k string) bool     { return c[k] == "true" }
func (c cfg) Secret(k string) string { return c[k] }
func (c cfg) Int(k string) int64 {
	var n int64
	for _, r := range c[k] {
		n = n*10 + int64(r-'0')
	}
	return n
}

// fakeAPI изображает API Platega: помнит созданные транзакции и тела запросов, проверяет заголовки.
type fakeAPI struct {
	mu     sync.Mutex
	txs    map[string]map[string]any
	subs   map[string]map[string]any // подписки: ответ GET /subscription/{id}
	bodies [][]byte                  // тела запросов POST по порядку
	// created это ответ на создание платежа вместо собранного фейком: пример из документации.
	created []byte
	// cancelled это номера подписок, отмену которых получил API. cancelCode и cancelBody: ответ на отмену вместо
	// настоящего (пустое тело: эхо номера подписки).
	cancelled  []string
	cancelCode int
	cancelBody string
	url        string // адрес фейкового API: ещё одна касса с другими настройками ходит туда же
}

// posts отдаёт, сколько запросов POST получил API.
func (f *fakeAPI) posts() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.bodies)
}

// confirm кладёт в API оплаченную транзакцию id на amount копеек: так API подтверждает списание из уведомления.
func (f *fakeAPI) confirm(id string, amount int64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.txs[id] = map[string]any{"id": id, "status": "CONFIRMED",
		"paymentDetails": map[string]any{"amount": json.Number(pay.Rubles(amount)), "currency": "RUB"}}
}

// cancels отдаёт номера подписок, отмену которых получил API.
func (f *fakeAPI) cancels() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.cancelled...)
}

// lastBody отдаёт тело последнего запроса POST.
func (f *fakeAPI) lastBody() []byte {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.bodies) == 0 {
		return nil
	}
	return f.bodies[len(f.bodies)-1]
}

func (f *fakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("X-MerchantId") != "shop" || r.Header.Get("X-Secret") != "s3cret" {
		http.Error(w, "no", http.StatusUnauthorized)
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	var body []byte
	if r.Method == http.MethodPost {
		body, _ = io.ReadAll(r.Body)
		f.bodies = append(f.bodies, body)
	}
	if f.subs == nil {
		f.subs = map[string]map[string]any{}
	}
	var in struct {
		PaymentMethod  int `json:"paymentMethod"`
		PaymentDetails struct {
			Amount json.Number `json:"amount"`
		} `json:"paymentDetails"`
	}
	_ = json.Unmarshal(body, &in)
	sub, cancel := strings.CutSuffix(strings.TrimPrefix(r.URL.Path, "/subscription/"), "/cancel")
	switch {
	case r.Method == http.MethodPost && r.URL.Path == "/transaction/process" && f.created != nil:
		_, _ = w.Write(f.created)
	case r.Method == http.MethodPost && r.URL.Path == "/transaction/process" && in.PaymentMethod == methodSubscription:
		id := "sub-" + string(rune('a'+len(f.subs)))
		f.subs[id] = map[string]any{"id": id, "status": "Pending", "amount": in.PaymentDetails.Amount, "currencyCode": "RUB",
			"customerEmail": "payer@example.com", "chargeMetrics": map[string]any{"chargesTotal": 0, "chargesSuccess": 0, "chargesFailed": 0}}
		_ = json.NewEncoder(w).Encode(map[string]any{"paymentMethod": "Subscription", "transactionId": id,
			"redirect": "https://pay.test/subscription/" + id, "status": "PENDING", "merchantId": "shop"})
	case r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/subscription/") && cancel:
		if f.cancelCode != 0 {
			body := f.cancelBody
			if body == "" {
				body = "subscription " + sub
			}
			w.WriteHeader(f.cancelCode)
			_, _ = io.WriteString(w, body)
			return
		}
		s, ok := f.subs[sub]
		if !ok {
			http.NotFound(w, r)
			return
		}
		f.cancelled = append(f.cancelled, sub)
		s["status"] = "Cancelled"
		_ = json.NewEncoder(w).Encode(map[string]any{"subscriptionId": sub, "status": "cancelled"})
	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/subscription/"):
		s, ok := f.subs[sub]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(s)
	case r.Method == http.MethodPost && r.URL.Path == "/transaction/process":
		id := "tx-" + string(rune('a'+len(f.txs)))
		f.txs[id] = map[string]any{"id": id, "status": "CONFIRMED", "paymentDetails": map[string]any{"amount": in.PaymentDetails.Amount, "currency": "RUB"}}
		_ = json.NewEncoder(w).Encode(map[string]any{"transactionId": id, "status": "PENDING", "redirect": "https://pay.test/" + id})
	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/transaction/"):
		tx, ok := f.txs[strings.TrimPrefix(r.URL.Path, "/transaction/")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(tx)
	default:
		http.NotFound(w, r)
	}
}

func hook(p core.Payment, amount int64, secret string) *http.Request {
	body, _ := json.Marshal(map[string]any{"id": p.ExternalID, "amount": json.Number(pay.Rubles(amount)),
		"currency": "RUB", "status": "CONFIRMED", "payload": "worker:" + string(rune('0'+p.ID))})
	r := httptest.NewRequest(http.MethodPost, "/pay/platega", strings.NewReader(string(body)))
	r.Header.Set("X-MerchantId", "shop")
	r.Header.Set("X-Secret", secret)
	return r
}

func TestGateway(t *testing.T) {
	api := &fakeAPI{txs: map[string]map[string]any{}}
	srv := httptest.NewServer(api)
	defer srv.Close()
	full := cfg{"platega.merchant_id": "shop", "platega.secret": "s3cret", "platega.method": "2"}
	g := New(full, srv.URL, srv.Client())
	gatewaytest.Run(t, gatewaytest.Case{
		Gateway:      g,
		Unconfigured: New(cfg{}, srv.URL, srv.Client()),
		Paid:         func(p core.Payment, a int64) *http.Request { return hook(p, a, "s3cret") },
		Forged:       func(p core.Payment, a int64) *http.Request { return hook(p, a, "чужой") },
		Amount:       30000,
	})
}

func TestStatus(t *testing.T) {
	api := &fakeAPI{txs: map[string]map[string]any{"x": {"id": "x", "status": "CANCELED"}, "y": {"id": "y", "status": "CONFIRMED", "paymentDetails": map[string]any{"amount": 150.5}}}}
	srv := httptest.NewServer(api)
	defer srv.Close()
	g := New(cfg{"platega.merchant_id": "shop", "platega.secret": "s3cret"}, srv.URL, srv.Client())
	ev, err := g.Status(t.Context(), core.Payment{ExternalID: "x", ExtAmount: 100})
	if err != nil || ev.Status != core.PayFailed {
		t.Fatalf("отмена: %+v %v", ev, err)
	}
	ev, err = g.Status(t.Context(), core.Payment{ExternalID: "y"})
	if err != nil || ev.Status != core.PayPaid || ev.ExtAmount != 15050 {
		t.Fatalf("оплата: %+v %v", ev, err)
	}
}

func TestSecretNotInError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { http.Error(w, "s3cret", 500) }))
	defer srv.Close()
	g := New(cfg{"platega.merchant_id": "shop", "platega.secret": "s3cret"}, srv.URL, srv.Client())
	_, err := g.Status(t.Context(), core.Payment{ExternalID: "x"})
	if err == nil || strings.Contains(err.Error(), "s3cret") {
		t.Fatalf("ошибка: %v", err)
	}
}

func TestKopecks(t *testing.T) {
	for in, want := range map[string]int64{"300": 30000, "300.5": 30050, "300.50": 30050, "0.01": 1, "12.3400": 1234} {
		if got, err := pay.Kopecks(in); err != nil || got != want {
			t.Errorf("%s: %d %v", in, got, err)
		}
	}
	if _, err := pay.Kopecks("1.005"); err == nil {
		t.Error("доли копейки приняты")
	}
	if pay.Rubles(12305) != "123.05" {
		t.Error("rubles")
	}
}

func TestChargebackAndCurrency(t *testing.T) {
	api := &fakeAPI{txs: map[string]map[string]any{
		"cb":  {"id": "cb", "status": "CHARGEBACKED"},
		"usd": {"id": "usd", "status": "CONFIRMED", "paymentDetails": map[string]any{"amount": 300, "currency": "USD"}},
		"nil": {"id": "nil", "status": "CONFIRMED"},
	}}
	srv := httptest.NewServer(api)
	defer srv.Close()
	g := New(cfg{"platega.merchant_id": "shop", "platega.secret": "s3cret"}, srv.URL, srv.Client())
	body, _ := json.Marshal(map[string]any{"id": "cb", "status": "CHARGEBACKED"})
	r := httptest.NewRequest(http.MethodPost, "/pay/platega", strings.NewReader(string(body)))
	r.Header.Set("X-MerchantId", "shop")
	r.Header.Set("X-Secret", "s3cret")
	if ev, err := g.Verify(r); err != nil || ev.Status != core.PayRefunded {
		t.Fatalf("оспаривание должно стать возвратом: %+v %v", ev, err)
	}
	if _, err := g.Status(t.Context(), core.Payment{ExternalID: "usd", ExtAmount: 30000}); err == nil {
		t.Fatal("оплата в долларах принята как рубли")
	}
	if _, err := g.Status(t.Context(), core.Payment{ExternalID: "nil", ExtAmount: 30000}); err == nil {
		t.Fatal("оплата без суммы принята с нашей суммой")
	}
}

func FuzzVerify(f *testing.F) {
	gatewaytest.FuzzVerify(f, func(t *testing.T) gatewaytest.Verifier {
		api := &fakeAPI{txs: map[string]map[string]any{}}
		srv := httptest.NewServer(api)
		t.Cleanup(srv.Close)
		full := cfg{"platega.merchant_id": "shop", "platega.secret": "s3cret", "platega.method": "2"}
		g := New(full, srv.URL, srv.Client())
		return g
	})
}

// newAPI собирает фейковый API Platega и кассу с ключами, которая в него ходит.
func newAPI(t *testing.T) (*fakeAPI, *Gateway) {
	t.Helper()
	api := &fakeAPI{txs: map[string]map[string]any{}, subs: map[string]map[string]any{}}
	srv := httptest.NewServer(api)
	t.Cleanup(srv.Close)
	api.url = srv.URL
	c := cfg{"platega.merchant_id": "shop", "platega.secret": "s3cret", "platega.method": "2",
		"platega.return_url": "https://t.me/bot?start=paid_{payment}", "platega.subscriptions": "true"}
	return api, New(c, srv.URL, srv.Client())
}

// Покупатель уходит в metadata каждого счёта: адрес и номер абонента у нас. Пустой адрес не передаётся, форма
// спросит почту сама. Эталоны запросов: go test ./pay/platega -update, потом дифф глазами.
func TestCreateMetadata(t *testing.T) {
	cases := []struct {
		name  string
		buyer core.PayBuyer
		email bool
	}{
		{"create_telegram", core.PayBuyer{Email: "5512345678@telegram.org", UserRef: "42"}, true},
		{"create_email", core.PayBuyer{Email: "ivan@example.com", UserRef: "43"}, true},
		{"create_no_email", core.PayBuyer{UserRef: "44"}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			api, g := newAPI(t)
			if _, err := g.Create(t.Context(), core.Payment{ID: 7, Amount: 29900, Buyer: tc.buyer}); err != nil {
				t.Fatal(err)
			}
			body := api.lastBody()
			golden(t, tc.name, body)
			var sent struct {
				Metadata map[string]string `json:"metadata"`
			}
			if err := json.Unmarshal(body, &sent); err != nil {
				t.Fatal(err)
			}
			email, has := sent.Metadata["user_email"]
			if has != tc.email || email != tc.buyer.Email || sent.Metadata["userId"] != tc.buyer.UserRef {
				t.Fatalf("metadata не та: адрес передан %v, совпал %v, номер совпал %v", has, email == tc.buyer.Email,
					sent.Metadata["userId"] == tc.buyer.UserRef)
			}
		})
	}
}

// Ответ на создание платежа из документации: paymentDetails в нём строка «100 RUB», а не объект.
func TestCreateDocResponse(t *testing.T) {
	api, g := newAPI(t)
	api.created = fixture(t, "create_response.json")
	inv, err := g.Create(t.Context(), core.Payment{ID: 7, Amount: 10000, Buyer: core.PayBuyer{UserRef: "42"}})
	if err != nil {
		t.Fatal(err)
	}
	if inv.ExternalID != "3fa85f64-5717-4562-b3fc-2c463f66afa6" || inv.URL != "https://pay.example/form?qrsbp" {
		t.Fatalf("счёт: %+v", inv)
	}
}

// Адрес покупателя не попадает в текст ошибки: касса отказала, а в ответе эхо запроса.
func TestBuyerNotInError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		http.Error(w, string(b), http.StatusBadRequest)
	}))
	defer srv.Close()
	g := New(cfg{"platega.merchant_id": "shop", "platega.secret": "s3cret"}, srv.URL, srv.Client())
	_, err := g.Create(t.Context(), core.Payment{ID: 7, Amount: 10000, Buyer: core.PayBuyer{Email: "5512345678@telegram.org", UserRef: "42"}})
	if err == nil {
		t.Fatal("отказ кассы не дошёл")
	}
	if strings.Contains(err.Error(), "5512345678") || strings.Contains(err.Error(), "telegram.org") {
		t.Fatal("адрес покупателя в тексте ошибки")
	}
}
