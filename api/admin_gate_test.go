package api

import (
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/guard"
)

// gateEnv это админка за воротами так, как её подключает cmd/worker: страница, API и адрес /admin без косой черты.
type gateEnv struct {
	*adminEnv
	mux *http.ServeMux
}

func newGateEnv(t *testing.T, wrong *guard.Limiter) *gateEnv {
	t.Helper()
	e := newAdminEnv(t)
	if err := e.c.EnsureAdminGate(contextBG); err != nil {
		t.Fatal(err)
	}
	gate := AdminGate(e.c, wrong)
	page := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("admin page")) })
	mux := http.NewServeMux()
	mux.Handle("/api/admin/", gate(e.s))
	mux.Handle("/admin/", gate(page))
	mux.Handle("/admin", gate(page))
	return &gateEnv{adminEnv: e, mux: mux}
}

func (g *gateEnv) send(method, target, ip string, cookies ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader("{}"))
	req.RemoteAddr = ip
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Worker", "1")
	if len(cookies) > 0 {
		req.Header.Set("Cookie", strings.Join(cookies, "; "))
	}
	rec := httptest.NewRecorder()
	g.mux.ServeHTTP(rec, req)
	return rec
}

// secret отдаёт текущий секрет из ссылки ворот.
func (g *gateEnv) secret() string {
	g.t.Helper()
	link, err := g.c.AdminGateLink(contextBG, g.c.ConsoleActor())
	if err != nil {
		g.t.Fatal(err)
	}
	_, s, ok := strings.Cut(link.URL, "/admin/g/")
	if !ok {
		g.t.Fatalf("в ссылке ворот нет /admin/g/, ворота включены: %v", link.On)
	}
	return s
}

// gateCookieFrom достаёт куку ворот из ответа и проверяет её флаги. Куки ставятся по порядку, действует последняя.
// Значение куки и ссылку ворот тест не печатает даже при падении: это пропуск в админку.
func gateCookieFrom(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	cookies := rec.Result().Cookies()
	for i := len(cookies) - 1; i >= 0; i-- {
		c := cookies[i]
		if c.Name != GateCookie {
			continue
		}
		if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteStrictMode || c.Path != "/" ||
			c.MaxAge != int(30*24*time.Hour/time.Second) || c.Value == "" {
			t.Fatalf("кука ворот: HttpOnly %v, Secure %v, SameSite %v, путь %q, срок %d, пустая %v",
				c.HttpOnly, c.Secure, c.SameSite, c.Path, c.MaxAge, c.Value == "")
		}
		return c.Name + "=" + c.Value
	}
	t.Fatalf("кука ворот не поставлена: %d", rec.Code)
	return ""
}

// noGateCookie проверяет, что ответ не ставит куку ворот.
func noGateCookie(t *testing.T, what string, rec *httptest.ResponseRecorder) {
	t.Helper()
	for _, c := range rec.Result().Cookies() {
		if c.Name == GateCookie {
			t.Errorf("%s поставил куку ворот", what)
		}
	}
}

// enteredGate проверяет ответ на ссылку ворот: страница без кэша, которая сама переходит на /admin/, а не редирект.
// После редиректа браузер считает переход из Telegram чужим и не шлёт куку SameSite=Strict, переход со своей
// страницы для него свой.
func enteredGate(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	h := rec.Header()
	if rec.Code != 200 || h.Get("Location") != "" || h.Get("Cache-Control") != "no-store" ||
		h.Get("Referrer-Policy") != "no-referrer" || !strings.HasPrefix(h.Get("Content-Type"), "text/html") {
		t.Fatalf("ссылка ворот: %d, Location %q, Cache-Control %q, Referrer-Policy %q, Content-Type %q", rec.Code,
			h.Get("Location"), h.Get("Cache-Control"), h.Get("Referrer-Policy"), h.Get("Content-Type"))
	}
	body := rec.Body.String()
	if !strings.Contains(body, `<meta http-equiv="refresh" content="0;url=/admin/">`) || !strings.Contains(body, `href="/admin/"`) {
		t.Fatalf("страница ворот не ведёт на /admin/: %q", body)
	}
}

// Без куки ворот страница, адрес без косой черты и API админки отвечают так же, как несуществующий адрес: тот же
// код, тело и заголовки. Ссылка ставит куку и ведёт на вход, с кукой страница и API работают как раньше.
func TestAdminGateHidesAdmin(t *testing.T) {
	g := newGateEnv(t, &guard.Limiter{Max: 5, Window: time.Minute})
	nothing := g.send("GET", "/nope-"+strings.Repeat("x", 7), adminIP)
	for _, c := range []struct{ method, path string }{
		{"GET", "/admin/"}, {"GET", "/admin"}, {"GET", "/admin/settings"}, {"GET", "/api/admin/me"},
		{"POST", "/api/admin/login"}, {"GET", "/api/admin/nope"},
	} {
		rec := g.send(c.method, c.path, adminIP, g.owner)
		if rec.Code != nothing.Code || rec.Body.String() != nothing.Body.String() || !maps.EqualFunc(rec.Header(), nothing.Header(), slices.Equal) {
			t.Errorf("%s %s без куки ворот: %d %v %q, у несуществующего %d %v %q", c.method, c.path,
				rec.Code, rec.Header(), rec.Body, nothing.Code, nothing.Header(), nothing.Body)
		}
	}

	rec := g.send("GET", "/admin/g/"+g.secret(), adminIP)
	enteredGate(t, rec)
	gate := gateCookieFrom(t, rec)
	if rec := g.send("GET", "/admin/", adminIP, gate); rec.Code != 200 || rec.Body.String() != "admin page" {
		t.Errorf("страница с кукой: %d %q", rec.Code, rec.Body)
	}
	if rec := g.send("GET", "/api/admin/me", adminIP, gate); rec.Code != 401 {
		t.Errorf("API с кукой ворот без сессии: %d", rec.Code)
	}
	if rec := g.send("GET", "/api/admin/me", adminIP, gate, g.owner); rec.Code != 200 {
		t.Errorf("API с кукой ворот и сессией: %d %s", rec.Code, rec.Body)
	}
	if rec := g.send("POST", "/admin/g/"+g.secret(), adminIP); rec.Code != 404 {
		t.Errorf("ссылка не методом GET: %d", rec.Code)
	}
}

// Неверные попытки ограничиваются по адресу: после предела не проходит и верная ссылка, другой адрес проходит.
// Слишком длинный секрет до ядра не доходит и тоже считается неверной попыткой.
func TestAdminGateLimitsWrongTries(t *testing.T) {
	g := newGateEnv(t, &guard.Limiter{Max: 3, Window: time.Minute})
	const scanner = "198.51.100.7:1000"
	for _, s := range []string{"wrong", "", strings.Repeat("a", 4096)} {
		if rec := g.send("GET", "/admin/g/"+s, scanner); rec.Code != 404 || len(rec.Result().Cookies()) != 0 {
			t.Fatalf("неверный секрет %.10q: %d", s, rec.Code)
		}
	}
	if rec := g.send("GET", "/admin/g/"+g.secret(), scanner); rec.Code != 404 {
		t.Fatalf("после предела верная ссылка: %d", rec.Code)
	}
	enteredGate(t, g.send("GET", "/admin/g/"+g.secret(), adminIP))
}

// Смена секрета в админке: только владелец, ответ несёт новую ссылку и ставит новую куку, старые куки не пускают.
func TestAdminGateRotate(t *testing.T) {
	g := newGateEnv(t, &guard.Limiter{Max: 5, Window: time.Minute})
	old := gateCookieFrom(t, g.send("GET", "/admin/g/"+g.secret(), adminIP))
	rec := g.send("POST", "/api/admin/gate/rotate", adminIP, old, g.owner)
	if rec.Code != 200 {
		t.Fatalf("смена: %d %s", rec.Code, rec.Body)
	}
	fresh := gateCookieFrom(t, rec)
	if !strings.Contains(rec.Body.String(), `"url":"/admin/g/`+g.secret()+`"`) || !strings.Contains(rec.Body.String(), `"on":true`) {
		t.Fatalf("ответ смены: %s", rec.Body)
	}
	if rec := g.send("GET", "/admin/", adminIP, old); rec.Code != 404 {
		t.Errorf("старая кука после смены: %d", rec.Code)
	}
	if rec := g.send("GET", "/api/admin/me", adminIP, fresh, g.owner); rec.Code != 200 {
		t.Errorf("новая кука: %d", rec.Code)
	}
	if err := g.c.AdminGateOff(contextBG); err != nil {
		t.Fatal(err)
	}
	if rec := g.send("GET", "/admin/", adminIP); rec.Code != 200 {
		t.Errorf("выключенные ворота: %d", rec.Code)
	}
	rec = g.send("GET", "/admin/g/old-link", adminIP)
	enteredGate(t, rec)
	noGateCookie(t, "ссылка при выключенных воротах", rec)
}

// Годная кука продлевается на каждом запросе к админке: 30 дней считаются от последней работы, админка не закрывается
// посреди работы. Без куки и с чужой кукой ответ куку не ставит.
func TestAdminGateSlidingCookie(t *testing.T) {
	g := newGateEnv(t, &guard.Limiter{Max: 5, Window: time.Minute})
	gate := gateCookieFrom(t, g.send("GET", "/admin/g/"+g.secret(), adminIP))
	for _, c := range []struct{ method, path string }{{"GET", "/admin/"}, {"GET", "/admin"}, {"GET", "/api/admin/me"}} {
		rec := g.send(c.method, c.path, adminIP, gate, g.owner)
		if rec.Code == 404 {
			t.Fatalf("%s %s с кукой ворот: 404", c.method, c.path)
		}
		if gateCookieFrom(t, rec) != gate {
			t.Errorf("%s %s продлил куку другим значением", c.method, c.path)
		}
	}
	noGateCookie(t, "запрос без куки", g.send("GET", "/admin/", adminIP))
	noGateCookie(t, "запрос с чужой кукой", g.send("GET", "/admin/", adminIP, GateCookie+"=forged"))
}

// Секрет сменили, пока шёл другой запрос со старой кукой (опрос плашки «Да» во время «Сменить ссылку»): его ответ
// не продлевает старую куку и не перетирает новую, которую поставил ответ смены. Свою куку обработчика обёртка
// тоже не трогает.
func TestAdminGateRenewAfterRotate(t *testing.T) {
	g := newGateEnv(t, &guard.Limiter{Max: 5, Window: time.Minute})
	old := gateCookieFrom(t, g.send("GET", "/admin/g/"+g.secret(), adminIP))
	gate := AdminGate(g.c, &guard.Limiter{Max: 5, Window: time.Minute})
	slow := gate(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := g.c.RotateAdminGate(r.Context(), g.c.ConsoleActor()); err != nil {
			t.Error(err)
		}
		_, _ = w.Write([]byte("{}"))
	}))
	req := httptest.NewRequest("GET", "/api/admin/confirms", nil)
	req.Header.Set("Cookie", old)
	rec := httptest.NewRecorder()
	slow.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("запрос до смены: %d", rec.Code)
	}
	noGateCookie(t, "ответ, начатый до смены секрета", rec)

	fresh := gateCookieFrom(t, g.send("GET", "/admin/g/"+g.secret(), adminIP))
	own := gate(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		setGateCookie(w, "own")
		_, _ = w.Write([]byte("{}"))
	}))
	req = httptest.NewRequest("GET", "/api/admin/gate/rotate", nil)
	req.Header.Set("Cookie", fresh)
	rec = httptest.NewRecorder()
	own.ServeHTTP(rec, req)
	n := 0
	for _, c := range rec.Result().Cookies() {
		if c.Name == GateCookie {
			n++
			if c.Value != "own" {
				t.Error("обёртка перетёрла куку обработчика")
			}
		}
	}
	if n != 1 {
		t.Errorf("кук ворот в ответе %d, ждали одну", n)
	}
}
