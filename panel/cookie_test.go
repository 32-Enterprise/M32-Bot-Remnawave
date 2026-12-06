package panel_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/32-Enterprise/worker/panel"
)

// Панель за воротами (nginx пускает только с секретной кукой из ссылки входа): кука уходит в каждом запросе.
func TestGateCookieSentWithEveryRequest(t *testing.T) {
	var mu sync.Mutex
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		got = append(got, r.Header.Get("Cookie"))
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"response":{"version":"2.8.1"}}`))
	}))
	defer srv.Close()

	c := panel.New(srv.URL, "tok", nil).WithCookie("gate=abc123")
	for range 2 {
		if _, err := c.Version(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if len(got) != 2 || got[0] != "gate=abc123" || got[1] != "gate=abc123" {
		t.Fatalf("кука ворот не ушла в каждом запросе: %q", got)
	}
}

// Без куки заголовка Cookie нет вовсе: обычные панели не должны получать пустой заголовок.
func TestNoGateCookieNoHeader(t *testing.T) {
	var has bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, has = r.Header["Cookie"]
		_, _ = w.Write([]byte(`{"response":{"version":"2.8.1"}}`))
	}))
	defer srv.Close()
	if _, err := panel.New(srv.URL, "tok", nil).WithCookie("").Version(context.Background()); err != nil {
		t.Fatal(err)
	}
	if has {
		t.Fatal("пустая кука дала заголовок Cookie")
	}
}

// Ворота рвут соединение без куки: ошибка повторяемая, а значение куки в текст ошибки не попадает.
func TestGateCookieNotLeaked(t *testing.T) {
	const secret = "gate=very-secret-cookie-value"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hj, ok := w.(http.Hijacker)
		if !ok {
			t.Fatal("нет Hijacker")
		}
		conn, _, _ := hj.Hijack()
		_ = conn.Close()
	}))
	defer srv.Close()
	_, err := panel.New(srv.URL, "tok", nil).WithCookie(secret).Version(context.Background())
	if err == nil {
		t.Fatal("ждали ошибку")
	}
	if strings.Contains(err.Error(), "very-secret-cookie-value") {
		t.Fatalf("кука утекла в ошибку: %v", err)
	}
	if !panel.IsRetryable(err) {
		t.Fatalf("оборванное соединение должно повторяться: %v", err)
	}
}
