package guard

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSecureHeaders(t *testing.T) {
	inner := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Server", "x")
		w.WriteHeader(http.StatusTeapot)
	})
	tests := []struct {
		name, path string
		frame      string
		cache      string
	}{
		{"healthz", "/healthz", "DENY", ""},
		{"api кабинета", "/api/app/me", "DENY", "no-store"},
		{"api админки", "/api/admin/me", "DENY", "no-store"},
		{"кабинет", "/app/", "", ""},
		{"админка", "/admin/", "DENY", ""},
		{"вебхук", "/pay/stars", "DENY", ""},
		{"неизвестный адрес", "/nope", "DENY", ""},
		{"архив своего дизайна", "/design/abc/index.html", "", ""},
		{"адрес архивов", "/design", "", ""},
		{"SDK своего дизайна", "/design-sdk/worker-design.js", "", ""},
		{"похожий адрес", "/designer", "DENY", ""},
		{"похожий адрес SDK", "/design-sdkx", "DENY", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			Secure(inner).ServeHTTP(rec, httptest.NewRequest("GET", tc.path, nil))
			h := rec.Header()
			if rec.Code != http.StatusTeapot {
				t.Fatalf("код %d: ответ внутреннего обработчика потерян", rec.Code)
			}
			if h.Get("X-Content-Type-Options") != "nosniff" || h.Get("Referrer-Policy") != "no-referrer" {
				t.Errorf("нет nosniff или Referrer-Policy: %v", h)
			}
			if h.Get("X-Frame-Options") != tc.frame {
				t.Errorf("X-Frame-Options: %q, ждали %q", h.Get("X-Frame-Options"), tc.frame)
			}
			if h.Get("Cache-Control") != tc.cache {
				t.Errorf("Cache-Control: %q, ждали %q", h.Get("Cache-Control"), tc.cache)
			}
			if h.Get("Server") != "" {
				t.Errorf("заголовок Server: %q", h.Get("Server"))
			}
		})
	}
}
