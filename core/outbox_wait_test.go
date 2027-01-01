package core_test

import (
	"context"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

// waitNotifier это Telegram, который на события в группу отвечает «подождите 30 секунд».
type waitNotifier struct {
	*coretest.Notifier
	waits int
}

func (n *waitNotifier) Admin(context.Context, core.AdminTask) error {
	n.waits++
	return &core.RetryAfter{Seconds: 30}
}

// Telegram попросил подождать 30 секунд с событием в группу: задача откладывается ровно на этот срок, а синхронизация
// с панелью и подтверждение входа за ней выполняются в том же проходе.
func TestRetryAfterDefersOnlyThatTask(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	if err := e.c.SetOwnerPassword(ctx, ownerPass); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	notes := &waitNotifier{Notifier: e.notes}
	c := core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: notes, OwnerID: owner})
	if _, err := c.Trial(ctx, e.user.ID); err != nil { // событие «пробный» в группу, за ним синхронизация
		t.Fatal(err)
	}
	if _, err := c.LoginStart(ctx, owner, ownerPass, core.LoginInfo{IP: "203.0.113.5", Agent: "test"}); err != nil {
		t.Fatal(err)
	}
	start := e.clock.Now()
	if _, err := c.ProcessDue(ctx); err != nil {
		t.Fatal(err)
	}
	if notes.waits != 1 || len(e.notes.ToConfirm) != 1 || e.st.Pending(core.KindPanelSync) != 0 {
		t.Fatalf("проход: отказов группы %d, подтверждений %d, синхронизаций в очереди %d", notes.waits, len(e.notes.ToConfirm),
			e.st.Pending(core.KindPanelSync))
	}
	due := func(after time.Duration) int {
		t.Helper()
		tasks, err := e.st.DueTasks(ctx, start.Add(after), 50)
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, task := range tasks {
			if task.Kind == core.KindNotifyAdmin {
				n++
				if task.Attempts != 1 {
					t.Errorf("попыток у отложенной задачи %d", task.Attempts)
				}
			}
		}
		return n
	}
	if n := due(29 * time.Second); n != 0 {
		t.Fatal("событие группы повторится раньше срока, который назвал Telegram")
	}
	if n := due(30 * time.Second); n != 1 {
		t.Fatalf("событие группы не повторится в срок: %d", n)
	}
}
