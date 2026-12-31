package core_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// bulkEnv это тариф с n живыми платными подписками, все уже в панели, очередь пуста.
func bulkEnv(t *testing.T, n int) (*env, core.Tariff) {
	t.Helper()
	ctx := context.Background()
	e := newEnv(t)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	for i := range n {
		id := newEnvUser(t, e, int64(5000+i))
		if _, err := e.c.AdminAdjust(ctx, core.AsActor(owner), id, 100, "тест"); err != nil {
			t.Fatal(err)
		}
		if _, err := e.c.Buy(ctx, id, tr.ID, 30); err != nil {
			t.Fatal(err)
		}
	}
	for e.st.Pending(core.KindPanelSync) > 0 {
		e.process(t)
	}
	e.st.DropTasks()
	return e, tr
}

// Правка лимитов тарифа ставит синхронизацию всем его подпискам разом. Подтверждение входа, пробный и покупка,
// поставленные после неё, выполняются в первом же проходе, а массовая синхронизация доходит до панели следом.
func TestTariffLimitEditDoesNotDelayOthers(t *testing.T) {
	ctx := context.Background()
	const subs = 120
	e, tr := bulkEnv(t, subs)
	if err := e.c.SetOwnerPassword(ctx, ownerPass); err != nil {
		t.Fatal(err)
	}
	buyer := newEnvUser(t, e, 2002)
	if _, err := e.c.AdminAdjust(ctx, core.AsActor(owner), buyer, 100, "тест"); err != nil {
		t.Fatal(err)
	}
	e.st.DropTasks()

	tr.Squads = []string{"a", "b", "c"}
	tr, err := e.c.SaveTariff(ctx, core.AsActor(owner), tr)
	if err != nil {
		t.Fatal(err)
	}
	if n := e.st.Pending(core.KindPanelSync); n != subs {
		t.Fatalf("задач синхронизации %d, ждали %d", n, subs)
	}
	e.clock.Add(time.Second)
	if _, err := e.c.LoginStart(ctx, owner, ownerPass, core.LoginInfo{IP: "203.0.113.5", Agent: "test"}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.Trial(ctx, e.user.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.Buy(ctx, buyer, tr.ID, 30); err != nil {
		t.Fatal(err)
	}

	e.process(t)
	if n := len(e.notes.ToConfirm); n != 1 {
		t.Fatalf("подтверждений входа за первый проход %d", n)
	}
	for _, id := range []int64{e.user.ID, buyer} {
		if sub, err := e.c.Sub(ctx, id); err != nil || sub.PanelUUID == "" {
			t.Fatalf("подписка абонента %d за первый проход не дошла до панели: %+v %v", id, sub, err)
		}
	}
	for range 3 {
		e.process(t)
	}
	if n := e.st.Pending(core.KindPanelSync); n != 0 {
		t.Fatalf("осталось синхронизаций %d", n)
	}
	for _, name := range []string{"u5000", "u5119"} {
		if pu, ok := e.panel.User(name); !ok || !slices.Equal(pu.Squads, tr.Squads) {
			t.Fatalf("%s в панели: %+v", name, pu)
		}
	}
}

// Массовая синхронизация, до которой очередь ещё не дошла, не зависла, даже если ждёт дольше часа: тревоги и пункта
// «Нужно внимание» нет. Панель отказала: задача, которая не прошла, зависла, как любая другая.
func TestBulkSyncWaitingIsNotStuck(t *testing.T) {
	ctx := context.Background()
	e, tr := bulkEnv(t, 60)
	tr.Devices = 7
	if _, err := e.c.SaveTariff(ctx, core.AsActor(owner), tr); err != nil {
		t.Fatal(err)
	}
	stuck := func() (tasks, signal int) {
		t.Helper()
		list, err := e.st.StuckTasks(ctx, e.clock.Now().Add(-time.Hour))
		if err != nil {
			t.Fatal(err)
		}
		signals, err := e.c.Attention(ctx, core.AsActor(owner))
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range signals {
			if s.Kind == core.SignalStuck {
				signal += s.Count
			}
		}
		return len(list), signal
	}
	e.clock.Add(2 * time.Hour)
	if tasks, signal := stuck(); tasks != 0 || signal != 0 {
		t.Fatalf("ждущие своей очереди сочтены зависшими: тревога о %d, пункт о %d", tasks, signal)
	}
	e.panel.SetDown(true)
	if _, err := e.c.ProcessDue(ctx); err != nil {
		t.Fatal(err)
	}
	alerts := 0
	for _, task := range adminTasks(t, e) {
		if task.Key == "admin.tasks_stuck" {
			alerts++
			if task.Vars["count"] != "50" {
				t.Errorf("тревога о %s задачах, ждали 50", task.Vars["count"])
			}
		}
	}
	if _, signal := stuck(); alerts != 1 || signal != 50 {
		t.Fatalf("отказ панели: тревог %d, пункт о %d задачах, ждали 1 и 50", alerts, signal)
	}
}
