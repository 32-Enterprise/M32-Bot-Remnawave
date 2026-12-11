package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const (
	extKey = "kl_test_0123456789abcdef0123456789"
	extIP  = "203.0.113.7"
)

func extGrantEnv(t *testing.T) (*appEnv, http.Handler) {
	t.Helper()
	e := newAppEnv(t)
	if err := e.cfg.SetSecret("ext.key", extKey); err != nil {
		t.Fatal(err)
	}
	if err := e.cfg.Set("ext.ip", extIP); err != nil {
		t.Fatal(err)
	}
	return e, ExtGrant(ExtGrantDeps{Core: e.c, Now: e.clock.Now})
}

func extPost(h http.Handler, ip, key, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, "/api/ext/grant", strings.NewReader(body))
	r.RemoteAddr = ip + ":51000"
	if key != "" {
		r.Header.Set("Authorization", "Bearer "+key)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestExtGrantHTTP(t *testing.T) {
	e, h := extGrantEnv(t)
	ctx := t.Context()
	if _, err := e.c.Register(ctx, 2001, "petr", "ru"); err != nil {
		t.Fatal(err)
	}
	e.bought(2001, e.tariff("Месяц", 100, 3, 50))
	u, _ := e.c.UserByTg(ctx, 2001)
	before, err := e.c.Sub(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}

	body := `{"tg_id":2001,"days":30,"ref":"code:15"}`
	w := extPost(h, extIP, extKey, body)
	if w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("продление: %d %s", w.Code, w.Body)
	}
	var out ExtGrantResponse
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil || !out.EndsAt.Equal(before.ExpiresAt.AddDate(0, 0, 30)) {
		t.Fatalf("срок: %s %v", w.Body, err)
	}
	if w := extPost(h, extIP, extKey, body); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), out.EndsAt.Format(time.RFC3339)) {
		t.Fatalf("повтор: %d %s", w.Code, w.Body)
	}
	if after, _ := e.c.Sub(ctx, u.ID); !after.ExpiresAt.Equal(out.EndsAt) {
		t.Fatalf("повтор добавил дни: %v", after.ExpiresAt)
	}

	if _, err := e.c.Register(ctx, 2002, "anna", "ru"); err != nil {
		t.Fatal(err)
	}
	e.bought(2002, e.tariff("Второй", 100, 3, 50))
	if w := extPost(h, extIP, extKey, `{"tg_id":2002,"days":30,"ref":"code:15"}`); w.Code != http.StatusConflict {
		t.Fatalf("чужой код: %d %s", w.Code, w.Body)
	}

	for _, c := range []struct {
		name, body string
		code       int
	}{
		{"нет подписки", `{"tg_id":9999,"days":30,"ref":"code:16"}`, http.StatusNotFound},
		{"ноль дней", `{"tg_id":2001,"days":0,"ref":"code:17"}`, http.StatusBadRequest},
		{"год с лишним", `{"tg_id":2001,"days":400,"ref":"code:17"}`, http.StatusBadRequest},
		{"без ref", `{"tg_id":2001,"days":3}`, http.StatusBadRequest},
		{"лишнее поле", `{"tg_id":2001,"days":3,"ref":"code:18","user_id":1}`, http.StatusBadRequest},
		{"не JSON", `days=3`, http.StatusBadRequest},
		{"большое тело", `{"tg_id":2001,"days":3,"ref":"` + strings.Repeat("a", 5000) + `"}`, http.StatusBadRequest},
	} {
		if w := extPost(h, extIP, extKey, c.body); w.Code != c.code {
			t.Fatalf("%s: %d %s", c.name, w.Code, w.Body)
		}
	}
}

// Чужой ключ или чужой адрес: 401, дни не добавляются; 10 неверных попыток в минуту, дальше 429.
func TestExtGrantHTTPAuth(t *testing.T) {
	e, h := extGrantEnv(t)
	ctx := t.Context()
	if _, err := e.c.Register(ctx, 2001, "petr", "ru"); err != nil {
		t.Fatal(err)
	}
	e.bought(2001, e.tariff("Месяц", 100, 3, 50))
	u, _ := e.c.UserByTg(ctx, 2001)
	before, _ := e.c.Sub(ctx, u.ID)
	body := `{"tg_id":2001,"days":30,"ref":"code:15"}`
	for _, c := range []struct{ ip, key string }{
		{extIP, ""}, {extIP, "kl_wrong"}, {"198.51.100.1", extKey}, {extIP, extKey + "x"},
	} {
		if w := extPost(h, c.ip, c.key, body); w.Code != http.StatusUnauthorized {
			t.Fatalf("%+v: %d", c, w.Code)
		}
	}
	if after, _ := e.c.Sub(ctx, u.ID); !after.ExpiresAt.Equal(before.ExpiresAt) {
		t.Fatal("продление без ключа")
	}
	for range 10 {
		extPost(h, "198.51.100.2", "kl_wrong", body)
	}
	if w := extPost(h, "198.51.100.2", "kl_wrong", body); w.Code != http.StatusTooManyRequests {
		t.Fatalf("после 10 неверных: %d", w.Code)
	}
	if w := extPost(h, extIP, extKey, body); w.Code != http.StatusOK {
		t.Fatalf("сайт с верным ключом после чужих попыток: %d", w.Code)
	}
	e.clock.Add(2 * time.Minute)
	if w := extPost(h, "198.51.100.2", "kl_wrong", body); w.Code != http.StatusUnauthorized {
		t.Fatalf("через 2 минуты: %d", w.Code)
	}
}

// Связь не настроена: никого не пускаем, даже с пустым ключом.
func TestExtGrantHTTPOff(t *testing.T) {
	e := newAppEnv(t)
	h := ExtGrant(ExtGrantDeps{Core: e.c, Now: e.clock.Now})
	if w := extPost(h, extIP, "", `{"tg_id":1,"days":1,"ref":"x"}`); w.Code != http.StatusUnauthorized {
		t.Fatalf("без настройки: %d", w.Code)
	}
}
