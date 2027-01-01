package bot

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/tg"
)

func TestBroadcastSend(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	if err := e.b.Send(ctx, 777, "<b>Привет</b>", "Открыть", "https://example.com"); err != nil {
		t.Fatal(err)
	}
	got := e.api.take()
	if len(got) != 1 || got[0].chat != 777 || !got[0].rich || got[0].text != "## Привет" ||
		got[0].markup == nil || got[0].markup.InlineKeyboard[0][0].URL != "https://example.com" {
		t.Fatalf("ушло: %+v", got)
	}
	if err := e.b.Send(ctx, 777, "без кнопки", "", ""); err != nil {
		t.Fatal(err)
	}
	if got = e.api.take(); got[0].markup != nil {
		t.Errorf("кнопка без просьбы: %+v", got[0].markup)
	}

	cases := []struct {
		name string
		err  error
		want func(error) bool
	}{
		{"заблокировал бота", &tg.Error{Code: 403, Description: "Forbidden: bot was blocked by the user"},
			func(err error) bool { return errors.Is(err, core.ErrRecipientGone) }},
		{"удалил аккаунт", &tg.Error{Code: 403, Description: "Forbidden: user is deactivated"},
			func(err error) bool { return errors.Is(err, core.ErrRecipientGone) }},
		{"разметка отвергнута", &tg.Error{Code: 400, Description: "Bad Request: can't parse entities: Unsupported start tag"},
			func(err error) bool { return errors.Is(err, core.ErrMarkupRejected) }},
		{"429", &tg.Error{Code: 429, Description: "Too Many Requests", RetryAfter: 9},
			func(err error) bool { var r *core.RetryAfter; return errors.As(err, &r) && r.Seconds == 9 }},
		{"прочее", &tg.Error{Code: 400, Description: "Bad Request: chat not found"},
			func(err error) bool { return err != nil && !errors.Is(err, core.ErrRecipientGone) }},
	}
	for _, c := range cases {
		e.api.sendErr = c.err
		if err := e.b.Send(ctx, 777, "x", "", ""); !c.want(err) {
			t.Errorf("%s: %v", c.name, err)
		}
	}
}

// Сбой связи с Telegram не вина абонента: рассылка ждёт и повторяет ему же. Ответ 5xx повторяется ограниченно:
// Telegram отвечает так и об одном чате.
func TestBroadcastSendOutageIsRetry(t *testing.T) {
	var code int
	var body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(code)
		_, _ = w.Write([]byte(body))
	}))
	e := newEnv(t)
	e.b.api = &tg.Client{Token: "1:x", BaseURL: srv.URL, HTTP: srv.Client()}
	send := func(name string, limited bool) {
		t.Helper()
		var wait *core.RetryAfter
		if err := e.b.Send(context.Background(), 777, "x", "", ""); !errors.As(err, &wait) || wait.Seconds <= 0 || limited != (wait.Tries > 0) {
			t.Errorf("%s: ждали повтор позже, получили %v", name, err)
		}
	}
	code, body = 502, "<html>Bad Gateway</html>"
	send("502", true)
	code, body = 500, `{"ok":false,"error_code":500,"description":"Internal Server Error"}`
	send("500", true)
	code, body = 401, `{"ok":false,"error_code":401,"description":"Unauthorized"}`
	send("401", false)
	code, body = 404, `{"ok":false,"error_code":404,"description":"Not Found"}`
	send("404 на токен", false)
	srv.Close()
	e.b.api = &tg.Client{Token: "1:x", BaseURL: srv.URL, HTTP: &http.Client{Transport: &http.Transport{}}}
	send("нет соединения", false)
}
