package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core/coretest"
)

// Сайт видит баланс, списывает, повторяет без второго списания и отменяет.
func TestExtPayHTTP(t *testing.T) {
	e, _ := extGrantEnv(t)
	ctx := t.Context()
	d := ExtGrantDeps{Core: e.c}
	balance, pay, void := ExtBalance(d), ExtPay(d), ExtPayVoid(d)
	u, err := e.c.Register(ctx, 2001, "petr", "ru")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := coretest.Adjust(ctx, e.c, u.ID, 50_000, "тест"); err != nil {
		t.Fatal(err)
	}
	body := `{"tg_id":2001,"amount":29600,"ref":"pay1","title":"WireGuard, 90 дн."}`
	steps := []struct {
		name string
		h    http.Handler
		body string
		code int
		want string
	}{
		{"баланс", balance, `{"tg_id":2001}`, 200, `"balance":50000`},
		{"списание", pay, body, 200, `"balance":20400`},
		{"повтор", pay, body, 200, `"balance":20400`},
		{"та же оплата, другая сумма", pay, strings.Replace(body, "29600", "100", 1), 409, "ref used"},
		{"не хватает", pay, strings.Replace(body, "pay1", "pay2", 1), 402, "not enough"},
		{"отмена", void, body, 200, `"balance":50000`},
		{"повтор отмены", void, body, 200, `"balance":50000`},
		{"списание после отмены", pay, body, 410, "voided"},
		{"нет в боте", balance, `{"tg_id":9999}`, 404, "no user"},
		{"нет в боте, списание", pay, strings.Replace(body, "2001", "9999", 1), 404, "no user"},
		{"плохая сумма", pay, strings.Replace(body, "29600", "-5", 1), 400, "bad request"},
		{"лишнее поле", balance, `{"tg_id":2001,"x":1}`, 400, "bad request"},
		{"не JSON", pay, `amount=5`, 400, "bad request"},
	}
	for _, s := range steps {
		w := extPost(s.h, extIP, extKey, s.body)
		if w.Code != s.code || !strings.Contains(w.Body.String(), s.want) || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s: %d %s", s.name, w.Code, w.Body)
		}
	}
	if err := e.c.Ban(ctx, e.c.ConsoleActor(), u.ID, "тест"); err != nil {
		t.Fatal(err)
	}
	if w := extPost(pay, extIP, extKey, strings.Replace(body, "pay1", "pay3", 1)); w.Code != 403 {
		t.Fatalf("забаненный: %d %s", w.Code, w.Body)
	}
}

// Деньги отдаём только сайту: без ключа, с чужим ключом и с чужого адреса ничего не видно и не списать.
func TestExtPayHTTPAuth(t *testing.T) {
	e, _ := extGrantEnv(t)
	if _, err := e.c.Register(t.Context(), 2001, "petr", "ru"); err != nil {
		t.Fatal(err)
	}
	d := ExtGrantDeps{Core: e.c}
	for name, h := range map[string]http.Handler{"balance": ExtBalance(d), "pay": ExtPay(d), "void": ExtPayVoid(d)} {
		for _, c := range []struct{ ip, key string }{{extIP, ""}, {extIP, extKey + "x"}, {"203.0.113.8", extKey}} {
			if w := extPost(h, c.ip, c.key, `{"tg_id":2001}`); w.Code != http.StatusUnauthorized || strings.Contains(w.Body.String(), "balance\"") {
				t.Fatalf("%s %+v: %d %s", name, c, w.Code, w.Body)
			}
		}
	}
	h := ExtPay(d)
	var last *httptest.ResponseRecorder
	for range extFailLimit + 1 {
		last = extPost(h, "203.0.113.9", "нет", `{}`)
	}
	if last.Code != http.StatusTooManyRequests {
		t.Fatalf("перебор ключа: %d", last.Code)
	}
}
