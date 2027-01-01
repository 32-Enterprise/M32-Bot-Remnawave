package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// remindLink доводит напоминание почтовому абоненту и отдаёт ссылку отписки из письма.
func remindLink(t *testing.T, e *appEnv, addr string) string {
	t.Helper()
	emailSession(t, e, addr)
	tr, err := e.c.SaveTariff(t.Context(), e.c.ConsoleActor(), core.Tariff{Name: "Месяц", Active: true, Periods: []core.Period{{Days: 30, Price: 100}}})
	if err != nil {
		t.Fatal(err)
	}
	err = e.db2().Tx(t.Context(), func(tx core.Tx) error {
		u, err := tx.UserByEmail(addr)
		if err != nil {
			return err
		}
		_, err = tx.SaveSub(core.Subscription{UserID: u.ID, TariffID: tr.ID, PeriodDays: 30, Status: core.SubActive, ExpiresAt: e.clock.Now().Add(3*24*time.Hour - time.Hour),
			CreatedAt: e.clock.Now(), UpdatedAt: e.clock.Now()})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.RemindDue(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.ProcessDue(t.Context()); err != nil {
		t.Fatal(err)
	}
	for _, m := range e.mail.Messages() {
		if m.Key == "notify.remind" && m.To == addr {
			return m.Unsubscribe
		}
	}
	t.Fatalf("напоминания нет: %+v", e.mail.Messages())
	return ""
}

func unsubReq(e *appEnv, method, link string, body string) *httptest.ResponseRecorder {
	h := Unsub(UnsubDeps{Core: e.c, Text: func(key, lang string) string { return fakeTexts(key, lang, nil) }})
	target := strings.TrimPrefix(link, "https://w.test")
	r := httptest.NewRequest(method, target, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

func TestUnsubscribePage(t *testing.T) {
	e := newAppEnv(t)
	emailOn(t, e)
	link := remindLink(t, e, "mail@example.com")
	if !strings.HasPrefix(link, "https://w.test/app/unsub?t=") {
		t.Fatalf("ссылка: %q", link)
	}
	get := unsubReq(e, "GET", link, "")
	if get.Code != http.StatusOK || !strings.Contains(get.Body.String(), `method="post"`) {
		t.Fatalf("страница: %d %s", get.Code, get.Body)
	}
	h := get.Header()
	if h.Get("Cache-Control") != "no-store" || h.Get("X-Frame-Options") != "DENY" || !strings.Contains(h.Get("Content-Security-Policy"), "default-src 'none'") {
		t.Fatalf("заголовки страницы: %v", h)
	}
	// GET ничего не меняет: сканер почты не отпишет абонента.
	cookie := emailSession(t, e, "mail@example.com")
	var me MeResponse
	decode(t, e.req("GET", "/api/app/me", "", "Cookie", cookie), &me)
	if me.MailOff {
		t.Fatal("GET отписал абонента")
	}
	// Одним кликом, как делает почтовый клиент (RFC 8058).
	post := unsubReq(e, "POST", link, "List-Unsubscribe=One-Click")
	if post.Code != http.StatusOK || !strings.Contains(post.Body.String(), "app.unsub_done") {
		t.Fatalf("отписка: %d %s", post.Code, post.Body)
	}
	decode(t, e.req("GET", "/api/app/me", "", "Cookie", cookie), &me)
	if !me.MailOff {
		t.Fatal("отписка не записана")
	}
	if again := unsubReq(e, "POST", link, "List-Unsubscribe=One-Click"); again.Code != http.StatusOK {
		t.Fatalf("повтор запроса: %d", again.Code)
	}
}

func TestUnsubscribeBadLink(t *testing.T) {
	e := newAppEnv(t)
	for _, link := range []string{"https://w.test/app/unsub", "https://w.test/app/unsub?t=", "https://w.test/app/unsub?t=abc.def", "https://w.test/app/unsub?t=" + strings.Repeat("A", 500)} {
		for _, method := range []string{"GET", "POST"} {
			rec := unsubReq(e, method, link, "")
			if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "app.unsub_bad") {
				t.Errorf("%s %.40s: %d", method, link, rec.Code)
			}
		}
	}
}

func TestUnsubscribePageEscapes(t *testing.T) {
	e := newAppEnv(t)
	emailOn(t, e)
	link := remindLink(t, e, "mail@example.com")
	// Мусор в ссылке не попадает в страницу как разметка.
	rec := unsubReq(e, "GET", link+`"><script>alert(1)</script>`, "")
	if strings.Contains(rec.Body.String(), "<script>") {
		t.Fatalf("разметка из ссылки на странице: %s", rec.Body)
	}
}
