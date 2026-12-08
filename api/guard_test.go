package api

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRateLimitPerSession(t *testing.T) {
	now := time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)
	// Сессией считается токен, который узнаёт SessionID. Здесь «знакомы» только aaa и bbb.
	known := func(r *http.Request) string {
		tok, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if tok == "aaa" || tok == "bbb" {
			return tok
		}
		return ""
	}
	s := New(Deps{Text: fakeTexts, Now: func() time.Time { return now }, SessionID: known,
		Log: slog.New(slog.NewTextHandler(io.Discard, nil))})
	s.Handle("GET /api/x", func(w http.ResponseWriter, r *http.Request) (any, error) { return nil, nil })

	call := func(token string) int {
		req := httptest.NewRequest("GET", "/api/x", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		s.ServeHTTP(rec, req)
		return rec.Code
	}
	ok, limited := 0, 0
	for range 50 {
		switch call("aaa") {
		case 200:
			ok++
		case 429:
			limited++
		}
	}
	if ok != 10 || limited != 40 {
		t.Fatalf("прошло %d, отклонено %d, ждали 10 и 40", ok, limited)
	}
	if call("bbb") != 200 {
		t.Errorf("другая сессия не должна страдать от чужого потока")
	}
	now = now.Add(1100 * time.Millisecond)
	if call("aaa") != 200 {
		t.Errorf("после секунды сессия снова принимается")
	}
}

// Мусорные токены не создают себе счётчики: все они делят предел своего IP.
func TestRateLimitJunkTokensShareIP(t *testing.T) {
	s := newTestServer(t)
	s.Handle("GET /api/x", func(w http.ResponseWriter, r *http.Request) (any, error) { return nil, nil })
	limited := 0
	for i := range 50 {
		req := httptest.NewRequest("GET", "/api/x", nil)
		req.RemoteAddr = "203.0.113.5:1"
		req.Header.Set("Authorization", "Bearer junk"+strings.Repeat("x", i))
		rec := httptest.NewRecorder()
		s.ServeHTTP(rec, req)
		if rec.Code == 429 {
			limited++
		}
	}
	if limited != 40 {
		t.Fatalf("отклонено %d из 50, ждали 40: мусорные токены обходят предел", limited)
	}
}

// Адреса одной сети /64 считаются как один.
func TestRateLimitIPv6Folded(t *testing.T) {
	s := newTestServer(t)
	s.Handle("GET /api/x", func(w http.ResponseWriter, r *http.Request) (any, error) { return nil, nil })
	limited := 0
	for i := range 50 {
		req := httptest.NewRequest("GET", "/api/x", nil)
		req.RemoteAddr = "[2001:db8:5:6::" + strings.Repeat("1", 1) + string(rune('a'+i%6)) + "]:1"
		rec := httptest.NewRecorder()
		s.ServeHTTP(rec, req)
		if rec.Code == 429 {
			limited++
		}
	}
	if limited != 40 {
		t.Fatalf("отклонено %d из 50, ждали 40: перебор адресов в /64 обходит предел", limited)
	}
}

func TestRateLimitBody(t *testing.T) {
	s := newTestServer(t)
	s.Handle("GET /api/x", func(w http.ResponseWriter, r *http.Request) (any, error) { return nil, nil })
	var last *httptest.ResponseRecorder
	for range 11 {
		last = do(s, "GET", "/api/x", "")
	}
	if last.Code != 429 || !strings.Contains(last.Body.String(), "E5007") {
		t.Errorf("%d %s", last.Code, last.Body)
	}
}

func TestMutatingWithCookieNeedsHeader(t *testing.T) {
	cases := []struct {
		name   string
		method string
		header map[string]string
		cookie bool
		want   int
	}{
		{"форма с чужого сайта", "POST", map[string]string{"Content-Type": "application/x-www-form-urlencoded"}, true, 403},
		{"json без X-Worker", "POST", map[string]string{"Content-Type": "application/json"}, true, 403},
		{"X-Worker без json", "POST", map[string]string{"X-Worker": "1"}, true, 403},
		{"X-Worker другой", "POST", map[string]string{"X-Worker": "0", "Content-Type": "application/json"}, true, 403},
		{"верный запрос", "POST", map[string]string{"X-Worker": "1", "Content-Type": "application/json"}, true, 200},
		{"json с кодировкой", "POST", map[string]string{"X-Worker": "1", "Content-Type": "application/json; charset=utf-8"}, true, 200},
		{"DELETE без заголовка", "DELETE", nil, true, 403},
		{"токен без заголовка", "POST", map[string]string{"Authorization": "Bearer t"}, false, 200},
		{"токен и cookie без X-Worker", "POST", map[string]string{"Authorization": "Bearer t"}, true, 403},
		{"не Bearer и cookie без X-Worker", "POST", map[string]string{"Authorization": "Basic dDp0"}, true, 403},
		{"токен, cookie и X-Worker", "POST", map[string]string{"Authorization": "Bearer t", "X-Worker": "1", "Content-Type": "application/json"}, true, 200},
		{"без cookie и токена", "POST", nil, false, 200},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := newTestServer(t)
			ran := false
			h := func(w http.ResponseWriter, r *http.Request) (any, error) { ran = true; return nil, nil }
			s.Handle("POST /api/x", h)
			s.Handle("DELETE /api/x", h)
			req := httptest.NewRequest(c.method, "/api/x", nil)
			for k, v := range c.header {
				req.Header.Set(k, v)
			}
			if c.cookie {
				req.AddCookie(&http.Cookie{Name: "worker_session", Value: "t"})
			}
			rec := httptest.NewRecorder()
			s.ServeHTTP(rec, req)
			if rec.Code != c.want {
				t.Fatalf("статус %d, ждали %d", rec.Code, c.want)
			}
			if c.want == 403 && ran {
				t.Errorf("обработчик выполнился, хотя запрос чужой")
			}
		})
	}
}

func TestReadingWithCookieNeedsNoHeader(t *testing.T) {
	s := newTestServer(t)
	s.Handle("GET /api/x", func(w http.ResponseWriter, r *http.Request) (any, error) { return nil, nil })
	req := httptest.NewRequest("GET", "/api/x", nil)
	req.AddCookie(&http.Cookie{Name: "worker_session", Value: "t"})
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Errorf("чтение с cookie: %d", rec.Code)
	}
}

// Запрос не с нашей страницы отклоняется до обработчика и до счётчика частоты: Origin: null (песочница своего
// дизайна) и Sec-Fetch-Site cross-site или same-site. Наша страница шлёт same-origin, адресная строка none,
// бот и старый браузер этих заголовков не шлют.
func TestOnlyFromOwnPage(t *testing.T) {
	cases := []struct {
		name   string
		header map[string]string
		want   int
	}{
		{"песочница своего дизайна", map[string]string{"Origin": "null"}, 403},
		{"песочница с same-origin", map[string]string{"Origin": "null", "Sec-Fetch-Site": "same-origin"}, 403},
		{"чужой сайт", map[string]string{"Sec-Fetch-Site": "cross-site", "Origin": "https://evil.example"}, 403},
		{"соседний поддомен", map[string]string{"Sec-Fetch-Site": "same-site", "Origin": "https://design.bot.example.com"}, 403},
		{"своя страница", map[string]string{"Sec-Fetch-Site": "same-origin", "Origin": "https://bot.example.com"}, 200},
		{"адресная строка", map[string]string{"Sec-Fetch-Site": "none"}, 200},
		{"без заголовков", nil, 200},
	}
	for _, path := range []string{"/api/app/x", "/api/admin/x"} {
		for _, method := range []string{"GET", "POST"} {
			for _, c := range cases {
				t.Run(method+" "+path+" "+c.name, func(t *testing.T) {
					s := newTestServer(t)
					ran := false
					s.Handle(method+" "+path, func(w http.ResponseWriter, r *http.Request) (any, error) {
						ran = true
						var in struct{}
						return nil, Decode(w, r, &in)
					})
					rec := s.fromPage(method, path, c.header)
					if rec.Code != c.want {
						t.Fatalf("статус %d, ждали %d: %s", rec.Code, c.want, rec.Body)
					}
					if c.want == 403 && (ran || !strings.Contains(rec.Body.String(), "E1002")) {
						t.Fatalf("обработчик %v, тело %s", ran, rec.Body)
					}
					if c.want != 403 {
						return
					}
					// Отказы не тратят предел частоты: свой запрос после них проходит.
					for range 30 {
						s.fromPage(method, path, c.header)
					}
					if rec := s.fromPage(method, path, nil); rec.Code != 200 {
						t.Fatalf("после отказов свой запрос: %d %s", rec.Code, rec.Body)
					}
				})
			}
		}
	}
}

// fromPage шлёт запрос, как его шлёт страница кабинета: изменяющий с X-Worker и JSON-телом.
func (s *Server) fromPage(method, path string, header map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader("{}"))
	req.RemoteAddr = "198.51.100.7:1000"
	if method != "GET" {
		req.Header.Set("X-Worker", "1")
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	return rec
}
