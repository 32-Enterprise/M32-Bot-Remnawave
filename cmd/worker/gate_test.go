package main

import (
	"io"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/api"
	"github.com/32-Enterprise/worker/settings"
)

// gatePass проходит ворота админки так, как владелец: открывает ссылку ворот на настоящем процессе и отдаёт куку
// ворот для заголовка Cookie.
func gatePass(t *testing.T, a *app) string {
	t.Helper()
	link, err := a.core.AdminGateLink(t.Context(), a.core.ConsoleActor())
	if err != nil {
		t.Fatal(err)
	}
	_, secret, ok := strings.Cut(link.URL, "/admin/g/")
	if !ok {
		t.Fatalf("в ссылке ворот нет /admin/g/, ворота включены: %v", link.On)
	}
	rec := httptest.NewRecorder()
	a.handler.ServeHTTP(rec, httptest.NewRequest("GET", "/admin/g/"+secret, nil))
	for _, c := range rec.Result().Cookies() {
		if c.Name == api.GateCookie {
			return c.Name + "=" + c.Value
		}
	}
	t.Fatalf("ссылка ворот не поставила куку: %d", rec.Code)
	return ""
}

// На настоящем процессе админка без куки ворот неотличима от несуществующего адреса: тот же код, тело и заголовки
// у страницы, адреса без косой черты, API, входа и файлов админки. С кукой ворот всё работает как раньше.
func TestAdminGateOnServer(t *testing.T) {
	tgSrv, _ := fakeTelegram(t)
	env := Env{BotToken: "123456:secret-bot-token", OwnerID: 1, PublicURL: "https://bot.example.com",
		PanelURL: "http://127.0.0.1:1", PanelToken: "secret-panel-token", SecretKey: settings.NewKey(),
		DBPath: filepath.Join(t.TempDir(), "w.db"), TelegramURL: tgSrv.URL}
	a, err := build(env, slog.NewTextHandler(io.Discard, nil))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.db.Close() })
	send := func(method, path, cookie string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader("{}"))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Worker", "1")
		if cookie != "" {
			req.Header.Set("Cookie", cookie)
		}
		rec := httptest.NewRecorder()
		a.handler.ServeHTTP(rec, req)
		return rec
	}
	same := func(rec, want *httptest.ResponseRecorder) bool {
		return rec.Code == want.Code && rec.Body.String() == want.Body.String() && maps.EqualFunc(rec.Header(), want.Header(), slices.Equal)
	}
	for _, c := range []struct{ method, path, random string }{
		{"GET", "/admin/", "/qwerty/"},
		{"GET", "/admin", "/qwerty"},
		{"GET", "/admin/g/wrong-secret", "/qwerty/g/wrong-secret"},
		{"GET", "/assets/admin-YKdZkKuA.js", "/qwerty/admin-YKdZkKuA.js"},
		{"GET", "/api/admin/me", "/api/qwerty/me"},
		{"POST", "/api/admin/login", "/api/qwerty/login"},
		{"GET", "/api/admin", "/api/qwerty"},
		{"POST", "/api/admin", "/api/qwerty"},
	} {
		rec, want := send(c.method, c.path, ""), send(c.method, c.random, "")
		if want.Code != 404 || !same(rec, want) {
			t.Errorf("%s %s: %d %v %q, у несуществующего %d %v %q", c.method, c.path, rec.Code, rec.Header(), rec.Body,
				want.Code, want.Header(), want.Body)
		}
	}

	gate := gatePass(t, a)
	if rec := send("GET", "/api/admin/me", gate); rec.Code != 401 {
		t.Errorf("API с кукой ворот без сессии: %d", rec.Code)
	}
	if rec := send("GET", "/admin", gate); rec.Code != http.StatusMovedPermanently || rec.Header().Get("Location") != "/admin/" {
		t.Errorf("/admin с кукой ворот: %d %v", rec.Code, rec.Header())
	}
	if rec := send("GET", "/admin/", gate); rec.Code == 404 {
		t.Errorf("страница с кукой ворот: %d", rec.Code)
	}
	if rec, want := send("GET", "/api/admin", gate), send("GET", "/api/qwerty", gate); rec.Code != 404 || rec.Body.String() != want.Body.String() {
		t.Errorf("/api/admin без косой черты с кукой ворот: %d %q", rec.Code, rec.Body)
	}
}
