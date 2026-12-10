package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/guard"
)

// serviceIP это адрес своего сервиса владельца, с которого он ходит по ключу чтения.
const serviceIP = "198.51.100.7"

// keyFake это ключ для эталона ответа на создание: настоящий ключ случайный и в эталон не идёт.
const keyFake = "wk_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"

// readKey заводит ключ чтения от владельца через API и «Да» в боте, отдаёт ключ.
func (e *adminEnv) readKey(name, ip string) string {
	e.t.Helper()
	rec := e.post(e.owner, "/api/admin/keys", fmt.Sprintf(`{"name":%q,"ip":%q}`, name, ip))
	var res AdminReadKeyNew
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &res) != nil || !res.Pending {
		e.t.Fatalf("ключ не создан: %d %s", rec.Code, rec.Body)
	}
	e.confirmLast(true)
	return res.Token
}

// bearer шлёт запрос с ключом в заголовке Authorization с адреса ip, без cookie и без заголовков страницы.
func (e *adminEnv) bearer(token, method, target, ip string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(`{}`))
	req.RemoteAddr = ip + ":40000"
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	e.s.ServeHTTP(rec, req)
	return rec
}

func TestAdminReadKeyCreate(t *testing.T) {
	e := newAdminEnv(t)
	rec := e.post(e.owner, "/api/admin/keys", `{"name":"Север","ip":"198.51.100.7"}`)
	var res AdminReadKeyNew
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &res) != nil {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if !strings.HasPrefix(res.Token, "wk_") || len(res.Token) < 35 || !res.Pending || res.ConfirmID == 0 || res.ExpiresAt == nil {
		t.Fatalf("ответ: pending %v, заявка %d, ключ %d знаков", res.Pending, res.ConfirmID, len(res.Token))
	}
	golden(t, "admin_read_key_new", bytes.ReplaceAll(rec.Body.Bytes(), []byte(res.Token), []byte(keyFake)))
	if rec := e.bearer(res.Token, "GET", "/api/admin/overview?period=today", serviceIP); rec.Code != 401 {
		t.Errorf("до «Да»: %d", rec.Code)
	}
	if body := e.get(e.owner, "/api/admin/keys").Body.String(); !strings.Contains(body, `"items":[]`) {
		t.Errorf("ключ в списке до «Да»: %s", body)
	}
	e.confirmLast(true)
	if rec := e.bearer(res.Token, "GET", "/api/admin/overview?period=today", serviceIP); rec.Code != 200 {
		t.Fatalf("после «Да»: %d %s", rec.Code, rec.Body)
	}
	golden(t, "admin_read_keys", e.get(e.owner, "/api/admin/keys").Body.Bytes())
}

func TestAdminReadKeyBadInput(t *testing.T) {
	e := newAdminEnv(t)
	for _, body := range []string{`{"name":"","ip":"198.51.100.7"}`, `{"name":"Север","ip":""}`, `{"name":"Север","ip":"198.51.100.0/24"}`,
		`{"name":"Север","ip":"example.com"}`, `{"name":"` + strings.Repeat("ю", 41) + `","ip":"198.51.100.7"}`} {
		if rec := e.post(e.owner, "/api/admin/keys", body); rec.Code != 400 || errCode(t, rec) != core.ErrInvalid.Code {
			t.Errorf("%s: %d %s", body, rec.Code, rec.Body)
		}
	}
	cookie := e.helper(81, core.PermUsers, core.PermStats)
	for _, rt := range []struct{ method, path string }{{"GET", "/api/admin/keys"}, {"POST", "/api/admin/keys"}, {"POST", "/api/admin/keys/1/off"}} {
		if rec := e.do(cookie, rt.method, rt.path, `{"name":"Север","ip":"198.51.100.7"}`); rec.Code != 403 {
			t.Errorf("помощник %s %s: %d", rt.method, rt.path, rec.Code)
		}
	}
}

// Ключ открывает GET сводки, статистики, абонентов, карточки, платежей, кампаний и рефералов. Ответ тот же,
// что у владельца: поля описаны эталонами admin_overview, admin_users_list, admin_user_card, admin_payments_list,
// admin_referrals.
func TestAdminReadKeyReads(t *testing.T) {
	e := newAdminEnv(t)
	u := e.subscriber(2101, "ivan")
	rec := e.post(e.owner, "/api/admin/campaigns", campaignBody)
	var camp AdminCampaign
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &camp) != nil {
		t.Fatal(rec.Body)
	}
	token := e.readKey("Север", serviceIP)
	same := map[string]bool{"/api/admin/overview?period=7d": true, "/api/admin/users": true, "/api/admin/referrals": true,
		"/api/admin/stats": true, "/api/admin/campaigns": true}
	for _, path := range []string{"/api/admin/overview?period=7d", "/api/admin/stats", "/api/admin/users",
		fmt.Sprintf("/api/admin/users/%d", u.ID), "/api/admin/payments", "/api/admin/campaigns",
		fmt.Sprintf("/api/admin/campaigns/%d/report", camp.ID), "/api/admin/referrals"} {
		rec := e.bearer(token, "GET", path, serviceIP)
		if rec.Code != 200 {
			t.Errorf("%s: %d %s", path, rec.Code, rec.Body)
			continue
		}
		if mine := e.get(e.owner, path); same[path] && mine.Body.String() != rec.Body.String() {
			t.Errorf("%s: ответ ключу не такой, как владельцу:\n%s\n%s", path, rec.Body, mine.Body)
		}
	}
}

// Всё, кроме GET с правом stats или users, ключу закрыто: любой POST, разделы владельца и любого админа.
func TestAdminReadKeyRoutes(t *testing.T) {
	e := newAdminEnv(t)
	token := e.readKey("Север", serviceIP)
	for _, rt := range AdminRoutes() {
		method, path := pathOf(rt.Pattern)
		open := method == "GET" && (rt.Perm == core.PermStats || rt.Perm == core.PermUsers)
		rec := e.bearer(token, method, path, serviceIP)
		switch {
		case !open && rec.Code != 403:
			t.Errorf("%s: ждали 403, получили %d %s", rt.Pattern, rec.Code, rec.Body)
		case open && (rec.Code == 401 || rec.Code == 403):
			t.Errorf("%s: ключ не пустили: %d %s", rt.Pattern, rec.Code, rec.Body)
		}
	}
	if rec := e.bearer(token, "HEAD", "/api/admin/users", serviceIP); rec.Code != 403 {
		t.Errorf("HEAD: %d", rec.Code)
	}
	// Вход в админку лежит вне таблицы прав, а ключ проходит ворота к любому адресу API: вход ключ не открывает
	// ни со своего адреса, ни с чужого.
	for _, path := range []string{"/api/admin/login", "/api/admin/login/poll"} {
		for _, ip := range []string{serviceIP, "203.0.113.50"} {
			if rec := e.bearer(token, "POST", path, ip); rec.Code != 403 {
				t.Errorf("%s с %s: %d %s", path, ip, rec.Code, rec.Body)
			}
		}
	}
}

func TestAdminReadKeyRefusals(t *testing.T) {
	e := newAdminEnv(t)
	token := e.readKey("Север", serviceIP)
	other := e.readKey("Юг", "2001:db8::7")
	const path = "/api/admin/users"
	cases := []struct {
		name string
		req  func() *httptest.ResponseRecorder
		code int
	}{
		{"свой адрес", func() *httptest.ResponseRecorder { return e.bearer(token, "GET", path, serviceIP) }, 200},
		{"IPv6 своего ключа", func() *httptest.ResponseRecorder { return e.bearer(other, "GET", path, "[2001:db8::7]") }, 200},
		{"чужой адрес", func() *httptest.ResponseRecorder { return e.bearer(token, "GET", path, "203.0.113.50") }, 403},
		{"адрес другого ключа", func() *httptest.ResponseRecorder { return e.bearer(other, "GET", path, serviceIP) }, 403},
		{"неизвестный ключ", func() *httptest.ResponseRecorder {
			return e.bearer("wk_"+strings.Repeat("z", 43), "GET", path, serviceIP)
		}, 401},
		{"не Bearer", func() *httptest.ResponseRecorder {
			req := httptest.NewRequest("GET", path, nil)
			req.RemoteAddr = serviceIP + ":40000"
			req.Header.Set("Authorization", "Basic "+token)
			return serve(e, req)
		}, 401},
		{"cookie владельца и Basic от прокси", func() *httptest.ResponseRecorder {
			req := httptest.NewRequest("GET", path, nil)
			req.RemoteAddr = adminIP
			req.Header.Set("Authorization", "Basic "+token)
			req.Header.Set("Cookie", e.owner)
			return serve(e, req)
		}, 200},
		{"cookie владельца и чужой Bearer", func() *httptest.ResponseRecorder {
			req := httptest.NewRequest("GET", path, nil)
			req.RemoteAddr = adminIP
			req.Header.Set("Authorization", "Bearer eyJhbGciOi")
			req.Header.Set("Cookie", e.owner)
			return serve(e, req)
		}, 200},
		{"cookie и ключ сразу", func() *httptest.ResponseRecorder {
			req := httptest.NewRequest("GET", path, nil)
			req.RemoteAddr = serviceIP + ":40000"
			req.Header.Set("Authorization", "Bearer "+token)
			req.Header.Set("Cookie", e.owner)
			return serve(e, req)
		}, 401},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if rec := tc.req(); rec.Code != tc.code {
				t.Errorf("ждали %d, получили %d %s", tc.code, rec.Code, rec.Body)
			}
		})
	}
}

// Владелец отключает ключ сразу, без «Да»: следующий запрос по ключу 401, запись в журнале.
func TestAdminReadKeyDisable(t *testing.T) {
	e := newAdminEnv(t)
	token := e.readKey("Север", serviceIP)
	var list AdminReadKeyList
	if err := json.Unmarshal(e.get(e.owner, "/api/admin/keys").Body.Bytes(), &list); err != nil || len(list.Items) != 1 {
		t.Fatalf("%+v %v", list, err)
	}
	id := list.Items[0].ID
	if rec := e.post(e.owner, fmt.Sprintf("/api/admin/keys/%d/off", id), `{}`); rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if rec := e.bearer(token, "GET", "/api/admin/users", serviceIP); rec.Code != 401 {
		t.Errorf("отключённый ключ: %d", rec.Code)
	}
	if err := json.Unmarshal(e.get(e.owner, "/api/admin/keys").Body.Bytes(), &list); err != nil || !list.Items[0].Disabled {
		t.Errorf("в списке не отключён: %+v %v", list, err)
	}
	if body := e.get(e.owner, "/api/admin/audit?action=read_key.off").Body.String(); !strings.Contains(body, `"target":"read_key:`) {
		t.Errorf("нет записи в журнале: %s", body)
	}
	if rec := e.post(e.owner, "/api/admin/keys/999/off", `{}`); rec.Code != 404 {
		t.Errorf("нет такого ключа: %d", rec.Code)
	}
	if rec := e.post(e.owner, "/api/admin/keys/abc/off", `{}`); rec.Code != 400 {
		t.Errorf("номер не число: %d", rec.Code)
	}
}

// Предел частоты на ключ: 120 запросов в минуту, дальше 429 до конца минуты.
func TestAdminReadKeyRate(t *testing.T) {
	e := newAdminEnv(t)
	token := e.readKey("Север", serviceIP)
	for i := range keyRate {
		if rec := e.bearer(token, "GET", "/api/admin/referrals", serviceIP); rec.Code != 200 {
			t.Fatalf("запрос %d: %d %s", i+1, rec.Code, rec.Body)
		}
	}
	if rec := e.bearer(token, "GET", "/api/admin/referrals", serviceIP); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("сверх предела: %d", rec.Code)
	}
	if rec := e.get(e.owner, "/api/admin/referrals"); rec.Code != 200 {
		t.Errorf("предел ключа задел владельца: %d", rec.Code)
	}
}

// Ворота админки пропускают к API запрос с живым ключом чтения без куки ворот: свой сервис ходит со своего сервера.
// Чужой, отключённый и ещё не подтверждённый ключ, как и ключ к странице админки, ворота не пускают: ответ тот же,
// что у несуществующего адреса. Неверные ключи считаются неверными попытками ворот.
func TestAdminGateReadKey(t *testing.T) {
	g := newGateEnv(t, &guard.Limiter{Max: 3, Window: time.Minute})
	token := g.readKey("Север", serviceIP)
	nothing := g.send("GET", "/nope-"+strings.Repeat("x", 7), serviceIP+":1")
	send := func(token, target, ip string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", target, nil)
		req.RemoteAddr = ip
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		g.mux.ServeHTTP(rec, req)
		return rec
	}
	if rec := send(token, "/api/admin/users", serviceIP+":1"); rec.Code != 200 {
		t.Fatalf("живой ключ: %d %s", rec.Code, rec.Body)
	}
	if rec := send(token, "/api/admin/users", "203.0.113.50:1"); rec.Code != 403 {
		t.Errorf("живой ключ с чужого адреса: %d", rec.Code)
	}
	hidden := func(name string, rec *httptest.ResponseRecorder) {
		t.Helper()
		if rec.Code != nothing.Code || rec.Body.String() != nothing.Body.String() {
			t.Errorf("%s: %d %q, у несуществующего %d", name, rec.Code, rec.Body, nothing.Code)
		}
	}
	hidden("страница админки по ключу", send(token, "/admin/", serviceIP+":1"))
	// Чужой заголовок Authorization (Basic от прокси перед админкой) ворота не трогают: пускает кука, как раньше.
	cookie := gateCookieFrom(t, g.send("GET", "/admin/g/"+g.secret(), adminIP))
	req := httptest.NewRequest("GET", "/api/admin/me", nil)
	req.RemoteAddr = adminIP
	req.Header.Set("Authorization", "Basic dXNlcjpwYXNz")
	req.Header.Set("Cookie", cookie+"; "+g.owner)
	rec := httptest.NewRecorder()
	g.mux.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Errorf("кука ворот и сессия с Basic от прокси: %d %s", rec.Code, rec.Body)
	}
	pending := g.post(g.owner, "/api/admin/keys", `{"name":"Юг","ip":"198.51.100.8"}`)
	var res AdminReadKeyNew
	if err := json.Unmarshal(pending.Body.Bytes(), &res); err != nil {
		t.Fatal(err)
	}
	hidden("ключ до «Да»", send(res.Token, "/api/admin/users", "198.51.100.8:1"))
	hidden("чужой ключ", send("wk_"+strings.Repeat("z", 43), "/api/admin/users", "198.51.100.9:1"))
	hidden("не ключ", send("abc", "/api/admin/users", "198.51.100.10:1"))
	g.confirmLast(true)
	if rec := send(res.Token, "/api/admin/users", "198.51.100.8:1"); rec.Code != 200 {
		t.Errorf("ключ после «Да»: %d", rec.Code)
	}
	// Три неверные попытки с одного адреса: дальше ворота не пускают с него и живой ключ, пока не кончится окно.
	if rec := send(token, "/api/admin/users", "198.51.100.11:1"); rec.Code != 403 {
		t.Fatalf("живой ключ с чужого адреса до перебора: %d", rec.Code)
	}
	for range 3 {
		hidden("перебор", send("wk_"+strings.Repeat("y", 43), "/api/admin/users", "198.51.100.11:1"))
	}
	hidden("после предела", send(token, "/api/admin/users", "198.51.100.11:2"))
}
