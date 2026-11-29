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

// Каждый адрес процесса отвечает с заголовками безопасности и без заголовка Server.
func TestEveryAddressHasSecurityHeaders(t *testing.T) {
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
			if !isApp && h.Get("X-Frame-Options") != "DENY" {
				t.Errorf("X-Frame-Options: %q", h.Get("X-Frame-Options"))
			}
			if isApp && h.Get("X-Frame-Options") != "" {
				t.Error("кабинету нельзя запрещать фрейм Telegram")
			}
			if strings.HasPrefix(ad.path, "/api/") && h.Get("Cache-Control") != "no-store" {
				t.Errorf("Cache-Control: %q", h.Get("Cache-Control"))
			}
		})
	}
}
