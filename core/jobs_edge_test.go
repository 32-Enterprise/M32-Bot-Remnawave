package core_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Без порогов напоминаний абоненты о скором конце не получают ничего.
func TestRemindOffWithoutMarks(t *testing.T) {
	e := newEnv(t)
	e.bought(t)
	if err := e.cfg.Set("remind.days", ""); err != nil {
		t.Fatal(err)
	}
	e.st.DropTasks()
	e.clock.Add(29 * 24 * time.Hour)
	if n, err := e.c.RemindDue(context.Background()); err != nil || n != 0 {
		t.Fatalf("напоминаний %d (%v), ждали 0", n, err)
	}
	if got := e.st.Pending(core.KindNotifyUser); got != 0 {
		t.Fatalf("в очереди %d уведомлений", got)
	}
}

// Процесс останавливают посреди рассылки: сообщение не считается неудачным, следующий прогон отправляет его.
func TestBroadcastStopsOnShutdown(t *testing.T) {
	e := newBcEnv(t)
	b := e.running(t, 1)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	e.sender.Fail = map[int64]error{10000: context.Canceled}
	if _, err := e.c.RunBroadcast(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("остановка: %v", err)
	}
	e.sender.Fail = nil
	for range 3 {
		e.clock.Add(time.Second)
		if _, err := e.c.RunBroadcast(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	got, err := e.c.BroadcastByID(context.Background(), owner, b.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Failed != 0 || got.Sent != 2 {
		t.Fatalf("после остановки: отправлено %d, неудач %d", got.Sent, got.Failed)
	}
}
