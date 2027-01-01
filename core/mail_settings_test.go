package core_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Без шифрования письма и логин уходят открытым текстом, поэтому mail.security=none годится только для сервера на
// этой же машине: none при чужом mail.host и чужой mail.host при none не сохраняются, отказ объясняет почему.
// Несколько настроек разом проверяются по тому, какими станут вместе.
func TestMailNoneNeedsLocalHost(t *testing.T) {
	ctx := context.Background()
	e := newCfgEnv(t)
	set := func(key, v string) {
		t.Helper()
		if err := e.cfg.Set(key, v); err != nil {
			t.Fatal(err)
		}
	}
	refused := func(err error, what string) {
		t.Helper()
		var d interface{ Detail() string }
		if !errors.Is(err, core.ErrBadSetting) || !errors.As(err, &d) || !strings.Contains(d.Detail(), "localhost") {
			t.Fatalf("%s: ждали отказ с пояснением про localhost, получили %v", what, err)
		}
	}
	change := func(key, v string) error {
		_, err := e.c.SetSetting(ctx, core.AsActor(owner), key, v)
		return err
	}

	set("mail.host", "smtp.example.com")
	refused(change("mail.security", "none"), "none при чужом сервере")
	if err := change("mail.security", "tls"); err != nil {
		t.Fatalf("tls при чужом сервере: %v", err)
	}
	for _, host := range []string{"127.0.0.1", "localhost"} {
		set("mail.host", host)
		if err := change("mail.security", "none"); err != nil {
			t.Fatalf("none при %s: %v", host, err)
		}
	}

	set("mail.security", "none")
	refused(change("mail.host", "smtp.example.com"), "чужой сервер при none")
	if err := change("mail.host", "127.0.0.1"); err != nil {
		t.Fatalf("локальный сервер при none: %v", err)
	}
	if _, err := e.c.ResetSetting(ctx, core.AsActor(owner), "mail.host"); err != nil {
		t.Fatalf("сброс адреса сервера при none: %v", err)
	}

	set("mail.security", "starttls")
	_, err := e.c.SetSettings(ctx, core.AsActor(owner), map[string]string{"mail.host": "smtp.example.com", "mail.security": "none"})
	refused(err, "чужой сервер и none разом")
	if _, err := e.c.SetSettings(ctx, core.AsActor(owner), map[string]string{"mail.host": "127.0.0.1", "mail.security": "none"}); err != nil {
		t.Fatalf("локальный сервер и none разом: %v", err)
	}

	// Каждая настройка ждёт своего «Да», и при «Да» проверка повторяется по тому, что уже сохранено.
	set("mail.host", "")
	hostReq, err := e.c.SetSetting(ctx, core.AsActor(owner), "mail.host", "smtp.example.com")
	if err != nil || !hostReq.Pending {
		t.Fatalf("заявка на чужой сервер: %+v, %v", hostReq, err)
	}
	noneReq, err := e.c.SetSetting(ctx, core.AsActor(owner), "mail.security", "none")
	if err != nil || !noneReq.Pending {
		t.Fatalf("заявка на none без сервера: %+v, %v", noneReq, err)
	}
	if err := e.c.AnswerConfirm(ctx, hostReq.ConfirmID, owner, true); err != nil {
		t.Fatalf("«Да» чужому серверу: %v", err)
	}
	refused(e.c.AnswerConfirm(ctx, noneReq.ConfirmID, owner, true), "«Да» на none после чужого сервера")
	if got := e.cfg.String("mail.security"); got != "starttls" {
		t.Fatalf("после отказа mail.security = %q", got)
	}
}
