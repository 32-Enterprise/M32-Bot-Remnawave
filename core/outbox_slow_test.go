package core_test

import (
	"context"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

// hangPanel это панель, которая не отказывает сразу, а висит до тайм-аута клиента: синхронизация и чтение двигают
// часы на wait и отдают ошибку. during зовётся на середине каждого вызова, пока панель ещё висит.
type hangPanel struct {
	*coretest.Panel
	clock  *coretest.Clock
	wait   time.Duration
	calls  int
	during func(call int)
}

func (p *hangPanel) hang() error {
	p.calls++
	p.clock.Add(p.wait / 2)
	if p.during != nil {
		p.during(p.calls)
	}
	p.clock.Add(p.wait - p.wait/2)
	return coretest.ErrPanelDown
}

func (p *hangPanel) Sync(context.Context, core.PanelUser) (core.PanelResult, error) {
	return core.PanelResult{}, p.hang()
}

func (p *hangPanel) Get(context.Context, string) (core.PanelResult, error) {
	return core.PanelResult{}, p.hang()
}

// Пауза перед повтором отсчитывается от отказа, а не от начала прохода. Панель висит минуту и падает: задача не берётся
// снова сразу после прохода и не встаёт впереди уведомления, поставленного, пока панель висела.
func TestRetryPauseFromFailure(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	e.bought(t)
	start := e.clock.Now()
	hang := &hangPanel{Panel: e.panel, clock: e.clock, wait: time.Minute}
	c := core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: hang, Notifier: e.notes, OwnerID: owner})
	hang.during = func(call int) {
		if call == 1 {
			if err := c.ReportError(ctx, "admin.panel_diff", map[string]string{"count": "1"}); err != nil {
				t.Error(err)
			}
		}
	}
	if _, err := c.GrantDays(ctx, core.AsActor(owner), e.user.ID, 1); err != nil {
		t.Fatal(err)
	}
	admins := len(e.notes.ToAdmins)
	if _, err := c.ProcessDue(ctx); err != nil {
		t.Fatal(err)
	}
	if hang.calls != 1 || !e.clock.Now().Equal(start.Add(time.Minute)) {
		t.Fatalf("первый проход: вызовов панели %d, часы %v", hang.calls, e.clock.Now().Sub(start))
	}
	// Сразу после прохода: уведомление уходит, синхронизация ждёт свои 5 секунд от отказа.
	if _, err := c.ProcessDue(ctx); err != nil {
		t.Fatal(err)
	}
	if hang.calls != 1 {
		t.Fatalf("упавшую задачу повторили без паузы: вызовов панели %d, часы %v", hang.calls, e.clock.Now().Sub(start))
	}
	if len(e.notes.ToAdmins) != admins+1 {
		t.Fatalf("уведомление, поставленное во время прохода, не ушло: %+v", e.notes.ToAdmins[admins:])
	}
	e.clock.Add(4 * time.Second)
	if _, err := c.ProcessDue(ctx); err != nil {
		t.Fatal(err)
	}
	if hang.calls != 1 {
		t.Fatalf("повтор раньше паузы: вызовов панели %d", hang.calls)
	}
	e.clock.Add(time.Second)
	if _, err := c.ProcessDue(ctx); err != nil {
		t.Fatal(err)
	}
	if hang.calls != 2 {
		t.Fatalf("после паузы задачу не повторили: вызовов панели %d", hang.calls)
	}
}
