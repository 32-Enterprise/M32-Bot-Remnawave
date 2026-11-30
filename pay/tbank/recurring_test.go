package tbank

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/pay/gatewaytest"
)

// recAPI это поддельный Т-Банк с Init, Charge и RemoveCard. Ответы Charge и RemoveCard взяты из образцов в testdata.
type recAPI struct {
	t       *testing.T
	mu      sync.Mutex
	next    int
	reqs    map[string][]map[string]any
	removed []string
}

func newRecAPI(t *testing.T) (*recAPI, *httptest.Server) {
	a := &recAPI{t: t, next: 5000, reqs: map[string][]map[string]any{}}
	srv := httptest.NewServer(a)
	t.Cleanup(srv.Close)
	return a, srv
}

func (a *recAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	var req map[string]any
	dec := json.NewDecoder(r.Body)
	dec.UseNumber()
	if err := dec.Decode(&req); err != nil || req["Token"] != token(req, "pass") {
		http.Error(w, "bad token", http.StatusUnauthorized)
		return
	}
	a.reqs[r.URL.Path] = append(a.reqs[r.URL.Path], req)
	switch r.URL.Path {
	case "/Init":
		a.next++
		_, _ = w.Write([]byte(`{"Success":true,"ErrorCode":"0","Status":"NEW","PaymentId":"` + strconv.Itoa(a.next) +
			`","OrderId":"` + req["OrderId"].(string) + `","Amount":` + req["Amount"].(json.Number).String() + `,"PaymentURL":"https://pay.test/x"}`))
	case "/Charge":
		name := "charge_ok.json"
		if flex(req["RebillId"]) == "666" {
			name = "charge_rejected.json"
		}
		_, _ = w.Write(read(a.t, name))
	case "/RemoveCard":
		name := "remove_card_ok.json"
		if flex(req["CardId"]) == "0" {
			name = "remove_card_missing.json"
		}
		a.removed = append(a.removed, flex(req["CardId"]))
		_, _ = w.Write(read(a.t, name))
	default:
		http.NotFound(w, r)
	}
}

func flex(v any) string { return flexString(v) }

// count отдаёт, сколько запросов пришло на путь.
func (a *recAPI) count(path string) int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.reqs[path])
}

// recHook это подписанное уведомление Т-Банка: образец notification.json с номером платежа кассы и добавками.
func recHook(t *testing.T, order int64, paymentID string, amount int64, extra map[string]any) *http.Request {
	t.Helper()
	var f map[string]any
	dec := json.NewDecoder(bytes.NewReader(read(t, "notification.json")))
	dec.UseNumber()
	if err := dec.Decode(&f); err != nil {
		t.Fatal(err)
	}
	f["OrderId"], f["Amount"], f["Status"] = strconv.FormatInt(order, 10), json.Number(strconv.FormatInt(amount, 10)), "CONFIRMED"
	f["PaymentId"] = json.Number(paymentID)
	for k, v := range extra {
		f[k] = v
	}
	f["Token"] = token(f, "pass")
	body, _ := json.Marshal(f)
	r := httptest.NewRequest(http.MethodPost, "/pay/tbank", bytes.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	return r
}

func TestRecurringSuite(t *testing.T) {
	a, srv := newRecAPI(t)
	g := New(full, srv.URL, srv.Client())
	gatewaytest.RunRecurring(t, gatewaytest.RecurCase{
		Gateway: g, Amount: 25000, Method: "5001:322264:w7", Declined: "666:322264:w8", NoIdempotency: true,
		Saved: func(p core.Payment, ext int64, method string) *http.Request {
			// Номер способа в вебхуке это первая часть строки способа из набора.
			rebill := strings.SplitN(method, ":", 2)[0]
			return recHook(t, p.ID, p.ExternalID, ext, map[string]any{"RebillId": json.Number(rebill), "CardId": json.Number("322264")})
		},
		Charged: func(p core.Payment, ext int64) *http.Request { return recHook(t, p.ID, p.ExternalID, ext, nil) },
		Charges: func() int { return a.count("/Charge") },
	})
}

func TestCreateSavingRequest(t *testing.T) {
	a, srv := newRecAPI(t)
	g := New(full, srv.URL, srv.Client())
	if _, err := g.CreateSaving(t.Context(), core.Payment{ID: 7, Amount: 25000}); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Create(t.Context(), core.Payment{ID: 8, Amount: 25000}); err != nil {
		t.Fatal(err)
	}
	saving, plain := a.reqs["/Init"][0], a.reqs["/Init"][1]
	if saving["Recurrent"] != "Y" || saving["CustomerKey"] != "w7" {
		t.Errorf("родительский платёж не просит сохранить карту: %v", saving)
	}
	if _, ok := plain["Recurrent"]; ok {
		t.Errorf("обычный платёж просит сохранить карту: %v", plain)
	}
}

func TestMethodOnlyFromConfirmedWithRebill(t *testing.T) {
	_, srv := newRecAPI(t)
	g := New(full, srv.URL, srv.Client())
	ev, err := g.Verify(recHook(t, 7, "2304567", 25000, map[string]any{"RebillId": json.Number("5001")}))
	if err != nil || ev.Method != "5001:12345:w7" {
		t.Fatalf("способ из уведомления: %+v (%v)", ev, err)
	}
	ev, err = g.Verify(recHook(t, 7, "2304567", 25000, nil))
	if err != nil || ev.Method != "" {
		t.Fatalf("обычная оплата не должна давать способ: %+v (%v)", ev, err)
	}
	for _, bad := range []any{"1:2", "../x", "a b"} {
		ev, err := g.Verify(recHook(t, 7, "2304567", 25000, map[string]any{"RebillId": bad}))
		if err != nil || ev.Method != "" {
			t.Errorf("RebillId %v: %+v (%v)", bad, ev, err)
		}
	}
	// Без подписи способа нет: подделанное уведомление отклоняется целиком.
	r := recHook(t, 7, "2304567", 25000, map[string]any{"RebillId": json.Number("5001")})
	body := bytes.Replace(readBody(r), []byte(`"RebillId":5001`), []byte(`"RebillId":9999`), 1)
	if _, err := g.Verify(httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))); err == nil {
		t.Fatal("подмена RebillId принята")
	}
}

func TestChargeInitThenCharge(t *testing.T) {
	a, srv := newRecAPI(t)
	g := New(full, srv.URL, srv.Client())
	g.Hook = "https://h/pay/tbank"
	res, err := g.Charge(t.Context(), "5001:322264:w7", core.Payment{ID: 21, Amount: 30000}, "k", gatewaytest.Allow)
	if err != nil || res.Declined || res.ExternalID == "" {
		t.Fatalf("списание: %+v (%v)", res, err)
	}
	init, charge := a.reqs["/Init"][0], a.reqs["/Charge"][0]
	if init["OrderId"] != "21" || flex(init["Amount"]) != "30000" || init["NotificationURL"] != "https://h/pay/tbank" {
		t.Errorf("Init: %v", init)
	}
	if _, ok := init["Recurrent"]; ok {
		t.Error("Init списания просит сохранить карту")
	}
	if init["OperationInitiatorType"] != "R" {
		t.Errorf("списание не помечено как рекуррентное по инициативе магазина: %v", init["OperationInitiatorType"])
	}
	if flex(charge["RebillId"]) != "5001" || flex(charge["PaymentId"]) != res.ExternalID {
		t.Errorf("Charge: %v", charge)
	}
	res, err = g.Charge(t.Context(), "666:322264:w7", core.Payment{ID: 22, Amount: 30000}, "k", gatewaytest.Allow)
	if err != nil || !res.Declined || res.Reason == "" {
		t.Fatalf("отказ: %+v (%v)", res, err)
	}
	for _, bad := range []string{"", "5001", "5001:x:y:z", "5/1:1:w1", ":1:w1"} {
		if _, err := g.Charge(t.Context(), bad, core.Payment{ID: 1, Amount: 100}, "k", gatewaytest.Allow); err == nil {
			t.Errorf("способ %q принят", bad)
		}
	}
	if len(a.reqs["/Init"]) != 2 {
		t.Errorf("запросов Init %d, ждали 2: мусорный способ дошёл до кассы", len(a.reqs["/Init"]))
	}
}

func TestRevoke(t *testing.T) {
	a, srv := newRecAPI(t)
	g := New(full, srv.URL, srv.Client())
	if err := g.Revoke(t.Context(), "5001:322264:w7"); err != nil || len(a.removed) != 1 || a.removed[0] != "322264" {
		t.Fatalf("отзыв: %v %v", err, a.removed)
	}
	if a.reqs["/RemoveCard"][0]["CustomerKey"] != "w7" {
		t.Errorf("RemoveCard: %v", a.reqs["/RemoveCard"][0])
	}
	if err := g.Revoke(t.Context(), "5001:0:w7"); err != nil {
		t.Errorf("карты уже нет в кассе, отзыв должен считаться выполненным: %v", err)
	}
	if err := g.Revoke(t.Context(), "5001::w7"); err != nil || len(a.removed) != 2 {
		t.Errorf("без номера карты кассе не пишем: %v %v", err, a.removed)
	}
	srv.Close()
	if err := g.Revoke(t.Context(), "5001:322264:w7"); err == nil {
		t.Error("недоступная касса должна давать ошибку, чтобы отзыв повторился")
	}
}

func FuzzChargeResponse(f *testing.F) {
	for _, s := range []string{`{"Success":true,"ErrorCode":"0","Status":"CONFIRMED","PaymentId":"1"}`, `{"Success":false,"ErrorCode":"1051"}`, `{}`, `[`,
		`{"Status":"REJECTED","Success":true,"ErrorCode":"0"}`} {
		f.Add([]byte(s), "5001:1:w1")
	}
	f.Fuzz(func(t *testing.T, raw []byte, method string) {
		var out reply
		err := json.Unmarshal(raw, &out)
		if err == nil && (!out.Success || out.ErrorCode != "0") {
			err = &refusal{code: out.ErrorCode}
		}
		res, cerr := chargeResult("1", out, err)
		if cerr == nil && !res.Declined && res.ExternalID == "" {
			t.Fatal("принято списание без номера платежа")
		}
		if reb, card, cust, ok := splitMethod(method); ok && (!safeID(reb) || strings.ContainsAny(card+cust, "/ ?#&")) {
			t.Fatalf("способ %q прошёл разбор с лишними знаками", method)
		}
	})
}

func TestChargeGuardBetweenInitAndCharge(t *testing.T) {
	a, srv := newRecAPI(t)
	g := New(full, srv.URL, srv.Client())
	// Согласие отключают, пока идёт Init: Charge уходить не должен.
	hooks := gatewaytest.Allow
	hooks.Allowed = func() (bool, error) { return len(a.reqs["/Init"]) == 0, nil }
	res, err := g.Charge(t.Context(), "5001:322264:w7", core.Payment{ID: 30, Amount: 100}, "k", hooks)
	if err != nil || !res.Declined || res.ExternalID == "" {
		t.Fatalf("отключённое согласие: %+v %v", res, err)
	}
	if len(a.reqs["/Charge"]) != 0 {
		t.Fatal("Charge ушёл по отключённому согласию")
	}
}

// Сбой базы при проверке согласия между Init и Charge: Charge не идёт, ответ ошибкой без номера платежа,
// поэтому ядро не считает это отказом и повторит попытку новым Init.
func TestChargeGuardFailureIsNotDecline(t *testing.T) {
	a, srv := newRecAPI(t)
	g := New(full, srv.URL, srv.Client())
	recorded := ""
	hooks := core.ChargeHooks{
		Allowed:   func() (bool, error) { return false, errors.New("база недоступна") },
		RecordExt: func(ext string) error { recorded = ext; return nil },
	}
	res, err := g.Charge(t.Context(), "5001:322264:w7", core.Payment{ID: 32, Amount: 100}, "k", hooks)
	if err == nil || res.Declined || res.ExternalID != "" || recorded != "" {
		t.Fatalf("сбой проверки: %+v %v, записан номер %q", res, err, recorded)
	}
	if strings.Contains(err.Error(), "база") {
		t.Fatalf("в ошибке кассы чужой текст: %v", err)
	}
	if len(a.reqs["/Charge"]) != 0 {
		t.Fatal("Charge ушёл без подтверждения ядра")
	}
}

func TestChargeKeepsPaymentIDOnLostResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/Charge" {
			panic(http.ErrAbortHandler) // соединение рвётся без ответа
		}
		_, _ = w.Write([]byte(`{"Success":true,"ErrorCode":"0","Status":"NEW","PaymentId":"7001","OrderId":"31","Amount":100,"PaymentURL":"u"}`))
	}))
	defer srv.Close()
	g := New(full, srv.URL, srv.Client())
	res, err := g.Charge(t.Context(), "5001:322264:w7", core.Payment{ID: 31, Amount: 100}, "k", gatewaytest.Allow)
	if err == nil || res.ExternalID != "7001" || res.Declined {
		t.Fatalf("потерянный ответ Charge: %+v %v", res, err)
	}
}

// Номер платежа из Init уходит ядру до Charge. Ядро его не записало: Charge не идёт, денег не взято.
func TestChargeRecordsPaymentIDBeforeCharge(t *testing.T) {
	a, srv := newRecAPI(t)
	g := New(full, srv.URL, srv.Client())
	var got string
	var chargesSeen int
	hooks := gatewaytest.Allow
	hooks.RecordExt = func(ext string) error {
		got, chargesSeen = ext, len(a.reqs["/Charge"])
		return nil
	}
	res, err := g.Charge(t.Context(), "5001:322264:w7", core.Payment{ID: 40, Amount: 100}, "k", hooks)
	if err != nil || got == "" || got != res.ExternalID || chargesSeen != 0 {
		t.Fatalf("номер не отдан до Charge: %q %+v %v (Charge до записи: %d)", got, res, err, chargesSeen)
	}

	hooks.RecordExt = func(string) error { return errors.New("база недоступна") }
	res, err = g.Charge(t.Context(), "5001:322264:w7", core.Payment{ID: 41, Amount: 100}, "k", hooks)
	if err == nil || res.Declined || res.ExternalID != "" {
		t.Fatalf("запись не прошла, а ответ как у списания: %+v %v", res, err)
	}
	if n := len(a.reqs["/Charge"]); n != 1 {
		t.Fatalf("Charge ушёл без записанного номера: запросов %d", n)
	}
}
