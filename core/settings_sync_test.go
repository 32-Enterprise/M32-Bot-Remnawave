package core_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Правка лимитов пробного доходит до панели у тех, кто сейчас на пробном: синхронизация ставится той же правкой,
// по задаче на подписку, сколько бы настроек ни поменялось вместе. Платную подписку правка пробного не трогает,
// настройка, которой нет в панели, синхронизацию не ставит.
func TestTrialSettingsReachLiveTrials(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	if _, err := e.c.Trial(ctx, e.user.ID); err != nil {
		t.Fatal(err)
	}
	payer, err := e.c.Register(ctx, 2002, "", "ru")
	if err != nil {
		t.Fatal(err)
	}
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	if _, err := e.c.AdminAdjust(ctx, core.AsActor(owner), payer.ID, 100, "тест"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.Buy(ctx, payer.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	e.st.DropTasks()

	if _, err := e.c.SetSettings(ctx, core.AsActor(owner), map[string]string{"trial.squads": otherSquad, "trial.traffic_gb": "10"}); err != nil {
		t.Fatal(err)
	}
	if n := e.syncTasks(); n != 1 {
		t.Fatalf("задач панели %d, ждали 1", n)
	}
	e.process(t)
	if pu, ok := e.panel.User("u1001"); !ok || !slices.Equal(pu.Squads, []string{otherSquad}) || pu.TrafficBytes != 10<<30 {
		t.Fatalf("пробный в панели: %+v", pu)
	}
	if pu, _ := e.panel.User("u2002"); !slices.Equal(pu.Squads, tr.Squads) {
		t.Fatalf("платная подписка изменилась: %+v", pu)
	}

	if _, err := e.c.SetSetting(ctx, core.AsActor(owner), "trial.devices", "0"); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	if pu, _ := e.panel.User("u1001"); pu.Devices != 0 {
		t.Fatalf("без лимита устройств, а в панели %d", pu.Devices)
	}
	e.st.DropTasks()
	if _, err := e.c.SetSetting(ctx, core.AsActor(owner), "trial.days", "5"); err != nil || e.syncTasks() != 0 {
		t.Fatalf("срок новых пробных: %v, задач панели %d", err, e.syncTasks())
	}
}

// Правка сквадов и трафика мягкого доступа доходит до панели у тех, кто сейчас в нём.
func TestGraceSettingsReachGraceSubs(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	graceOn(t, e)
	e.boughtLimited(t)
	e.clock.Add(30*gDay + time.Minute)
	if _, err := e.c.ExpireDue(ctx); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	e.st.DropTasks()

	if _, err := e.c.SetSettings(ctx, core.AsActor(owner), map[string]string{"grace.squads": otherSquad, "grace.traffic_gb": "2"}); err != nil {
		t.Fatal(err)
	}
	if n := e.syncTasks(); n != 1 {
		t.Fatalf("задач панели %d, ждали 1", n)
	}
	e.process(t)
	if pu, _ := e.panel.User("u1001"); !pu.Enabled || !slices.Equal(pu.Squads, []string{otherSquad}) || pu.TrafficBytes != 2<<30 {
		t.Fatalf("мягкий доступ в панели: %+v", pu)
	}
}

// Сверка ждёт у пробного лимит устройств из настройки, и 0 для неё тоже лимит: «без лимита», как на экранах.
func TestReconcileTrialUnlimitedDevices(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	if _, err := e.c.Trial(ctx, e.user.ID); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	if err := e.cfg.Set("trial.devices", "0"); err != nil {
		t.Fatal(err)
	}
	if n, err := e.c.Reconcile(ctx); err != nil || n != 1 {
		t.Fatalf("сверка: %d %v", n, err)
	}
	e.process(t)
	if pu, _ := e.panel.User("u1001"); pu.Devices != 0 {
		t.Fatalf("в панели %d устройств", pu.Devices)
	}
	if n, err := e.c.Reconcile(ctx); err != nil || n != 0 {
		t.Fatalf("после исправления: %d %v", n, err)
	}
}
