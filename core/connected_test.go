package core_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

// panelSub заводит абонента tg с подпиской в панели до until: пользователь панели создаётся, как его создаёт
// синхронизация. Отдаёт абонента и номер пользователя панели.
func (e *consoleEnv) panelSub(t *testing.T, tg int64, until time.Time) (core.User, string) {
	t.Helper()
	ctx := context.Background()
	u := e.userOf(t, tg)
	res, err := e.panel.Sync(ctx, core.PanelUser{Username: fmt.Sprint("u", tg), ExpireAt: until, Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	now := e.clock.Now()
	err = e.st.Tx(ctx, func(tx core.Tx) error {
		_, err := tx.SaveSub(core.Subscription{UserID: u.ID, Status: core.SubActive, PeriodDays: 30, PanelUUID: res.Ref,
			CreatedAt: now, UpdatedAt: now, ExpiresAt: until})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return u, res.Ref
}

func (e *consoleEnv) connectedAt(t *testing.T, userID int64) time.Time {
	t.Helper()
	return e.st.Connected(userID)
}

// Задача connected запоминает время первого подключения из панели, спрашивает только неподключённых
// и не трогает уже запомненное. Панель недоступна: проход прерывается ошибкой, запомненное остаётся.
func TestMarkConnected(t *testing.T) {
	ctx := context.Background()
	e := newConsoleEnv(t)
	live := t0.AddDate(0, 1, 0)
	a, refA := e.panelSub(t, 2001, live)
	b, refB := e.panelSub(t, 2002, live)
	c, refC := e.panelSub(t, 2003, live)
	// Подписка переехала с подключениями до прихода в бота: время берётся из панели как есть.
	early := t0.Add(-48 * time.Hour)
	e.panel.Connect(refA, early)
	e.panel.Connect(refB, t0.Add(5*time.Minute))

	n, err := e.c.MarkConnected(ctx)
	if err != nil || n != 2 {
		t.Fatalf("первый проход: %d %v", n, err)
	}
	if got := e.connectedAt(t, a.ID); !got.Equal(early) {
		t.Errorf("подключение a: %v", got)
	}
	if got := e.connectedAt(t, b.ID); !got.Equal(t0.Add(5 * time.Minute)) {
		t.Errorf("подключение b: %v", got)
	}
	if got := e.connectedAt(t, c.ID); !got.IsZero() {
		t.Errorf("c не подключался: %v", got)
	}

	calls := e.panel.Calls
	if n, err := e.c.MarkConnected(ctx); err != nil || n != 0 {
		t.Fatalf("второй проход: %d %v", n, err)
	}
	if asked := e.panel.Calls - calls; asked != 1 {
		t.Errorf("второй проход спросил панель %d раз, ждали только о c", asked)
	}

	e.panel.Connect(refC, t0.Add(time.Hour))
	e.panel.SetDown(true)
	if _, err := e.c.MarkConnected(ctx); !errors.Is(err, coretest.ErrPanelDown) {
		t.Fatalf("панель недоступна: %v", err)
	}
	e.panel.SetDown(false)
	if n, err := e.c.MarkConnected(ctx); err != nil || n != 1 || !e.connectedAt(t, c.ID).Equal(t0.Add(time.Hour)) {
		t.Fatalf("после панели: %d %v %v", n, err, e.connectedAt(t, c.ID))
	}
	if !e.connectedAt(t, a.ID).Equal(early) {
		t.Errorf("запомненное изменилось: %v", e.connectedAt(t, a.ID))
	}
}

// Неподключённого абонента без живой подписки задача спрашивает только первые 30 дней после прихода.
func TestMarkConnectedWindow(t *testing.T) {
	ctx := context.Background()
	e := newConsoleEnv(t)
	_, ref := e.panelSub(t, 2101, t0.Add(24*time.Hour))
	e.clock.Add(31 * 24 * time.Hour)
	e.panel.Connect(ref, e.clock.Now())
	calls := e.panel.Calls
	if n, err := e.c.MarkConnected(ctx); err != nil || n != 0 || e.panel.Calls != calls {
		t.Fatalf("старый без подписки: %d %v, запросов %d", n, err, e.panel.Calls-calls)
	}
}

// Сводка за сегодня делит новых по часам, за неделю по дням, и считает всего абонентов, заблокировавших бота
// и подключившихся из новых.
func TestOverviewJoins(t *testing.T) {
	ctx := context.Background()
	e := newConsoleEnv(t)
	// ivan пришёл в t0 (12:00). В 13:10 двое, один подключился; в 15:30 один, он заблокировал бота.
	e.clock.Add(70 * time.Minute)
	x, refX := e.panelSub(t, 3001, t0.AddDate(0, 1, 0))
	e.panelSub(t, 3002, t0.AddDate(0, 1, 0))
	e.panel.Connect(refX, e.clock.Now())
	e.clock.Add(140 * time.Minute)
	z := e.userOf(t, 3003)
	if err := e.st.Tx(ctx, func(tx core.Tx) error { return tx.SetUnreachable(z.ID, e.clock.Now()) }); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.MarkConnected(ctx); err != nil {
		t.Fatal(err)
	}
	_ = x

	o, err := e.c.Overview(ctx, core.AsActor(owner), core.PeriodToday)
	if err != nil {
		t.Fatal(err)
	}
	if !o.Hourly || len(o.Joins) != 24 || len(o.PrevJoins) != 24 {
		t.Fatalf("по часам: %v %d %d", o.Hourly, len(o.Joins), len(o.PrevJoins))
	}
	want := map[int]core.Join{12: {New: 1}, 13: {New: 2, Connected: 1}, 15: {New: 1}}
	for h, j := range o.Joins {
		if j != want[h] {
			t.Errorf("час %d: %+v, ждали %+v", h, j, want[h])
		}
	}
	if o.Now.NewUsers != 4 || o.Now.Connected != 1 || o.Now.UsersTotal != 4 || o.Now.Blocked != 1 {
		t.Errorf("цифры: %+v", o.Now)
	}
	if o.Prev.UsersTotal != 0 || o.Prev.Blocked != 0 {
		t.Errorf("вчера: %+v", o.Prev)
	}

	w, err := e.c.Overview(ctx, core.AsActor(owner), core.PeriodWeek)
	if err != nil {
		t.Fatal(err)
	}
	if w.Hourly || len(w.Joins) != 7 || w.Joins[6] != (core.Join{New: 4, Connected: 1}) {
		t.Errorf("по дням: %v %+v", w.Hourly, w.Joins)
	}
}
