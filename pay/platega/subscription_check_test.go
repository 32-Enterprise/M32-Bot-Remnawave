package platega

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Сверка подписки по согласию спрашивает GET /subscription/{id}, было ли успешное списание позже момента: списания
// есть, подписка не просрочена, время последнего списания (из chargeMetrics, без него из корня ответа) позже.
// Время без пояса или не строкой RFC 3339 неизвестно: ответ «нет», отличить новое списание от пришедшего не по чему.
func TestSubscriptionChargedSince(t *testing.T) {
	since := time.Date(2026, 8, 9, 9, 0, 0, 0, time.UTC)
	after, before := "2026-08-09T09:10:00Z", "2026-08-09T08:50:00Z"
	cases := []struct {
		name     string
		status   any
		success  int
		metrics  any // lastChargeAt в chargeMetrics, nil: поля нет
		top      any // lastChargeAt в корне ответа
		expected bool
	}{
		{"списание позже момента", "Active", 2, after, nil, true},
		{"последнее списание уже пришло", "Active", 2, before, nil, false},
		{"списание ровно в момент", "Active", 2, "2026-08-09T09:00:00Z", nil, false},
		{"время с поясом", "Active", 2, "2026-08-09T12:10:00+03:00", nil, true},
		{"время с долями секунды", "Active", 2, "2026-08-09T09:00:00.5Z", nil, true},
		{"время только в корне", "Active", 2, nil, after, true},
		{"chargeMetrics важнее корня", "Active", 2, before, after, false},
		{"без списаний", "Active", 0, after, nil, false},
		{"просрочена", "PastDue", 2, after, nil, false},
		{"просрочена, PAST_DUE", "PAST_DUE", 2, after, nil, false},
		{"отменена после списания", "Cancelled", 2, after, nil, true},
		{"статус числом", 2, 2, after, nil, true},
		{"без времени", "Active", 2, nil, nil, false},
		{"время null", "Active", 2, json.RawMessage("null"), nil, false},
		{"время без пояса", "Active", 2, "2026-08-09T09:10:00", nil, false},
		{"время словом", "Active", 2, "вчера", nil, false},
		{"время числом", "Active", 2, 1786266600, nil, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			api, g := newAPI(t)
			metrics := map[string]any{"chargesTotal": tc.success, "chargesSuccess": tc.success}
			if tc.metrics != nil {
				metrics["lastChargeAt"] = tc.metrics
			}
			s := map[string]any{"id": "sub-x", "status": tc.status, "customerEmail": "payer@example.com", "chargeMetrics": metrics}
			if tc.top != nil {
				s["lastChargeAt"] = tc.top
			}
			api.subs["sub-x"] = s
			got, err := g.ChargedSince(t.Context(), "sub-x", since)
			if err != nil || got != tc.expected {
				t.Fatalf("списание позже %v: %v (%v), ждали %v", since, got, err, tc.expected)
			}
		})
	}
}

// Ответ из документации (testdata/subscription_get.json): последнее списание 2026-07-09T09:10:00Z. Подписки нет
// у кассы или нет номера: ошибка, ядро спросит снова.
func TestSubscriptionChargedSinceDoc(t *testing.T) {
	api, g := newAPI(t)
	var doc map[string]any
	if err := json.Unmarshal(fixture(t, "subscription_get.json"), &doc); err != nil {
		t.Fatal(err)
	}
	api.subs[docSub] = doc
	last := time.Date(2026, 7, 9, 9, 10, 0, 0, time.UTC)
	if got, err := g.ChargedSince(t.Context(), docSub, last.Add(-time.Minute)); err != nil || !got {
		t.Fatalf("списание после момента не видно: %v (%v)", got, err)
	}
	if got, err := g.ChargedSince(t.Context(), docSub, last); err != nil || got {
		t.Fatalf("уже пришедшее списание видно новым: %v (%v)", got, err)
	}
	if _, err := g.ChargedSince(t.Context(), "sub-unknown", last); err == nil {
		t.Fatal("сверка неизвестной подписки без ошибки")
	}
	if _, err := g.ChargedSince(t.Context(), "", last); err == nil {
		t.Fatal("сверка без номера подписки без ошибки")
	}
}

// Ответ кассы о подписке любой формы не роняет разбор. Сверка платежа подписки не делает его оплаченным; ответ
// разбирается или не разбирается одинаково для сверки платежа и сверки по согласию; «списание позже момента»
// бывает только у подписки, которую сверка платежа видит со списанием (ChargedUnseen), и не позже любого времени
// из ответа.
func FuzzSubscriptionInfo(f *testing.F) {
	doc, err := os.ReadFile(filepath.Join("testdata", "subscription_get.json"))
	if err != nil {
		f.Fatal(err)
	}
	f.Add(doc)
	for _, s := range []string{`{"status":"PastDue","chargeMetrics":{"chargesSuccess":1,"lastChargeAt":"2026-07-09T09:10:00Z"}}`,
		`{"status":"Active","lastChargeAt":"9999-12-31T23:59:59-23:59","chargeMetrics":{"chargesSuccess":3}}`,
		`{"chargeMetrics":{"chargesSuccess":"1"}}`, `{"chargeMetrics":null,"lastChargeAt":12}`, `null`, `[]`, ``} {
		f.Add([]byte(s))
	}
	var body []byte
	api := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(body) })
	g := New(cfg{"platega.merchant_id": "shop", "platega.secret": "s3cret"}, "http://platega.test",
		&http.Client{Transport: inMemory{api}})
	never := time.Date(10001, 1, 1, 0, 0, 0, 0, time.UTC)
	f.Fuzz(func(t *testing.T, b []byte) {
		body = b
		ev, err := g.Status(t.Context(), core.Payment{ID: 7, ExternalID: "sub-x", Recurring: true})
		if err == nil && (ev.Status != core.PayPending && ev.Status != core.PayFailed || ev.ExtAmount != 0) {
			t.Fatalf("сверка платежа подписки дала %+v", ev)
		}
		early, errEarly := g.ChargedSince(t.Context(), "sub-x", time.Time{})
		late, errLate := g.ChargedSince(t.Context(), "sub-x", never)
		switch {
		case (err == nil) != (errEarly == nil) || (err == nil) != (errLate == nil):
			t.Fatalf("один ответ разобран по-разному: %v, %v, %v", err, errEarly, errLate)
		case late:
			t.Fatal("списание позже любого времени из ответа")
		case early && !ev.ChargedUnseen:
			t.Fatalf("списание после момента у подписки, где сверка платежа его не видит: %+v", ev)
		}
	})
}
