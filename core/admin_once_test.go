package core_test

import (
	"context"
	"errors"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Повтор запроса из админки с тем же ключом не начисляет второй раз: ни денег, ни дней, ни записи в журнале.
func TestAdminAdjustOnce(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	key := "adjust-key-0000000001"
	for i, wantReplay := range []bool{false, true} {
		_, replayed, err := e.c.AdminAdjustOnce(ctx, core.AsActor(owner), e.user.ID, 5000, "компенсация", key)
		if err != nil || replayed != wantReplay {
			t.Fatalf("запрос %d: повтор %v, ошибка %v", i+1, replayed, err)
		}
	}
	if b := balance(t, e.st, e.user.ID); b != 5000 {
		t.Fatalf("повтор с тем же ключом начислил второй раз: %d", b)
	}
	if n := countAudit(e, "balance.adjust"); n != 1 {
		t.Fatalf("записей в журнале %d, ждали 1", n)
	}
	if _, _, err := e.c.AdminAdjustOnce(ctx, core.AsActor(owner), e.user.ID, 5000, "ещё", "adjust-key-0000000002"); err != nil {
		t.Fatal(err)
	}
	if b := balance(t, e.st, e.user.ID); b != 10000 {
		t.Fatalf("новый ключ это новое начисление: %d", b)
	}
	for _, bad := range []string{"", "short", "ключ-не-латиницей-000000"} {
		if _, _, err := e.c.AdminAdjustOnce(ctx, core.AsActor(owner), e.user.ID, 5000, "x", bad); !errors.Is(err, core.ErrInvalid) {
			t.Fatalf("ключ %q: ждали ErrInvalid, получили %v", bad, err)
		}
	}
}

func TestGrantDaysOnce(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	sub := e.bought(t)
	key := "grant-key-00000000001"
	for i, wantReplay := range []bool{false, true} {
		got, replayed, err := e.c.GrantDaysOnce(ctx, core.AsActor(owner), e.user.ID, 7, key)
		if err != nil || replayed != wantReplay {
			t.Fatalf("запрос %d: повтор %v, ошибка %v", i+1, replayed, err)
		}
		if !got.ExpiresAt.Equal(sub.ExpiresAt.Add(7 * day)) {
			t.Fatalf("запрос %d: срок %v, ждали %v", i+1, got.ExpiresAt, sub.ExpiresAt.Add(7*day))
		}
	}
	if n := countAudit(e, "sub.grant_days"); n != 1 {
		t.Fatalf("записей в журнале %d, ждали 1", n)
	}
	if _, _, err := e.c.GrantDaysOnce(ctx, core.AsActor(owner), e.user.ID, 7, "bad"); !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("плохой ключ: %v", err)
	}
}
