package core_test

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// saveFailStore роняет запись подписки выбранного абонента: сбой одной подписки при истечении.
type saveFailStore struct {
	core.Store
	user *int64
}

type saveFailTx struct {
	core.Tx
	user *int64
}

func (t saveFailTx) SaveSub(s core.Subscription) (int64, error) {
	if s.UserID == *t.user {
		return 0, errors.New("запись подписки упала")
	}
	return t.Tx.SaveSub(s)
}

func (s saveFailStore) Tx(ctx context.Context, fn func(core.Tx) error) error {
	return s.Store.Tx(ctx, func(tx core.Tx) error { return fn(saveFailTx{Tx: tx, user: s.user}) })
}

// Ошибка одной подписки не держит истечение остальных: та, что упала, остаётся до следующего прогона,
// админы получают тревогу один раз, а не каждую минуту.
func TestExpireOneFailureDoesNotBlockOthers(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	other := newEnvUser(t, e, 2002)
	for _, id := range []int64{e.user.ID, other} {
		if _, err := e.c.Trial(ctx, id); err != nil {
			t.Fatal(err)
		}
	}
	bad := e.user.ID
	c := core.New(core.Deps{Store: saveFailStore{Store: e.st, user: &bad}, Clock: e.clock, Config: e.cfg, Panel: e.panel,
		Notifier: e.notes, OwnerID: owner})
	e.st.DropTasks()
	e.clock.Add(3 * 24 * time.Hour)

	for range 2 {
		if n, err := c.ExpireDue(ctx); err != nil || n > 1 {
			t.Fatalf("истечение: %d %v", n, err)
		}
	}
	if s, _ := e.c.Sub(ctx, other); s.Status != core.SubExpired {
		t.Fatalf("подписка другого абонента не истекла: %s", s.Status)
	}
	if s, _ := e.c.Sub(ctx, e.user.ID); s.Status != core.SubActive {
		t.Fatalf("упавшая подписка: %s", s.Status)
	}
	alarms := 0
	for _, a := range adminTasks(t, e) {
		if a.Key == "admin.expire_failed" {
			alarms++
			if a.Vars["user_id"] != strconv.FormatInt(e.user.ID, 10) || a.Topic != core.TopicErrors {
				t.Fatalf("тревога: %+v", a)
			}
		}
	}
	if alarms != 1 {
		t.Fatalf("тревог %d, ждали одну", alarms)
	}

	bad = 0
	if n, err := c.ExpireDue(ctx); err != nil || n != 1 {
		t.Fatalf("после сбоя подписка не истекла: %d %v", n, err)
	}
}
