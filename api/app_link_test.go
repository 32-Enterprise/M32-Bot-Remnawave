package api

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// emailSession входит по почте и отдаёт cookie сессии.
func emailSession(t *testing.T, e *appEnv, addr string) string {
	t.Helper()
	code := emailCode(t, e, addr)
	rec := e.req("POST", "/api/app/email/verify", `{"email":"`+addr+`","code":"`+code+`"}`)
	c := cookieNamed(rec, SessionCookie)
	if rec.Code != 200 || c == nil {
		t.Fatalf("вход по почте: %d %s", rec.Code, rec.Body)
	}
	return SessionCookie + "=" + c.Value
}

func TestLinkEmailOverHTTP(t *testing.T) {
	e := newAppEnv(t)
	emailOn(t, e)
	tok := e.login(901)
	rec := e.as(tok, "POST", "/api/app/link/email/start", `{"email":"Link@Example.com"}`)
	if rec.Code != 200 {
		t.Fatalf("запрос кода привязки: %d %s", rec.Code, rec.Body)
	}
	if _, err := e.c.ProcessDue(t.Context()); err != nil {
		t.Fatal(err)
	}
	msgs := e.mail.Messages()
	if len(msgs) != 1 || msgs[0].Key != "mail.link_code" || msgs[0].To != "link@example.com" {
		t.Fatalf("письмо привязки: %+v", msgs)
	}
	rec = e.as(tok, "POST", "/api/app/link/email/verify", `{"email":"link@example.com","code":"`+msgs[0].Vars["code"]+`"}`)
	if rec.Code != 200 {
		t.Fatalf("привязка: %d %s", rec.Code, rec.Body)
	}
	var me MeResponse
	decode(t, e.as(tok, "GET", "/api/app/me", ""), &me)
	if me.Email != "link@example.com" || !me.HasTelegram || !me.EmailOn {
		t.Fatalf("кабинет после привязки: email=%q tg=%v on=%v", me.Email, me.HasTelegram, me.EmailOn)
	}
}

func TestLinkNeedsSession(t *testing.T) {
	e := newAppEnv(t)
	emailOn(t, e)
	for path, body := range map[string]string{
		"/api/app/link/email/start":  `{"email":"a@example.com"}`,
		"/api/app/link/email/verify": `{"email":"a@example.com","code":"123456"}`,
		"/api/app/link/tg":           `{}`,
	} {
		if rec := e.req("POST", path, body); rec.Code != 401 {
			t.Errorf("%s без сессии: %d", path, rec.Code)
		}
	}
	if len(e.mail.Messages()) != 0 {
		t.Fatal("без сессии ушло письмо")
	}
}

func TestLinkEmailErrorsOverHTTP(t *testing.T) {
	e := newAppEnv(t)
	emailOn(t, e)
	tok := e.login(901)
	rec := e.as(tok, "POST", "/api/app/link/email/verify", `{"email":"a@example.com","code":"000000"}`)
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "E6051") {
		t.Fatalf("неверный код привязки: %d %s", rec.Code, rec.Body)
	}
	other := emailSession(t, e, "mail@example.com")
	rec = e.req("POST", "/api/app/link/email/start", `{"email":"x@example.com"}`, "Cookie", other, "X-Worker", "1")
	if rec.Code != 409 || !strings.Contains(rec.Body.String(), "E6056") {
		t.Fatalf("у аккаунта уже есть почта: %d %s", rec.Code, rec.Body)
	}
}

func TestLinkTelegramOverHTTP(t *testing.T) {
	e := newAppEnv(t)
	emailOn(t, e)
	cookie := emailSession(t, e, "mail@example.com")
	golden(t, "me_email_only", e.req("GET", "/api/app/me", "", "Cookie", cookie).Body.Bytes())
	rec := e.req("POST", "/api/app/link/tg", "{}", "Cookie", cookie, "X-Worker", "1")
	if rec.Code != 200 {
		t.Fatalf("ссылка привязки: %d %s", rec.Code, rec.Body)
	}
	var out LinkTgResponse
	decode(t, rec, &out)
	nonce, ok := strings.CutPrefix(out.Link, "https://t.me/worker_bot?start=link_")
	if !ok || nonce == "" {
		t.Fatalf("ссылка: %q", out.Link)
	}
	raw, _ := json.Marshal(LinkTgResponse{Link: "https://t.me/worker_bot?start=link_NONCE", ExpiresAt: out.ExpiresAt})
	golden(t, "link_tg", raw)
	// Ссылка работает в боте, и после «Да, это я» аккаунт получает Telegram.
	p, err := e.c.LinkTgOpen(t.Context(), nonce, 5005)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.LinkTgConfirm(t.Context(), p.ID, 5005, "x"); err != nil {
		t.Fatal(err)
	}
	var me MeResponse
	decode(t, e.req("GET", "/api/app/me", "", "Cookie", cookie), &me)
	if !me.HasTelegram || me.Email != "mail@example.com" || me.UnlinkUntil == nil {
		t.Fatalf("кабинет после привязки: %+v", me)
	}
	// Привязку можно отменить в течение десяти минут, потом нельзя.
	golden(t, "me_tg_just_linked", e.req("GET", "/api/app/me", "", "Cookie", cookie).Body.Bytes())
	e.clock.Add(11 * time.Minute)
	if rec := e.req("POST", "/api/app/link/tg/undo", "{}", "Cookie", cookie); rec.Code != 409 || !strings.Contains(rec.Body.String(), "E6059") {
		t.Fatalf("отмена после срока: %d %s", rec.Code, rec.Body)
	}
	// Второй раз ссылку выдать нельзя: Telegram уже есть.
	if rec := e.req("POST", "/api/app/link/tg", "{}", "Cookie", cookie, "X-Worker", "1"); rec.Code != 409 || !strings.Contains(rec.Body.String(), "E6057") {
		t.Fatalf("повторная ссылка: %d %s", rec.Code, rec.Body)
	}
}

func TestMailPreferencesOverHTTP(t *testing.T) {
	e := newAppEnv(t)
	emailOn(t, e)
	cookie := emailSession(t, e, "mail@example.com")
	post := func(path, body string) int {
		return e.req("POST", path, body, "Cookie", cookie, "X-Worker", "1").Code
	}
	var me MeResponse
	get := func() MeResponse {
		decode(t, e.req("GET", "/api/app/me", "", "Cookie", cookie), &me)
		return me
	}
	if post("/api/app/mail/subscription", `{"on":false}`) != 200 || !get().MailOff {
		t.Fatalf("отписка не записана: %+v", me)
	}
	if post("/api/app/mail/subscription", `{"on":true}`) != 200 || get().MailOff {
		t.Fatalf("возврат не записан: %+v", me)
	}
	if post("/api/app/notify/mail", `{"on":true}`) != 200 || !get().NotifyMail {
		t.Fatalf("выбор писем не записан: %+v", me)
	}
	for _, body := range []string{`{}`, `{"on":"yes"}`, `{"on":null}`} {
		if c := post("/api/app/notify/mail", body); c != 400 {
			t.Errorf("тело %s принято: %d", body, c)
		}
	}
	// Без почты письма включить нельзя.
	tok := e.login(902)
	if rec := e.as(tok, "POST", "/api/app/notify/mail", `{"on":true}`); rec.Code != 400 {
		t.Fatalf("письма без почты: %d %s", rec.Code, rec.Body)
	}
}

func TestUnlinkTelegramOverHTTP(t *testing.T) {
	e := newAppEnv(t)
	emailOn(t, e)
	cookie := emailSession(t, e, "mail@example.com")
	var out LinkTgResponse
	decode(t, e.req("POST", "/api/app/link/tg", "{}", "Cookie", cookie), &out)
	nonce := strings.TrimPrefix(out.Link, "https://t.me/worker_bot?start=link_")
	p, err := e.c.LinkTgOpen(t.Context(), nonce, 5005)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.LinkTgConfirm(t.Context(), p.ID, 5005, "tgname"); err != nil {
		t.Fatal(err)
	}
	var me MeResponse
	decode(t, e.req("GET", "/api/app/me", "", "Cookie", cookie), &me)
	if me.TelegramName != "tgname" || me.UnlinkUntil == nil {
		t.Fatalf("кабинет не показывает привязанный Telegram: %+v", me)
	}
	if rec := e.req("POST", "/api/app/link/tg/undo", "{}", "Cookie", cookie); rec.Code != 200 {
		t.Fatalf("отмена: %d %s", rec.Code, rec.Body)
	}
	decode(t, e.req("GET", "/api/app/me", "", "Cookie", cookie), &me)
	if me.HasTelegram || me.UnlinkUntil != nil {
		t.Fatalf("после отмены: %+v", me)
	}
}
