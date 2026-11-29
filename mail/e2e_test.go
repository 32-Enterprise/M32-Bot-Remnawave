package mail

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

// Почтовый абонент, у которого подписка кончается через 3 дня, получает настоящее письмо: тема, дата окончания,
// ссылка на кабинет для продления и отписка в один клик.
func TestRemindLetterEndToEnd(t *testing.T) {
	srv := newFakeSMTP(t, false, false)
	sender := newSender(srv, SecurityStartTLS)
	clock := coretest.NewClock(time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC))
	st, cfg := coretest.NewStore(), coretest.NewConfig(t)
	c := core.New(core.Deps{Store: st, Clock: clock, Config: cfg, Panel: coretest.NewPanel(), Mailer: sender,
		OwnerID: 1, PublicURL: "https://vpn.example", MailKey: []byte(strings.Repeat("m", 32))})
	ctx := context.Background()
	var uid int64
	err := st.Tx(ctx, func(tx core.Tx) error {
		var err error
		uid, err = tx.CreateUser(core.User{Email: "ivan@example.com", EmailVerifiedAt: clock.Now(), Lang: "ru", RefCode: "r1", CreatedAt: clock.Now()})
		if err != nil {
			return err
		}
		_, err = tx.SaveSub(core.Subscription{UserID: uid, PeriodDays: 30, Status: core.SubActive, ExpiresAt: clock.Now().Add(3*24*time.Hour - time.Hour),
			CreatedAt: clock.Now(), UpdatedAt: clock.Now()})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if n, err := c.RemindDue(ctx); err != nil || n != 1 {
		t.Fatalf("напоминание: %d %v", n, err)
	}
	if _, err := c.ProcessDue(ctx); err != nil {
		t.Fatal(err)
	}
	msgs := srv.messages()
	if len(msgs) != 1 {
		t.Fatalf("писем %d", len(msgs))
	}
	p := parse(t, msgs[0].Data)
	for _, want := range []string{"04.03.2026", "https://vpn.example/app/", "Продлите"} {
		if !strings.Contains(p.text, want) {
			t.Errorf("в письме нет %q:\n%s", want, p.text)
		}
	}
	if lu := p.h.Get("List-Unsubscribe"); !strings.HasPrefix(lu, "<https://vpn.example/app/unsub?t=") || p.h.Get("List-Unsubscribe-Post") != "List-Unsubscribe=One-Click" {
		t.Errorf("нет отписки в один клик: %q", lu)
	}
	if !strings.Contains(p.html, `<a href="https://vpn.example/app/">`) {
		t.Errorf("ссылка на кабинет не ссылка:\n%s", p.html)
	}
}
