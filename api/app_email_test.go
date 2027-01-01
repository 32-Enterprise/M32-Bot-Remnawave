package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// emailOn включает почту и заполняет SMTP: адрес сервера и отправителя.
func emailOn(t *testing.T, e *appEnv) {
	t.Helper()
	for k, v := range map[string]string{"mail.enabled": "true", "mail.host": "smtp.example.com", "mail.from": "no-reply@example.com"} {
		if err := e.cfg.Set(k, v); err != nil {
			t.Fatal(err)
		}
	}
}

// emailCode просит код по HTTP, прогоняет очередь и отдаёт код из письма.
func emailCode(t *testing.T, e *appEnv, addr string) string {
	t.Helper()
	rec := e.req("POST", "/api/app/email/start", `{"email":"`+addr+`","lang":"ru"}`)
	if rec.Code != 200 {
		t.Fatalf("запрос кода: %d %s", rec.Code, rec.Body)
	}
	if _, err := e.c.ProcessDue(t.Context()); err != nil {
		t.Fatal(err)
	}
	msgs := e.mail.Messages()
	if len(msgs) == 0 {
		t.Fatal("письмо не ушло")
	}
	return msgs[len(msgs)-1].Vars["code"]
}

func TestLoginMethods(t *testing.T) {
	e := newAppEnv(t)
	rec := e.req("GET", "/api/app/login/methods", "")
	golden(t, "login_methods_telegram", rec.Body.Bytes())
	emailOn(t, e)
	rec = e.req("GET", "/api/app/login/methods", "")
	golden(t, "login_methods_email", rec.Body.Bytes())
}

func TestEmailLoginOverHTTP(t *testing.T) {
	e := newAppEnv(t)
	emailOn(t, e)
	code := emailCode(t, e, "Ivan@Example.com")
	rec := e.req("POST", "/api/app/email/verify", `{"email":"ivan@example.com","code":"`+code+`"}`)
	if rec.Code != 200 {
		t.Fatalf("вход по коду: %d %s", rec.Code, rec.Body)
	}
	golden(t, "email_verify", rec.Body.Bytes())
	c := cookieNamed(rec, SessionCookie)
	if c == nil || !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteStrictMode || c.MaxAge != 30*24*3600 {
		t.Fatalf("cookie сессии: %+v", c)
	}
	if strings.Contains(rec.Body.String(), c.Value) {
		t.Fatal("токен попал в тело ответа")
	}
	me := e.req("GET", "/api/app/me", "", "Cookie", SessionCookie+"="+c.Value)
	if me.Code != 200 {
		t.Fatalf("кабинет после входа: %d %s", me.Code, me.Body)
	}
}

// Новый аккаунт по почте заводится на языке страницы из запроса.
func TestEmailVerifyPageLang(t *testing.T) {
	e := newAppEnv(t)
	emailOn(t, e)
	code := emailCode(t, e, "anna@example.com")
	rec := e.req("POST", "/api/app/email/verify", `{"email":"anna@example.com","code":"`+code+`","lang":"en"}`)
	if rec.Code != 200 {
		t.Fatalf("вход по коду: %d %s", rec.Code, rec.Body)
	}
	var out TextsResponse
	decode(t, e.req("GET", "/api/app/texts", "", "Cookie", SessionCookie+"="+cookieNamed(rec, SessionCookie).Value), &out)
	if out.Lang != "en" {
		t.Fatalf("язык нового аккаунта %q", out.Lang)
	}
}

// Запрос кода отвечает одинаково для адреса с аккаунтом и без него.
func TestEmailStartSameResponse(t *testing.T) {
	e := newAppEnv(t)
	emailOn(t, e)
	code := emailCode(t, e, "known@example.com")
	if rec := e.req("POST", "/api/app/email/verify", `{"email":"known@example.com","code":"`+code+`"}`); rec.Code != 200 {
		t.Fatal(rec.Body)
	}
	a := e.req("POST", "/api/app/email/start", `{"email":"known@example.com","lang":"ru"}`)
	b := e.req("POST", "/api/app/email/start", `{"email":"unknown@example.com","lang":"ru"}`)
	if a.Code != 200 || b.Code != 200 || a.Body.String() != b.Body.String() {
		t.Fatalf("ответы различаются: %d %q и %d %q", a.Code, a.Body, b.Code, b.Body)
	}
	golden(t, "email_start", a.Body.Bytes())
}

func TestEmailErrors(t *testing.T) {
	e := newAppEnv(t)
	if rec := e.req("POST", "/api/app/email/start", `{"email":"a@example.com","lang":"ru"}`); rec.Code != 503 || !strings.Contains(rec.Body.String(), "E6052") {
		t.Fatalf("почта выключена: %d %s", rec.Code, rec.Body)
	}
	emailOn(t, e)
	rec := e.req("POST", "/api/app/email/start", `{"email":"not an email","lang":"ru"}`)
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "E6050") {
		t.Fatalf("неверный адрес: %d %s", rec.Code, rec.Body)
	}
	golden(t, "error_bad_email", rec.Body.Bytes())
	rec = e.req("POST", "/api/app/email/verify", `{"email":"a@example.com","code":"000000"}`)
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "E6051") || cookieNamed(rec, SessionCookie) != nil {
		t.Fatalf("неверный код: %d %s", rec.Code, rec.Body)
	}
	if rec := e.req("POST", "/api/app/email/start", `{"email":"a@example.com","lang":"ru","extra":1}`); rec.Code != 400 {
		t.Fatalf("неизвестное поле принято: %d", rec.Code)
	}
}

func TestEmailStartRateLimit429(t *testing.T) {
	e := newAppEnv(t)
	emailOn(t, e)
	for range 3 {
		if rec := e.req("POST", "/api/app/email/start", `{"email":"a@example.com","lang":"ru"}`); rec.Code != 200 {
			t.Fatal(rec.Body)
		}
	}
	if rec := e.req("POST", "/api/app/email/start", `{"email":"a@example.com","lang":"ru"}`); rec.Code != 429 {
		t.Fatalf("четвёртый запрос на адрес: %d", rec.Code)
	}
	e.clock.Add(time.Hour + time.Minute)
	if rec := e.req("POST", "/api/app/email/start", `{"email":"a@example.com","lang":"ru"}`); rec.Code != 200 {
		t.Fatalf("через час: %d", rec.Code)
	}
}

// Форма с чужого сайта (text/plain, без X-Worker) не может запросить письмо с кодом, даже без cookie сессии.
func TestEmailEndpointsRejectForeignForm(t *testing.T) {
	e := newAppEnv(t)
	emailOn(t, e)
	for _, path := range []string{"/api/app/email/start", "/api/app/email/verify", "/api/app/login", "/api/app/session/tg"} {
		for _, h := range [][]string{
			{"Content-Type", "text/plain"},
			{"Content-Type", "application/x-www-form-urlencoded"},
			{"X-Worker", ""},
			{"Content-Type", ""},
		} {
			e.clock.Add(time.Second) // не упираться в частоту запросов
			rec := e.req("POST", path, `{"email":"a@example.com","code":"123456","lang":"ru"}`, h...)
			if rec.Code != 403 {
				t.Errorf("%s с заголовками %v: %d, ждали 403", path, h, rec.Code)
			}
		}
	}
	if _, err := e.c.ProcessDue(t.Context()); err != nil {
		t.Fatal(err)
	}
	if len(e.mail.Messages()) != 0 {
		t.Fatal("чужая форма заставила отправить письмо")
	}
}

func TestDecodeRejectsDuplicateKeys(t *testing.T) {
	e := newAppEnv(t)
	emailOn(t, e)
	for _, body := range []string{
		`{"email":"a@example.com","email":"b@example.com","lang":"ru"}`,
		`{"lang":"ru","email":"a@example.com","lang":"en"}`,
	} {
		if rec := e.req("POST", "/api/app/email/start", body); rec.Code != 400 {
			t.Errorf("дубль ключа принят: %d %s", rec.Code, body)
		}
	}
	if rec := e.req("POST", "/api/app/email/start", `{"email":"a@example.com","lang":"ru"}`); rec.Code != 200 {
		t.Fatalf("обычный запрос: %d", rec.Code)
	}
}

func TestBadKeys(t *testing.T) {
	for body, want := range map[string]bool{
		`{"a":1,"b":2}`: false, `{"a":1,"a":2}`: true, `{"a":{"x":1},"b":{"x":2}}`: false, `{"a":{"x":1,"x":2}}`: true,
		`{"a":[{"x":1},{"x":2}]}`: false, `{"a":[1,2],"a":3}`: true, `[]`: false, ``: false, `{"a"`: false,
		`{"A":1}`: true, `{"a":1,"A":2}`: true, `{"tari\u017f":1}`: true, `{"a-b":1}`: true, `{"tariff_id":1}`: false,
	} {
		if got := badKeys([]byte(body)); got != want {
			t.Errorf("%s: %v, ждали %v", body, got, want)
		}
	}
}

// Ошибки входа без сессии приходят на языке страницы: у почты он в запросе, у входа через бота в Accept-Language.
func TestLoginErrorsInPageLanguage(t *testing.T) {
	e := newAppEnv(t)
	emailOn(t, e)
	check := func(name string, rec *httptest.ResponseRecorder, want string) {
		t.Helper()
		var body ErrorBody
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.Text != want {
			t.Errorf("%s: %q (%v), ждали %q", name, body.Text, err, want)
		}
	}
	check("неверный код", e.req("POST", "/api/app/email/verify", `{"email":"a@example.com","code":"000000","lang":"en"}`), "en:err.email_code")
	check("неверный адрес", e.req("POST", "/api/app/email/start", `{"email":"not an email","lang":"en"}`), "en:err.bad_email")
	check("язык не в запросе", e.req("POST", "/api/app/email/start", `{"email":"not an email"}`, "Accept-Language", "en-US,en;q=0.9"), "en:err.bad_email")
	check("без сессии", e.req("GET", "/api/app/me", "", "Accept-Language", "en-US"), "en:err.session_gone")
	check("вход Mini App", e.req("POST", "/api/app/session/tg", `{"init_data":"x"}`, "Accept-Language", "en-US"), "en:err.bad_init_data")
	check("адрес не кабинета", e.req("GET", "/api/admin/me", "", "Accept-Language", "en-US"), "ru:err.not_found")
	for range loginStarts {
		e.req("POST", "/api/app/login", "{}")
	}
	check("11-й запуск входа", e.req("POST", "/api/app/login", "{}", "Accept-Language", "en-US"), "en:err.too_many_tries")
	if err := e.cfg.Set("lang.default", "en"); err != nil {
		t.Fatal(err)
	}
	check("русская страница", e.req("POST", "/api/app/login", "{}", "Accept-Language", "ru-RU"), "ru:err.too_many_tries")
}
