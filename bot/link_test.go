package bot

import (
	"context"
	"regexp"
	"strings"
	"testing"
)

var lkData = regexp.MustCompile(`lk:(\d+):(yes|no)`)

func TestLinkPromptAndConfirm(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	id := e.emailUser(t, "ivan@example.com")
	st, err := e.c.LinkTgStart(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	e.text(t, userTg, "/start link_"+st.Nonce)
	calls := e.api.take()
	golden(t, "link_prompt", calls)
	m := lkData.FindStringSubmatch(render(calls))
	if m == nil {
		t.Fatalf("в сообщении нет кнопок привязки: %s", render(calls))
	}
	if kind, _ := startArg("link_" + st.Nonce); kind != "link" {
		t.Fatalf("параметр link_ не разобран: %q", kind)
	}
	e.press(t, userTg, 101, "lk:"+m[1]+":yes")
	golden(t, "link_ok", e.api.take())
	u, err := e.c.UserByTg(ctx, userTg)
	if err != nil || u.ID != id || u.Email != "ivan@example.com" {
		t.Fatalf("Telegram не привязан к почтовому аккаунту: %+v %v", u, err)
	}
	// После привязки бот работает с этим аккаунтом.
	e.text(t, userTg, "/start")
	if got := render(e.api.take()); strings.Contains(got, "link_") || got == "" {
		t.Fatalf("меню после привязки: %s", got)
	}
}

func TestLinkNo(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	id := e.emailUser(t, "ivan@example.com")
	st, _ := e.c.LinkTgStart(ctx, id)
	e.text(t, userTg, "/start link_"+st.Nonce)
	m := lkData.FindStringSubmatch(render(e.api.take()))
	e.press(t, userTg, 101, "lk:"+m[1]+":no")
	golden(t, "link_no", e.api.take())
	if _, err := e.c.UserByTg(ctx, userTg); err != nil {
		t.Fatalf("абонент бота пропал: %v", err)
	}
	if u, _ := e.c.User(ctx, id); u.TgID != 0 {
		t.Fatalf("Telegram привязан после «Нет»: %+v", u)
	}
}

// Аккаунт бота с деньгами не сливается: абонент видит отказ сразу при открытии ссылки.
func TestLinkBusyBotAccount(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	u := e.start(t)
	e.topup(t, u.ID, 1000)
	id := e.emailUser(t, "ivan@example.com")
	st, _ := e.c.LinkTgStart(ctx, id)
	e.text(t, userTg, "/start link_"+st.Nonce)
	got := render(e.api.take())
	if !strings.Contains(got, "E6054") || strings.Contains(got, "lk:") {
		t.Fatalf("отказ не показан: %s", got)
	}
}

// Привязку Telegram отменили из кабинета: сообщение об этом приходит в Telegram, который был привязан.
func TestUnlinkNoticeGoesToFormerChat(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	id := e.emailUser(t, "ivan@example.com")
	st, err := e.c.LinkTgStart(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	e.text(t, userTg, "/start link_"+st.Nonce)
	m := lkData.FindStringSubmatch(render(e.api.take()))
	e.press(t, userTg, 101, "lk:"+m[1]+":yes")
	e.sync(t)
	e.api.take()
	if err := e.c.UnlinkTelegram(ctx, id); err != nil {
		t.Fatal(err)
	}
	e.sync(t)
	var got []call
	for _, c := range e.api.take() {
		if c.chat == userTg {
			got = append(got, c)
		}
	}
	if len(got) != 1 || !strings.Contains(got[0].text, "Привязка Telegram отменена") {
		t.Fatalf("сообщение об отмене привязки: %s", render(got))
	}
}

func TestLinkStaleLink(t *testing.T) {
	e := newEnv(t)
	e.text(t, userTg, "/start link_unknownnonce")
	if got := render(e.api.take()); !strings.Contains(got, "E6058") {
		t.Fatalf("устаревшая ссылка: %s", got)
	}
}

func TestLinkButtonsRejectGarbage(t *testing.T) {
	e := newEnv(t)
	e.start(t)
	for _, d := range []string{"lk", "lk:x:yes", "lk:1", "lk:1:maybe", "lk:1:yes:extra"} {
		e.press(t, userTg, 101, d)
		e.api.take()
	}
}

func FuzzStartArgLink(f *testing.F) {
	f.Add("link_abc")
	f.Add("link_" + strings.Repeat("-", 60))
	f.Fuzz(func(t *testing.T, s string) {
		if k, v := startArg(s); k == "link" && (len(v) == 0 || len(s) > 64 || strings.ContainsAny(v, " :;/<>")) {
			t.Fatalf("принято %q", s)
		}
	})
}
