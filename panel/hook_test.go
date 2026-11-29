package panel_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
	"github.com/32-Enterprise/worker/panel"
)

const hookSecret = "hook-secret-0123456789"

func signedRequest(body, secret string) *http.Request {
	r := httptest.NewRequest(http.MethodPost, "/panel/webhook", strings.NewReader(body))
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte(body))
	r.Header.Set(panel.HeaderSignature, hex.EncodeToString(m.Sum(nil)))
	return r
}

func TestWebhookHandler(t *testing.T) {
	st := coretest.NewStore()
	c := core.New(core.Deps{Store: st, Clock: coretest.NewClock(time.Now()), Config: coretest.NewConfig(t)})
	h := panel.WebhookHandler(c, func() string { return hookSecret }, slog.New(slog.NewTextHandler(io.Discard, nil)))
	body := `{"scope":"node","event":"node.connection_lost","timestamp":"` + time.Now().UTC().Format(time.RFC3339) + `","data":{}}`

	w := httptest.NewRecorder()
	h.ServeHTTP(w, signedRequest(body, "wrong-secret"))
	if w.Code != http.StatusUnauthorized || len(st.Tasks()) != 0 {
		t.Fatalf("неверная подпись: код %d, задач %d", w.Code, len(st.Tasks()))
	}

	w = httptest.NewRecorder()
	h.ServeHTTP(w, signedRequest(body, hookSecret))
	if w.Code != http.StatusOK || st.Pending(core.KindNotifyAdmin) != 1 {
		t.Fatalf("верная подпись: код %d, задач админу %d", w.Code, st.Pending(core.KindNotifyAdmin))
	}
}

func TestWebhookEmptySecretRejected(t *testing.T) {
	st := coretest.NewStore()
	c := core.New(core.Deps{Store: st, Config: coretest.NewConfig(t)})
	h := panel.WebhookHandler(c, func() string { return "" }, slog.New(slog.NewTextHandler(io.Discard, nil)))
	body := `{"scope":"node","event":"node.connection_lost","timestamp":"` + time.Now().UTC().Format(time.RFC3339) + `","data":{}}`
	for name, r := range map[string]*http.Request{
		"подпись пустым ключом": signedRequest(body, ""),
		"без подписи":           httptest.NewRequest(http.MethodPost, "/panel/webhook", strings.NewReader(body)),
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("%s: пустой секрет должен закрывать вебхук, код %d", name, w.Code)
		}
	}
	if len(st.Tasks()) != 0 {
		t.Fatalf("событие обработано без секрета: задач %d", len(st.Tasks()))
	}
}

// Повтор того же подписанного вебхука не обрабатывается второй раз, а ответ остаётся 200: панель не ретраит.
func TestWebhookReplayIgnored(t *testing.T) {
	st := coretest.NewStore()
	now := time.Now()
	clock := coretest.NewClock(now)
	c := core.New(core.Deps{Store: st, Clock: clock, Config: coretest.NewConfig(t)})
	h := panel.WebhookHandler(c, func() string { return hookSecret }, slog.New(slog.NewTextHandler(io.Discard, nil)))
	body := `{"scope":"node","event":"node.connection_lost","timestamp":"` + now.UTC().Format(time.RFC3339) + `","data":{}}`
	for i := range 3 {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, signedRequest(body, hookSecret))
		if w.Code != http.StatusOK {
			t.Fatalf("запрос %d: код %d", i+1, w.Code)
		}
	}
	if n := st.Pending(core.KindNotifyAdmin); n != 1 {
		t.Fatalf("событие обработано %d раз, ждали один", n)
	}
	// Другое событие с другой подписью проходит.
	other := strings.Replace(body, "connection_lost", "connection_restored", 1)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, signedRequest(other, hookSecret))
	if w.Code != http.StatusOK || st.Pending(core.KindNotifyAdmin) != 2 {
		t.Fatalf("другое событие: код %d, задач %d", w.Code, st.Pending(core.KindNotifyAdmin))
	}
}

// Та же подпись другим регистром букв это повтор.
func TestWebhookReplayIgnoresSignatureCase(t *testing.T) {
	st := coretest.NewStore()
	c := core.New(core.Deps{Store: st, Clock: coretest.NewClock(time.Now()), Config: coretest.NewConfig(t)})
	h := panel.WebhookHandler(c, func() string { return hookSecret }, slog.New(slog.NewTextHandler(io.Discard, nil)))
	body := `{"scope":"node","event":"node.connection_lost","timestamp":"` + time.Now().UTC().Format(time.RFC3339) + `","data":{}}`
	r1 := signedRequest(body, hookSecret)
	r2 := signedRequest(body, hookSecret)
	r2.Header.Set(panel.HeaderSignature, strings.ToUpper(r1.Header.Get(panel.HeaderSignature)))
	for _, r := range []*http.Request{r1, r2} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != http.StatusOK {
			t.Fatalf("код %d", w.Code)
		}
	}
	if n := st.Pending(core.KindNotifyAdmin); n != 1 {
		t.Fatalf("обработано %d раз", n)
	}
}
