package main

import (
	"io"
	"log/slog"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/settings"
)

// secureApp собирает процесс на https://bot.example.com с фейковым Telegram.
func secureApp(t *testing.T) *app {
	t.Helper()
	tgSrv, _ := fakeTelegram(t)
	env := Env{
		BotToken: "123456:secret-bot-token", OwnerID: 1, PublicURL: "https://bot.example.com",
		PanelURL: "http://127.0.0.1:1", PanelToken: "secret-panel-token",
		SecretKey: settings.NewKey(), DBPath: filepath.Join(t.TempDir(), "w.db"), TelegramURL: tgSrv.URL,
	}
	a, err := build(env, slog.NewTextHandler(io.Discard, nil))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = a.db.Close() })
	return a
}

// Каждый адрес процесса отвечает с заголовками безопасности и без заголовка Server. Свой дизайн и кабинет
// показываются во фрейме, остальным фрейм запрещён.
func TestEveryAddressHasSecurityHeaders(t *testing.T) {
	a := secureApp(t)
	addrs := []struct{ method, path string }{
		{"GET", "/healthz"},
		{"POST", "/tg/webhook"},
		{"POST", "/pay/stars"},
		{"POST", "/pay/unknown"},
		{"POST", "/panel/webhook"},
		{"GET", "/dl/happ/token"},
		{"GET", "/api/app/me"},
		{"GET", "/api/app/nope"},
		{"GET", "/api/admin/me"},
		{"GET", "/api/admin/nope"},
		{"GET", "/app/"},
		{"GET", "/admin/"},
		{"GET", "/assets/none.js"},
		{"GET", "/nope"},
		{"PUT", "/healthz"},
		{"GET", "/design/" + strings.Repeat("a", 64) + "/index.html"},
		{"GET", "/design/" + strings.Repeat("a", 64) + "/x/../index.html"},
		{"POST", "/design/"},
		{"GET", "/design"},
		{"GET", "/design-sdk/worker-design.js"},
	}
	for _, ad := range addrs {
		t.Run(ad.method+" "+ad.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			a.handler.ServeHTTP(rec, httptest.NewRequest(ad.method, ad.path, strings.NewReader("{}")))
			h := rec.Header()
			if h.Get("X-Content-Type-Options") != "nosniff" {
				t.Errorf("нет nosniff (код %d)", rec.Code)
			}
			if h.Get("Referrer-Policy") == "" {
				t.Error("нет Referrer-Policy")
			}
			if _, has := h["Server"]; has {
				t.Error("есть заголовок Server")
			}
			isApp := strings.HasPrefix(ad.path, "/app")
			isDesign := strings.HasPrefix(ad.path, "/design")
			if !isApp && !isDesign && h.Get("X-Frame-Options") != "DENY" {
				t.Errorf("X-Frame-Options: %q", h.Get("X-Frame-Options"))
			}
			if (isApp || isDesign) && h.Get("X-Frame-Options") != "" {
				t.Error("кабинету и своему дизайну нельзя запрещать фрейм")
			}
			if csp := h.Get("Content-Security-Policy"); isDesign && !strings.HasPrefix(csp, "sandbox allow-scripts allow-forms;") {
				t.Errorf("свой дизайн без песочницы (код %d): %q", rec.Code, csp)
			}
			if strings.HasPrefix(ad.path, "/api/") && h.Get("Cache-Control") != "no-store" {
				t.Errorf("Cache-Control: %q", h.Get("Cache-Control"))
			}
		})
	}
}

// Отказ запросам не с нашей страницы (Origin: null, Sec-Fetch-Site cross-site и same-site) действует только
// на API кабинета и админки. Вебхуки касс, Telegram и панели, ссылка отписки из письма и скачивание приложения
// отвечают так же, как без этих заголовков: их шлют чужие серверы и чужие страницы.
func TestForeignOriginOnlyForAPI(t *testing.T) {
	a := secureApp(t)
	send := func(method, path string, foreign bool) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader("{}"))
		if foreign {
			req.Header.Set("Origin", "null")
			req.Header.Set("Sec-Fetch-Site", "cross-site")
		}
		rec := httptest.NewRecorder()
		a.handler.ServeHTTP(rec, req)
		return rec
	}
	for _, ad := range []struct{ method, path string }{
		{"POST", "/pay/stars"},
		{"POST", "/pay/yookassa"},
		{"POST", "/tg/webhook"},
		{"POST", "/panel/webhook"},
		{"GET", "/app/unsub?t=x"},
		{"POST", "/app/unsub?t=x"},
		{"GET", "/dl/happ/token"},
		{"GET", "/healthz"},
	} {
		own, foreign := send(ad.method, ad.path, false), send(ad.method, ad.path, true)
		if own.Code != foreign.Code || strings.Contains(foreign.Body.String(), "E1002") {
			t.Errorf("%s %s: свой %d, чужой %d %s", ad.method, ad.path, own.Code, foreign.Code, foreign.Body)
		}
	}
	if rec := send("GET", "/api/app/me", true); rec.Code != 403 || !strings.Contains(rec.Body.String(), "E1002") {
		t.Errorf("API кабинета с чужой страницы: %d %s", rec.Code, rec.Body)
	}
}
