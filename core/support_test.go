package core_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

func TestSupportCard(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	card, err := e.c.SupportCard(ctx, e.user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if card.User.TgID != 1001 || card.Tariff != "" || !card.ExpiresAt.IsZero() {
		t.Fatalf("без подписки: %+v", card)
	}

	sub := e.bought(t)
	card, err = e.c.SupportCard(ctx, e.user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if card.Tariff != "Месяц" || !card.ExpiresAt.Equal(sub.ExpiresAt) || card.User.Balance != e.balance(t) {
		t.Fatalf("с подпиской: %+v", card)
	}
}

func TestSupportLinks(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	if err := e.c.LinkSupport(ctx, -5, 77, e.user.ID); err != nil {
		t.Fatal(err)
	}
	if uid, err := e.c.SupportUser(ctx, core.AsActor(owner), -5, 77); err != nil || uid != e.user.ID {
		t.Fatalf("связь: %d %v", uid, err)
	}
	if _, err := e.c.SupportUser(ctx, core.AsActor(owner), -5, 78); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("нет связи: %v", err)
	}
	e.clock.Add(31 * 24 * time.Hour)
	if _, err := e.c.SupportUser(ctx, core.AsActor(owner), -5, 77); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("связь старше 30 дней работает: %v", err)
	}
	if n, err := e.c.CleanSupport(ctx); err != nil || n != 1 {
		t.Fatalf("очистка: %d %v", n, err)
	}
}

// Ответ абоненту из группы проверяет право support в ядре: помощник без права и посторонний получают
// ErrForbidden, отказ пишется в журнал. Реплай без связи (событие в группе) отказ в журнал не пишет.
func TestSupportUserNeedsPerm(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	if err := e.c.LinkSupport(ctx, -5, 77, e.user.ID); err != nil {
		t.Fatal(err)
	}
	if err := e.st.Tx(ctx, func(tx core.Tx) error {
		return tx.SaveAdmin(core.Admin{TgID: 50, PassHash: "x", Perms: []core.Perm{core.PermUsers}, CreatedAt: e.clock.Now()})
	}); err != nil {
		t.Fatal(err)
	}
	denied := func(tg int64) int {
		n := 0
		for _, a := range e.st.Audit() {
			if a.AdminTg == tg && a.Action == "denied:support.reply" {
				n++
			}
		}
		return n
	}
	cases := []struct {
		name   string
		tg     int64
		msg    int64
		err    error
		denied int
	}{
		{"помощник без права support", 50, 77, core.ErrForbidden, 1},
		{"посторонний", 555, 77, core.ErrForbidden, 1},
		{"помощник без права на событие", 50, 78, core.ErrForbidden, 0},
		{"владелец на событие", owner, 78, core.ErrNotFound, 0},
	}
	for _, c := range cases {
		was := denied(c.tg)
		uid, err := e.c.SupportUser(ctx, core.AsActor(c.tg), -5, c.msg)
		if !errors.Is(err, c.err) || uid != 0 {
			t.Errorf("%s: %d %v, ждали %v", c.name, uid, err, c.err)
		}
		if got := denied(c.tg) - was; got != c.denied {
			t.Errorf("%s: отказов в журнале %d, ждали %d", c.name, got, c.denied)
		}
	}
}
