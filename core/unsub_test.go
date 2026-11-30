package core_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

// remindToken доводит письмо-напоминание и отдаёт токен из ссылки отписки.
func remindToken(t *testing.T, e *emailEnv) string {
	t.Helper()
	ctx := context.Background()
	e.buy30(t, e.u.ID)
	e.clock.Add(27 * 24 * time.Hour)
	if _, err := e.c.RemindDue(ctx); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	m, ok := e.msg("notify.remind")
	if !ok {
		t.Fatalf("напоминания нет: %v", e.mailKeys())
	}
	tok, ok := strings.CutPrefix(m.Unsubscribe, "https://vpn.example/app/unsub?t=")
	if !ok || tok == "" {
		t.Fatalf("ссылка отписки в письме: %q", m.Unsubscribe)
	}
	return tok
}

func TestUnsubscribeLinkWorks(t *testing.T) {
	e := newEmailEnv(t)
	e.withURL()
	ctx := context.Background()
	tok := remindToken(t, e)
	lang, err := e.c.UnsubscribeLang(ctx, tok)
	if err != nil || lang != "ru" {
		t.Fatalf("проверка ссылки: %q %v", lang, err)
	}
	if u, _ := e.st.User(ctx, e.u.ID); u.MailOff {
		t.Fatal("ссылка отписала от одной проверки: сканер почты отписал бы всех")
	}
	if _, err := e.c.Unsubscribe(ctx, tok); err != nil {
		t.Fatal(err)
	}
	if u, _ := e.st.User(ctx, e.u.ID); !u.MailOff {
		t.Fatal("отписка не записана")
	}
}

// Ссылка одноразовая: после возврата в рассылку старая ссылка снова не отписывает.
func TestUnsubscribeLinkOneShot(t *testing.T) {
	e := newEmailEnv(t)
	e.withURL()
	ctx := context.Background()
	tok := remindToken(t, e)
	if _, err := e.c.Unsubscribe(ctx, tok); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.Unsubscribe(ctx, tok); err != nil {
		t.Fatalf("повтор того же запроса должен быть безобиден: %v", err)
	}
	if err := e.c.SetMailSubscription(ctx, e.u.ID, true); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.Unsubscribe(ctx, tok); err != nil {
		t.Fatal(err)
	}
	if u, _ := e.st.User(ctx, e.u.ID); u.MailOff {
		t.Fatal("использованная ссылка отписала снова")
	}
}

func TestUnsubscribeLinkRejectsForgery(t *testing.T) {
	e := newEmailEnv(t)
	e.withURL()
	ctx := context.Background()
	tok := remindToken(t, e)
	other := e.newUser(t, 9001, "other@example.com")
	enc, sig, _ := strings.Cut(tok, ".")
	bad := []string{
		"", "x", ".", enc, enc + ".", "." + sig, enc + "." + strings.ToUpper(sig), tok + "x", tok[:len(tok)-1],
		strings.Repeat("a", 400), enc + "." + sig + "." + sig,
	}
	for _, b := range bad {
		if _, err := e.c.Unsubscribe(ctx, b); !errors.Is(err, core.ErrInvalid) {
			t.Errorf("подделка %.30q принята: %v", b, err)
		}
	}
	// Подпись, снятая с чужого письма, к другому абоненту не подходит.
	other2 := core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, Mailer: e.mail,
		OwnerID: owner, PublicURL: "https://vpn.example", MailKey: []byte("совсем другой ключ сервера 123456")})
	if _, err := other2.Unsubscribe(ctx, tok); !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("ссылка с другим ключом принята: %v", err)
	}
	if u, _ := e.st.User(ctx, other.ID); u.MailOff {
		t.Fatal("чужой абонент отписан")
	}
}

func TestUnsubscribeLinkExpires(t *testing.T) {
	e := newEmailEnv(t)
	e.withURL()
	tok := remindToken(t, e)
	e.clock.Add(401 * 24 * time.Hour)
	if _, err := e.c.Unsubscribe(context.Background(), tok); !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("просроченная ссылка: %v", err)
	}
}

func TestServiceMailHasNoUnsubscribe(t *testing.T) {
	e := newEmailEnv(t)
	e.withURL()
	mailOn(t, e)
	e.buy30(t, e.u.ID)
	e.codeFor(t, "ivan@example.com", web)
	for _, m := range e.mail.Messages() {
		if core.IsServiceMail(m.Key) && m.Unsubscribe != "" {
			t.Errorf("у служебного письма %s есть отписка", m.Key)
		}
	}
	if len(e.mail.Messages()) < 2 {
		t.Fatalf("писем мало: %v", e.mailKeys())
	}
}

func TestNoUnsubscribeWithoutPublicURL(t *testing.T) {
	e := newEmailEnv(t)
	ctx := context.Background()
	e.buy30(t, e.u.ID)
	e.clock.Add(27 * 24 * time.Hour)
	if _, err := e.c.RemindDue(ctx); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	if m, ok := e.msg("notify.remind"); !ok || m.Unsubscribe != "" {
		t.Fatalf("без публичного адреса ссылки быть не должно: %+v", m)
	}
}

func FuzzParseUnsubToken(f *testing.F) {
	st := coretest.NewStore() // разбор ссылки базу не читает
	c := core.New(core.Deps{Store: st, Clock: coretest.NewClock(t0), Config: nil, MailKey: []byte("fuzz key for the unsubscribe link")})
	for _, s := range []string{"", ".", "a.b", "MToxOnh4.AAAA", strings.Repeat("A", 300), "%%%.%%%", "MTox.Og"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		id, nonce, _, err := c.ParseUnsubToken(s)
		if err != nil {
			if !errors.Is(err, core.ErrInvalid) {
				t.Fatalf("ошибка не ErrInvalid: %v", err)
			}
			return
		}
		// Случайная строка не может иметь верную подпись: принятое значит, что подпись сошлась.
		t.Fatalf("подделка принята: %q -> %d %s", s, id, nonce)
	})
}

// Ссылка привязана к адресу: после смены почты и тем более у другого абонента с тем же номером она не действует.
func TestUnsubscribeLinkBoundToEmail(t *testing.T) {
	e := newEmailEnv(t)
	e.withURL()
	ctx := context.Background()
	tok := remindToken(t, e)
	err := e.st.Tx(ctx, func(tx core.Tx) error { return tx.SetUserEmail(e.u.ID, "new@example.com", t0) })
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.Unsubscribe(ctx, tok); !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("ссылка со старой почтой подошла: %v", err)
	}
	if u, _ := e.st.User(ctx, e.u.ID); u.MailOff {
		t.Fatal("абонент отписан чужой ссылкой")
	}
}
