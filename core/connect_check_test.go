package core_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// drain выполняет очередь, пока в ней есть задачи на сейчас: напоминание ставит уведомление следующим проходом.
func (e *env) drain(t *testing.T) {
	t.Helper()
	for range 5 {
		n, err := e.c.ProcessDue(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if n == 0 {
			return
		}
	}
}

// connectOn включает напоминание «не подключился» через 15 минут: по умолчанию оно выключено.
func (e *env) connectOn(t *testing.T) {
	t.Helper()
	if err := e.cfg.Set("notify.connect_minutes", "15"); err != nil {
		t.Fatal(err)
	}
}

// nudges считает напоминания «не подключился», ушедшие абоненту.
func (e *env) nudges() int {
	n := 0
	for _, task := range e.notes.ToUsers {
		if task.Key == "notify.not_connected" {
			n++
		}
	}
	return n
}

// Абонент впервые появился в панели и за notify.connect_minutes ни разу не подключился: одно напоминание.
// Подключился, выключили настройку, подписка кончилась или абонент забанен: напоминания нет.
func TestConnectNudge(t *testing.T) {
	ctx := context.Background()
	trial := func(t *testing.T, e *env) {
		if _, err := e.c.Trial(ctx, e.user.ID); err != nil {
			t.Fatal(err)
		}
	}
	buy := func(t *testing.T, e *env) {
		tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
		e.topup(t, 10000)
		if _, err := e.c.Buy(ctx, e.user.ID, tr.ID, 30); err != nil {
			t.Fatal(err)
		}
	}
	cases := []struct {
		name    string
		minutes string // notify.connect_minutes при выдаче подписки, пусто: 15
		give    func(*testing.T, *env)
		after   func(*testing.T, *env, core.Subscription) // между выдачей и проверкой
		want    int
	}{
		{name: "пробный период, не подключился", give: trial, want: 1},
		{name: "первая покупка, не подключился", give: buy, want: 1},
		{name: "подключился", give: trial, after: func(_ *testing.T, e *env, s core.Subscription) {
			e.panel.Connect(s.PanelUUID, e.clock.Now())
		}},
		{name: "панель не сообщает подключений", give: trial, after: func(_ *testing.T, e *env, _ core.Subscription) {
			e.panel.NoSeen = true
		}},
		{name: "настройка 0 при выдаче", minutes: "0", give: trial},
		{name: "настройку выключили, пока задача ждала", give: trial, after: func(t *testing.T, e *env, _ core.Subscription) {
			if err := e.cfg.Set("notify.connect_minutes", "0"); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "подписка уже кончилась", give: trial, after: func(_ *testing.T, e *env, s core.Subscription) {
			s.ExpiresAt = e.clock.Now().Add(10 * time.Minute)
			e.st.SetSub(s)
		}},
		{name: "абонент забанен", give: trial, after: func(t *testing.T, e *env, _ core.Subscription) {
			if err := e.c.Ban(ctx, core.AsActor(owner), e.user.ID, ""); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "абонента нет в панели", give: trial, after: func(_ *testing.T, e *env, s core.Subscription) {
			s.PanelUUID = "ref-gone"
			e.st.SetSub(s)
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newEnv(t)
			minutes := c.minutes
			if minutes == "" {
				minutes = "15"
			}
			if err := e.cfg.Set("notify.connect_minutes", minutes); err != nil {
				t.Fatal(err)
			}
			c.give(t, e)
			e.drain(t)
			sub, err := e.c.Sub(ctx, e.user.ID)
			if err != nil || sub.PanelUUID == "" {
				t.Fatalf("абонент не попал в панель: %+v %v", sub, err)
			}
			if c.minutes == "0" && checks(e) != 0 {
				t.Fatal("настройка 0, а проверка подключения поставлена")
			}
			if c.after != nil {
				c.after(t, e, sub)
			}
			e.clock.Add(14 * time.Minute)
			e.drain(t)
			if n := e.nudges(); n != 0 {
				t.Fatalf("напоминание раньше срока: %d", n)
			}
			e.clock.Add(time.Minute)
			e.drain(t)
			e.clock.Add(time.Hour)
			e.drain(t)
			if n := e.nudges(); n != c.want {
				t.Fatalf("напоминаний %d, ждали %d", n, c.want)
			}
			if e.st.Pending(core.KindConnectCheck) != 0 {
				t.Fatal("проверка подключения осталась в очереди")
			}
			for _, n := range e.notes.ToUsers {
				if n.Key == "notify.not_connected" && (n.UserID != e.user.ID || len(n.Vars) != 0) {
					t.Fatalf("напоминание не тому или с подстановками: %+v", n)
				}
			}
		})
	}
}

// Перенесённый из панели абонент там уже был: проверку подключения ему не ставят.
func TestConnectNudgeSkipsImported(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	e.connectOn(t)
	e.listed("r1", "old_one", 2001, 0)
	if _, err := e.c.ImportPanel(ctx, core.AsActor(owner), true); err != nil {
		t.Fatal(err)
	}
	e.drain(t)
	e.clock.Add(time.Hour)
	e.drain(t)
	if checks(e) != 0 || e.nudges() != 0 {
		t.Fatalf("перенесённому поставили проверку %d, напоминаний %d", checks(e), e.nudges())
	}
}

// Проверка ставится один раз, когда абонент впервые попал в панель: продление и повторная синхронизация её не ставят.
// Лишняя задача по той же подписке второго напоминания не шлёт.
func TestConnectCheckOncePerSub(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	e.connectOn(t)
	sub := e.bought(t)
	tariffs, err := e.c.Tariffs(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.Buy(ctx, e.user.ID, tariffs[0].ID, 30); err != nil {
		t.Fatal(err)
	}
	e.drain(t)
	if n := checks(e); n != 1 {
		t.Fatalf("проверок подключения %d, ждали 1", n)
	}
	for _, task := range e.st.Tasks() {
		if task.Kind == core.KindConnectCheck && string(task.Payload) != fmt.Sprintf(`{"sub_id":%d}`, sub.ID) {
			t.Fatalf("задача не по подписке: %s", task.Payload)
		}
	}
	if err := e.st.Tx(ctx, func(tx core.Tx) error {
		_, err := tx.Enqueue(core.KindConnectCheck, []byte(fmt.Sprintf(`{"sub_id":%d}`, sub.ID)), e.clock.Now())
		return err
	}); err != nil {
		t.Fatal(err)
	}
	e.clock.Add(time.Hour)
	e.drain(t)
	if n := e.nudges(); n != 1 {
		t.Fatalf("две проверки одной подписки: напоминаний %d, ждали 1", n)
	}
}

// Панель не ответила: проверка повторяется по backoff, напоминание уходит одно, когда панель поднялась.
func TestConnectCheckPanelDown(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	e.connectOn(t)
	if _, err := e.c.Trial(ctx, e.user.ID); err != nil {
		t.Fatal(err)
	}
	e.drain(t)
	e.clock.Add(15 * time.Minute)
	e.panel.SetDown(true)
	e.drain(t)
	if e.nudges() != 0 || e.st.Pending(core.KindConnectCheck) != 1 {
		t.Fatalf("панель лежит: напоминаний %d, проверок в очереди %d", e.nudges(), e.st.Pending(core.KindConnectCheck))
	}
	e.panel.SetDown(false)
	e.clock.Add(time.Minute)
	e.drain(t)
	e.clock.Add(time.Hour)
	e.drain(t)
	if e.nudges() != 1 || e.st.Pending(core.KindConnectCheck) != 0 {
		t.Fatalf("панель поднялась: напоминаний %d, проверок в очереди %d", e.nudges(), e.st.Pending(core.KindConnectCheck))
	}
}

func checks(e *env) int {
	n := 0
	for _, task := range e.st.Tasks() {
		if task.Kind == core.KindConnectCheck {
			n++
		}
	}
	return n
}

// У старых установок напоминание «не подключился» само не включается: по умолчанию проверка не ставится.
func TestConnectCheckDefaultOff(t *testing.T) {
	e := newEnv(t)
	if _, err := e.c.Trial(context.Background(), e.user.ID); err != nil {
		t.Fatal(err)
	}
	e.drain(t)
	if n := checks(e); n != 0 {
		t.Fatalf("по умолчанию поставлено проверок %d", n)
	}
}
