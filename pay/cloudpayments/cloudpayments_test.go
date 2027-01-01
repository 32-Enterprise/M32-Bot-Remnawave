package cloudpayments

import (
	"bytes"
	"encoding/json"
	"github.com/32-Enterprise/worker/pay"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/pay/gatewaytest"
)

const (
	testID     = "pk_test_1234"
	testSecret = "api-s3cret"
)

type cfg map[string]string

func (c cfg) String(k string) string { return c[k] }
func (c cfg) Secret(k string) string { return c[k] }
func (c cfg) Int(string) int64       { return 0 }

func good() cfg { return cfg{keyPublicID: testID, keySecret: testSecret} }

// sample берёт записанный пример и подставляет номер платежа и сумму.
func sample(t *testing.T, name string, id, amount int64) string {
	t.Helper()
	return sampleAt(t, name, id, amount, time.Now())
}

// sampleAt то же, что sample, а время уведомления (DateTime в UTC) это at.
func sampleAt(t *testing.T, name string, id, amount int64, at time.Time) string {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return strings.NewReplacer("{{ID}}", strconv.FormatInt(id, 10), "{{AMOUNT}}", pay.Rubles(amount),
		"{{DATETIME}}", url.QueryEscape(at.UTC().Format(time.DateTime))).Replace(string(b))
}

// fakeAPI изображает API CloudPayments: проверяет Basic-вход и отдаёт записанные ответы.
func fakeAPI(t *testing.T, paid map[int64]int64) *httptest.Server {
	t.Helper()
	return fakeAPIWith(t, func(id int64) (string, int64) {
		if a, ok := paid[id]; ok {
			return "find_paid.json", a
		}
		return "find_notfound.json", 0
	})
}

// fakeAPIWith как fakeAPI, но ответ payments/find по счёту id выбирает find: файл образца и сумму.
func fakeAPIWith(t *testing.T, find func(id int64) (string, int64)) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if u, p, ok := r.BasicAuth(); !ok || u != testID || p != testSecret {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = io.WriteString(w, sample(t, "error_401.json", 0, 0))
			return
		}
		var req map[string]any
		_ = json.NewDecoder(r.Body).Decode(&req)
		switch r.URL.Path {
		case "/orders/create":
			if req["Currency"] != "RUB" || req["InvoiceId"] == "" || req["Amount"] == nil {
				t.Errorf("счёт создан не так: %v", req)
			}
			_, _ = io.WriteString(w, sample(t, "create_ok.json", 0, 0))
		case "/payments/find":
			id, _ := strconv.ParseInt(req["InvoiceId"].(string), 10, 64)
			name, a := find(id)
			_, _ = io.WriteString(w, sample(t, name, id, a))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func hook(t *testing.T, name, secret string, id, amount int64) *http.Request {
	t.Helper()
	return signed(sample(t, name, id, amount), secret)
}

// signed это уведомление с телом body, подписанное секретом secret.
func signed(body, secret string) *http.Request {
	r := httptest.NewRequest(http.MethodPost, "/pay/cloudpayments", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("Content-HMAC", sign([]byte(body), secret))
	return r
}

func TestSuite(t *testing.T) {
	srv := fakeAPI(t, nil)
	gatewaytest.Run(t, gatewaytest.Case{
		Gateway:      New(good(), srv.URL, srv.Client()),
		Unconfigured: New(cfg{}, srv.URL, srv.Client()),
		Paid: func(p core.Payment, a int64) *http.Request {
			return hook(t, "notify_pay.form", testSecret, p.ID, a)
		},
		Forged: func(p core.Payment, a int64) *http.Request {
			return hook(t, "notify_pay.form", "чужой", p.ID, a)
		},
		Amount: 30000,
	})
}

func TestVerifyTable(t *testing.T) {
	g := New(good(), "", nil)
	tests := []struct {
		name, file       string
		want             core.PayStatus
		amount, refunded int64
		refundID         string
	}{
		{"оплата", "notify_pay.form", core.PayPaid, 30050, 0, ""},
		{"возврат", "notify_refund.form", core.PayRefunded, 0, 30050, "1520001300"},
		{"отказ", "notify_fail.form", core.PayFailed, 0, 0, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ev, err := g.Verify(hook(t, tc.file, testSecret, 7, 30050))
			if err != nil || ev.Status != tc.want || ev.PaymentID != 7 || ev.ExternalID != "7" || ev.ExtAmount != tc.amount ||
				ev.Refunded != tc.refunded || ev.RefundID != tc.refundID {
				t.Fatalf("%+v %v", ev, err)
			}
		})
	}
	if got := g.Ack(core.GatewayEvent{}); got != `{"code":0}` {
		t.Fatalf("ответ кассе: %s", got)
	}
}

func TestVerifyRejects(t *testing.T) {
	g := New(good(), "", nil)
	noSig := hook(t, "notify_pay.form", testSecret, 7, 30000)
	noSig.Header.Del("Content-HMAC")
	// Подпись по другим байтам тела (порядок полей тот же, но лишний символ) не проходит.
	tampered := hook(t, "notify_pay.form", testSecret, 7, 30000)
	tampered.Body = io.NopCloser(strings.NewReader(sample(t, "notify_pay.form", 7, 30000) + "&"))
	for name, r := range map[string]*http.Request{"без подписи": noSig, "тело изменено": tampered} {
		if _, err := g.Verify(r); err == nil {
			t.Errorf("%s: уведомление принято", name)
		}
	}
	if _, err := New(cfg{}, "", nil).Verify(hook(t, "notify_pay.form", "", 7, 30000)); err == nil {
		t.Error("пустой секрет подписал уведомление")
	}
	usd := strings.Replace(sample(t, "notify_pay.form", 7, 30000), "Currency=RUB", "Currency=USD", 1)
	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(usd))
	r.Header.Set("Content-HMAC", sign([]byte(usd), testSecret))
	if _, err := g.Verify(r); err == nil {
		t.Error("оплата в долларах принята как рубли")
	}
}

func TestStatus(t *testing.T) {
	srv := fakeAPI(t, map[int64]int64{5: 15050})
	g := New(good(), srv.URL, srv.Client())
	ev, err := g.Status(t.Context(), core.Payment{ID: 5, ExternalID: "5"})
	if err != nil || ev.Status != core.PayPaid || ev.ExtAmount != 15050 || ev.PaymentID != 5 {
		t.Fatalf("оплата: %+v %v", ev, err)
	}
	ev, err = g.Status(t.Context(), core.Payment{ID: 6, ExternalID: "6"})
	if err != nil || ev.Status != core.PayPending {
		t.Fatalf("платежа ещё нет: %+v %v", ev, err)
	}
}

func TestSecretNotInError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, testSecret+testID, http.StatusInternalServerError)
	}))
	defer srv.Close()
	_, err := New(good(), srv.URL, srv.Client()).Status(t.Context(), core.Payment{ID: 1, ExternalID: "1"})
	if err == nil || strings.Contains(err.Error(), testSecret) || strings.Contains(err.Error(), testID) {
		t.Fatalf("ошибка: %v", err)
	}
}

func TestKopecks(t *testing.T) {
	for in, want := range map[string]int64{"300": 30000, "300.5": 30050, "300.00": 30000, "0.01": 1, "12.3400": 1234} {
		if got, err := pay.Kopecks(in); err != nil || got != want {
			t.Errorf("%s: %d %v", in, got, err)
		}
	}
	for _, bad := range []string{"", "1.005", "-1", "abc", "1e3"} {
		if _, err := pay.Kopecks(bad); err == nil {
			t.Errorf("%q принято", bad)
		}
	}
	if pay.Rubles(30000) != "300.00" || pay.Rubles(12305) != "123.05" {
		t.Error("rubles")
	}
}

// Сайт в тестовом режиме: уведомление по тестовой карте не зачисляется, пока тест не включён в настройках.
func TestTestModeNotCredited(t *testing.T) {
	body := []byte("TransactionId=1&Amount=300.00&Currency=RUB&InvoiceId=7&Status=Completed&OperationType=Payment&TestMode=1")
	req := func() *http.Request {
		r := httptest.NewRequest(http.MethodPost, "/pay/cloudpayments", bytes.NewReader(body))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Content-HMAC", sign(body, testSecret))
		return r
	}
	ev, err := New(good(), "", nil).Verify(req())
	if err != nil || ev.Status == core.PayPaid {
		t.Fatalf("тестовый платёж зачислен: %+v %v", ev, err)
	}
	test := good()
	test[keyTest] = "true"
	if ev, err = New(test, "", nil).Verify(req()); err != nil || ev.Status != core.PayPaid {
		t.Fatalf("на тестовом стенде не зачислен: %+v %v", ev, err)
	}
}

// Тестовую оплату не зачисляет и сверка: кнопка «Проверить оплату» и фоновая сверка спрашивают payments/find,
// а тот отвечает Completed и TestMode. Иначе тестовая карта пополняла бы настоящий баланс сколько угодно раз.
func TestTestModeNotCreditedByStatus(t *testing.T) {
	for _, tc := range []struct {
		name, test string
		want       int64
	}{
		{"боевая касса", "", 0},
		{"тестовый стенд", "true", 30000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			srv := fakeAPIWith(t, func(int64) (string, int64) { return "find_paid_testmode.json", 30000 })
			conf := good()
			conf[keyTest] = tc.test
			e := gatewaytest.NewEnv(t, New(conf, srv.URL, srv.Client()))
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
			if b := e.Balance(t); b != tc.want {
				t.Fatalf("баланс %d, ждали %d", b, tc.want)
			}
		})
	}
}

// refundHook это подписанное уведомление Refund о возврате amount по платежу id с номером возврата tx.
func refundHook(t *testing.T, id, amount int64, tx string) *http.Request {
	t.Helper()
	body := strings.Replace(sample(t, "notify_refund.form", id, amount), "TransactionId=1520001300", "TransactionId="+tx, 1)
	r := httptest.NewRequest(http.MethodPost, "/pay/cloudpayments", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("Content-HMAC", sign([]byte(body), testSecret))
	return r
}

// Владелец вернул из кабинета кассы часть оплаты: уведомление Refund несёт сумму и номер этого возврата. Ядро
// отменяет зачисление только целиком, поэтому частичный возврат его не трогает: сумма записывается, админы получают
// тревогу на каждый новый возврат. Повтор с тем же номером не записывается, другой возврат той же суммы
// записывается. Возврат, после которого вернули всё, снимает с абонента только последние 100 ₽: вернувшееся
// частями админ правит по тревоге.
func TestPartialRefundKeepsCredit(t *testing.T) {
	srv := fakeAPI(t, nil)
	e := gatewaytest.NewEnv(t, New(good(), srv.URL, srv.Client()))
	p, _, err := e.Core.CreatePayment(t.Context(), e.User.ID, "cloudpayments", 30000)
	if err != nil {
		t.Fatal(err)
	}
	if w := e.Post(hook(t, "notify_pay.form", testSecret, p.ID, 30000)); w.Code != http.StatusOK || e.Balance(t) != 30000 {
		t.Fatalf("оплата: код %d, баланс %d", w.Code, e.Balance(t))
	}
	alerts := func() int {
		n := 0
		for _, k := range e.AdminKeys(t) {
			if k == "admin.partial_refund" {
				n++
			}
		}
		return n
	}
	for _, tx := range []string{"1520001300", "1520001300", "1520001301"} {
		if w := e.Post(refundHook(t, p.ID, 10000, tx)); w.Code != http.StatusOK || w.Body.String() != `{"code":0}` {
			t.Fatalf("частичный возврат %s: код %d %q", tx, w.Code, w.Body.String())
		}
	}
	got := e.Store.Payment(p.ID)
	if b := e.Balance(t); b != 30000 || got.Status != core.PayPaid || got.PartRefunded != 20000 || alerts() != 2 {
		t.Fatalf("два возврата по 100 из 300: баланс %d, платёж %s, записано %d, тревог %d", b, got.Status, got.PartRefunded, alerts())
	}
	if w := e.Post(refundHook(t, p.ID, 10000, "1520001302")); w.Code != http.StatusOK {
		t.Fatalf("последний возврат: код %d", w.Code)
	}
	if b, st := e.Balance(t), e.Store.Payment(p.ID).Status; b != 20000 || st != core.PayRefunded {
		t.Fatalf("последний возврат: баланс %d, платёж %s, ждали 20000 и refunded", b, st)
	}
}

func FuzzVerify(f *testing.F) {
	gatewaytest.FuzzVerify(f, func(t *testing.T) gatewaytest.Verifier {
		srv := fakeAPI(t, nil)
		return New(good(), srv.URL, srv.Client())
	})
}

// tokenAPI это поддельный payments/tokens/charge: помнит X-Request-ID и отвечает записанными образцами.
type tokenAPI struct {
	t     *testing.T
	mu    sync.Mutex
	seen  map[string]string
	calls []map[string]any
	hdrs  []string
}

// charges отдаёт, сколько запросов списания дошло до API.
func (a *tokenAPI) charges() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.calls)
}

func (a *tokenAPI) handler(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if u, p, ok := r.BasicAuth(); !ok || u != testID || p != testSecret {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	var req map[string]any
	dec := json.NewDecoder(r.Body)
	dec.UseNumber()
	_ = dec.Decode(&req)
	if r.URL.Path == "/orders/create" {
		_, _ = io.WriteString(w, sample(a.t, "create_ok.json", 0, 0))
		return
	}
	if r.URL.Path != "/payments/tokens/charge" {
		http.NotFound(w, r)
		return
	}
	a.calls = append(a.calls, req)
	a.hdrs = append(a.hdrs, r.Header.Get("X-Request-ID"))
	if prev, ok := a.seen[r.Header.Get("X-Request-ID")]; ok {
		_, _ = io.WriteString(w, prev)
		return
	}
	id, _ := strconv.ParseInt(req["InvoiceId"].(string), 10, 64)
	amount, _ := pay.Kopecks(req["Amount"].(json.Number).String())
	name := "charge_ok.json"
	switch req["Token"] {
	case "tok-declined-9999":
		name = "charge_declined.json"
	case "tok-badrequest-1":
		name = "charge_bad_request.json"
	}
	out := sample(a.t, name, id, amount)
	a.seen[r.Header.Get("X-Request-ID")] = out
	_, _ = io.WriteString(w, out)
}

func newTokenAPI(t *testing.T) (*tokenAPI, *httptest.Server) {
	a := &tokenAPI{t: t, seen: map[string]string{}}
	srv := httptest.NewServer(http.HandlerFunc(a.handler))
	t.Cleanup(srv.Close)
	return a, srv
}

func payHook(t *testing.T, id, amount int64, token string) *http.Request {
	t.Helper()
	return payHookAt(t, id, amount, token, time.Now())
}

// payHookAt то же, что payHook, а оплата проведена у кассы в at.
func payHookAt(t *testing.T, id, amount int64, token string, at time.Time) *http.Request {
	t.Helper()
	return signed(strings.ReplaceAll(sampleAt(t, "notify_pay_token.form", id, amount, at), "{{TOKEN}}", token), testSecret)
}

func TestRecurringSuite(t *testing.T) {
	a, srv := newTokenAPI(t)
	g := New(good(), srv.URL, srv.Client())
	gatewaytest.RunRecurring(t, gatewaytest.RecurCase{
		Gateway: g, Amount: 25000, Method: "tok-ok-12345678", Declined: "tok-declined-9999",
		// Часы ядра в наборе уходят вперёд, поэтому оплата у кассы в момент создания платежа, а не сейчас.
		Saved: func(p core.Payment, ext int64, method string) *http.Request {
			return payHookAt(t, p.ID, ext, method, p.CreatedAt)
		},
		Charged: func(p core.Payment, ext int64) *http.Request {
			return payHookAt(t, p.ID, ext, "tok-ok-12345678", p.CreatedAt)
		},
		Charges: a.charges,
	})
}

func TestChargeRequest(t *testing.T) {
	a, srv := newTokenAPI(t)
	g := New(good(), srv.URL, srv.Client())
	res, err := g.Charge(t.Context(), "tok-ok-12345678", core.Payment{ID: 9, UserID: 1001, Amount: 25050}, "recurring:1:2:1", gatewaytest.Allow)
	if err != nil || res.Declined || res.ExternalID != "9" {
		t.Fatalf("списание: %+v %v", res, err)
	}
	req := a.calls[0]
	if req["Token"] != "tok-ok-12345678" || req["AccountId"] != "1001" || req["InvoiceId"] != "9" || req["Currency"] != "RUB" ||
		req["Amount"].(json.Number).String() != "250.50" || req["TrInitiatorCode"].(json.Number).String() != "0" {
		t.Errorf("запрос: %v", req)
	}
	if a.hdrs[0] != "recurring:1:2:1" {
		t.Errorf("X-Request-ID: %q", a.hdrs[0])
	}
	if res, err := g.Charge(t.Context(), "tok-declined-9999", core.Payment{ID: 10, UserID: 1001, Amount: 100}, "k2", gatewaytest.Allow); err != nil || !res.Declined || !strings.Contains(res.Reason, "5051") {
		t.Errorf("отказ банка: %+v %v", res, err)
	}
	if res, err := g.Charge(t.Context(), "tok-badrequest-1", core.Payment{ID: 11, UserID: 1001, Amount: 100}, "k3", gatewaytest.Allow); err == nil || res.Declined {
		t.Errorf("запрос без Model это ошибка, не отказ абоненту: %+v %v", res, err)
	}
	for _, bad := range []string{"", "короткий", "tok with space 1234", "tok/12345678"} {
		if _, err := g.Charge(t.Context(), bad, core.Payment{ID: 1, UserID: 1, Amount: 100}, "k", gatewaytest.Allow); err == nil {
			t.Errorf("токен %q принят", bad)
		}
	}
	if len(a.calls) != 3 {
		t.Errorf("до кассы дошло %d запросов, ждали 3", len(a.calls))
	}
}

func TestTokenOnlyFromSignedPay(t *testing.T) {
	g := New(good(), "", nil)
	ev, err := g.Verify(payHook(t, 7, 30000, "tok-ok-12345678"))
	if err != nil || ev.Method != "tok-ok-12345678" || ev.Status != core.PayPaid {
		t.Fatalf("токен из Pay: %+v %v", ev, err)
	}
	if ev, err = g.Verify(payHook(t, 7, 30000, "плохой токен")); err != nil || ev.Method != "" {
		t.Fatalf("плохой токен принят: %+v %v", ev, err)
	}
	r := payHook(t, 7, 30000, "tok-ok-12345678")
	body, _ := io.ReadAll(r.Body)
	forged := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(strings.Replace(string(body), "tok-ok-12345678", "tok-chuzhoi-1234", 1)))
	forged.Header.Set("Content-HMAC", r.Header.Get("Content-HMAC"))
	if _, err := g.Verify(forged); err == nil {
		t.Fatal("подменённый токен принят")
	}
}

func TestChargeErrorHasNoSecrets(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, testSecret+"tok-ok-12345678", http.StatusInternalServerError)
	}))
	defer srv.Close()
	_, err := New(good(), srv.URL, srv.Client()).Charge(t.Context(), "tok-ok-12345678", core.Payment{ID: 1, Amount: 100}, "k", gatewaytest.Allow)
	if err == nil || strings.Contains(err.Error(), testSecret) || strings.Contains(err.Error(), "tok-ok") {
		t.Fatalf("ошибка выдаёт секрет: %v", err)
	}
}

func FuzzChargeResponse(f *testing.F) {
	for _, s := range []string{`{"Success":true,"Model":{"Status":"Completed"}}`, `{"Success":false,"Model":{"ReasonCode":5051}}`, `{}`, `[`,
		`{"Success":true,"Model":null}`, `{"Success":true,"Model":{"Status":"AwaitingAuthentication"}}`} {
		f.Add([]byte(s), "tok-ok-12345678")
	}
	f.Fuzz(func(t *testing.T, raw []byte, token string) {
		var out reply
		if json.Unmarshal(raw, &out) == nil {
			res, err := chargeResult("1", out)
			if err == nil && !res.Declined && res.ExternalID == "" {
				t.Fatal("принято списание без номера платежа")
			}
		}
		if validToken(token) && strings.ContainsAny(token, "/ ?#&=%") {
			t.Fatalf("токен %q с лишними знаками прошёл проверку", token)
		}
	})
}

func TestChargeLostResponseKeepsInvoice(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) }))
	defer srv.Close()
	res, err := New(good(), srv.URL, srv.Client()).Charge(t.Context(), "tok-ok-12345678", core.Payment{ID: 12, UserID: 1, Amount: 100}, "k", gatewaytest.Allow)
	if err == nil || res.ExternalID != "12" || res.Declined {
		t.Fatalf("потерянный ответ: %+v %v", res, err)
	}
}
