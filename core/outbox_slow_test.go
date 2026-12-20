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

func (p *hangPanel) Get(context.Context, core.PanelUser) (core.PanelResult, error) {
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

// stampNotifier запоминает, когда ушло подтверждение админу.
type stampNotifier struct {
	*coretest.Notifier
	clock     *coretest.Clock
	confirmAt time.Time
}

func (n *stampNotifier) Confirm(ctx context.Context, t core.ConfirmTask) error {
	n.confirmAt = n.clock.Now()
	return n.Notifier.Confirm(ctx, t)
}

// hangMailer это почта, которая висит до тайм-аута на каждом письме и падает.
type hangMailer struct {
	clock *coretest.Clock
	wait  time.Duration
	calls int
}

func (m *hangMailer) Send(context.Context, core.MailMessage) error {
	m.calls++
	m.clock.Add(m.wait)
	return coretest.ErrPanelDown
}

// Панель висит по 15 секунд на вызов, а в очереди 50 синхронизаций. Подтверждение входа в админку, поставленное за
// ними, уходит, пока «Да» ещё принимают: зависшая панель держит проход одним вызовом, остальные её задачи ждут повтора.
func TestHungPanelDoesNotHoldConfirm(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	e.bought(t)
	hang := &hangPanel{Panel: e.panel, clock: e.clock, wait: 15 * time.Second}
	notes := &stampNotifier{Notifier: e.notes, clock: e.clock}
	c := core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: hang, Notifier: notes, OwnerID: owner})
	for range 50 {
		if _, err := c.GrantDays(ctx, core.AsActor(owner), e.user.ID, 1); err != nil {
			t.Fatal(err)
		}
	}
	if err := c.SetOwnerPassword(ctx, ownerPass); err != nil {
		t.Fatal(err)
	}
	step, err := c.LoginStart(ctx, owner, ownerPass, core.LoginInfo{IP: "203.0.113.5", Agent: "test"})
	if err != nil {
		t.Fatal(err)
	}
	deadline := e.clock.Now().Add(2 * time.Minute)
	for notes.confirmAt.IsZero() && e.clock.Now().Before(deadline) {
		if _, err := c.ProcessDue(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if notes.confirmAt.IsZero() || !notes.confirmAt.Before(deadline) {
		t.Fatalf("подтверждение не ушло за 2 минуты: вызовов панели %d, прошло %v", hang.calls, e.clock.Now().Sub(deadline.Add(-2*time.Minute)))
	}
	if err := c.AnswerLogin(ctx, step.ConfirmID, owner, step.Code); err != nil {
		t.Fatalf("«Да» не принято: %v", err)
	}
	if n := e.st.Pending(core.KindPanelSync); n != 50 {
		t.Fatalf("синхронизаций ждёт повтора %d, ждали все 50", n)
	}
}

// Почта висит по 30 секунд на письмо, а в очереди 60 писем: синхронизация, поставленная после первого прохода,
// выполняется в следующем, а не после всех писем.
func TestHungMailDoesNotHoldPanel(t *testing.T) {
	ctx := context.Background()
	e := newEmailEnv(t)
	e.buy30(t, e.u.ID)
	slow := &hangMailer{clock: e.clock, wait: 30 * time.Second}
	c := core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, Mailer: slow, OwnerID: owner})
	for range 60 {
		if err := c.SendToUser(ctx, core.AsActor(owner), e.u.ID, "Сервер переезжает ночью"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := c.ProcessDue(ctx); err != nil {
		t.Fatal(err)
	}
	sub, err := c.GrantDays(ctx, core.AsActor(owner), e.u.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.ProcessDue(ctx); err != nil {
		t.Fatal(err)
	}
	if n := e.st.Pending(core.KindPanelSync); n != 0 {
		t.Fatalf("синхронизация ждёт за письмами: писем отправлялось %d", slow.calls)
	}
	if got, err := e.panel.Get(ctx, core.PanelUser{Ref: sub.PanelUUID, Username: mailName(e.u.ID)}); err != nil || !got.ExpireAt.Equal(sub.ExpiresAt) {
		t.Fatalf("в панели срок %v (%v), в базе %v", got.ExpireAt, err, sub.ExpiresAt)
	}
	if n := e.st.Pending(core.KindMail); n != 60 {
		t.Fatalf("писем ждёт повтора %d, ждали все 60", n)
	}
}

// Панель отказывает сразу: очередь она не держит, и каждая задача в проходе пробует панель сама.
func TestFastRefusalTriesEveryTask(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	e.bought(t)
	for range 3 {
		if _, err := e.c.GrantDays(ctx, core.AsActor(owner), e.user.ID, 1); err != nil {
			t.Fatal(err)
		}
	}
	e.panel.SetDown(true)
	before := e.panel.Calls
	e.process(t)
	if n := e.panel.Calls - before; n != 3 {
		t.Fatalf("вызовов панели %d, ждали 3: быстрый отказ отложил остальные задачи", n)
	}
}
