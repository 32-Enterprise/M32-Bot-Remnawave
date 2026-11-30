package core_test

import (
	"context"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Лимит устройств тарифа всегда уходит в панель: пробный, платный, с докупленным, перенесённый, мягкий доступ.
func TestDeviceLimitAlwaysInPanel(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	graceOn(t, e)
	if _, err := e.c.Trial(ctx, e.user.ID); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	if pu, _ := e.panel.User("u1001"); pu.Devices != int(e.cfg.Int("trial.devices")) || pu.Devices == 0 {
		t.Fatalf("пробный: в панели %d устройств", pu.Devices)
	}

	sub := e.boughtLimited(t)
	if pu, _ := e.panel.User("u1001"); pu.Devices != 3 {
		t.Fatalf("платный: %d", pu.Devices)
	}
	e.topup(t, 100000)
	if err := e.cfg.Set("addons.device_month", "5000"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.BuyDevice(ctx, e.user.ID); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	if pu, _ := e.panel.User("u1001"); pu.Devices != 4 {
		t.Fatalf("с докупленным: %d", pu.Devices)
	}

	e.clock.Add(31 * gDay)
	e.c.ExpireDue(ctx)
	e.process(t)
	if pu, _ := e.panel.User("u1001"); pu.Devices != 4 {
		t.Fatalf("в мягком доступе лимит устройств остаётся: %d", pu.Devices)
	}
	_ = sub
}

// Тариф без лимита устройств отдаёт в панель ноль, то есть «без лимита».
func TestDeviceLimitUnlimitedTariff(t *testing.T) {
	e := newEnv(t)
	e.bought(t) // тариф без лимитов
	if pu, _ := e.panel.User("u1001"); pu.Devices != 0 {
		t.Fatalf("%d", pu.Devices)
	}
}

// Лимит устройств изменили прямо в панели: сверка возвращает тот, что в базе.
func TestReconcileRestoresDeviceLimit(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	e.boughtLimited(t)
	e.panel.Edit("u1001", func(u *core.PanelUser) { u.Devices = 0 })
	if n, err := e.c.Reconcile(ctx); err != nil || n != 1 {
		t.Fatalf("сверка: %d %v", n, err)
	}
	e.process(t)
	if pu, _ := e.panel.User("u1001"); pu.Devices != 3 {
		t.Fatalf("лимит не вернулся: %d", pu.Devices)
	}
	if n, _ := e.c.Reconcile(ctx); n != 0 {
		t.Fatalf("после исправления: %d", n)
	}
}

// Безлимитный тариф и перенесённая подписка сверкой по лимиту устройств не трогаются.
func TestReconcileSkipsUnlimitedAndImported(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	e.bought(t) // тариф без лимита устройств
	e.panel.Edit("u1001", func(u *core.PanelUser) { u.Devices = 5 })
	if n, err := e.c.Reconcile(ctx); err != nil || n != 0 {
		t.Fatalf("безлимитный тариф: %d %v", n, err)
	}

	e2 := newEnv(t)
	e2.listed("r1", "old_one", 2001, 0)
	if _, err := e2.c.ImportPanel(ctx, core.AsActor(owner), true); err != nil {
		t.Fatal(err)
	}
	e2.panel.Edit("old_one", func(u *core.PanelUser) { u.Devices += 4 })
	if n, err := e2.c.Reconcile(ctx); err != nil || n != 0 {
		t.Fatalf("перенесённая подписка: %d %v", n, err)
	}
}
