package core_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/bini69-oi/worker/core"
)

const gDay = 24 * time.Hour

// graceOn включает мягкий доступ: 3 дня, 1 ГБ, свой сквад.
func graceOn(t *testing.T, e *env) {
	t.Helper()
	for k, v := range map[string]string{"grace.enabled": "true", "grace.days": "3", "grace.traffic_gb": "1",
		"grace.squads": "sq-grace", "grace.text": "Работают мессенджеры"} {
		if err := e.cfg.Set(k, v); err != nil {
			t.Fatal(err)
		}
	}
}

// limitedTariff это тариф «Месяц» с лимитами: 100 ГБ, 3 устройства, свои сквады.
func (e *env) limitedTariff(t *testing.T) core.Tariff {
	t.Helper()
	tr, err := e.c.SaveTariff(context.Background(), owner, core.Tariff{Name: "Месяц", Active: true, TrafficBytes: 100 << 30,
		Devices: 3, Reset: "MONTH", Squads: []string{"sq-main"}, Periods: []core.Period{{Days: 30, Price: 100}}})
	if err != nil {
		t.Fatal(err)
	}
	return tr
}

// boughtLimited покупает «Месяц» с лимитами и ждёт, пока абонент появится в панели.
func (e *env) boughtLimited(t *testing.T) core.Subscription {
	t.Helper()
	tr := e.limitedTariff(t)
	e.topup(t, 10000)
	if _, err := e.c.Buy(context.Background(), e.user.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	sub, err := e.c.Sub(context.Background(), e.user.ID)
	if err != nil {
		t.Fatal(err)
	}
	return sub
}

func notifyKeys(t *testing.T, e *env) []string {
	t.Helper()
	var out []string
	for _, n := range notifyTasks(t, e) {
		out = append(out, n.Key)
	}
	return out
}

func TestGraceEntry(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	graceOn(t, e)
	sub := e.boughtLimited(t)
	end := sub.ExpiresAt
	e.st.DropTasks()

	e.clock.Add(30*gDay + time.Minute)
	if n, err := e.c.ExpireDue(ctx); err != nil || n != 0 {
		t.Fatalf("подписка не должна истечь: %d %v", n, err)
	}
	got, _ := e.c.Sub(ctx, e.user.ID)
	if got.Status != core.SubActive || !got.ExpiresAt.Equal(end) || !got.GraceUntil.Equal(end.Add(3*gDay)) {
		t.Fatalf("подписка в мягком доступе: %+v", got)
	}
	e.process(t)
	pu, _ := e.panel.User("u1001")
	if !pu.Enabled || !pu.ExpireAt.Equal(end.Add(3*gDay)) || pu.TrafficBytes != 1<<30 ||
		!slices.Equal(pu.Squads, []string{"sq-grace"}) || pu.Devices != 3 || pu.Reset != "NO_RESET" {
		t.Fatalf("абонент в панели: %+v", pu)
	}
	if n := e.panel.TrafficResets(got.PanelUUID); n != 1 {
		t.Fatalf("счётчик трафика сбрасывался %d раз, ждали 1", n)
	}
	keys := notifyKeys(t, e)
	if !slices.Equal(keys, []string{"notify.grace_started"}) {
		t.Fatalf("уведомления: %v", keys)
	}
	n := notifyTasks(t, e)[0]
	if n.Vars["until"] != end.Add(3*gDay).Format("02.01.2006") || n.Vars["text"] != "Работают мессенджеры" {
		t.Fatalf("подстановки: %v", n.Vars)
	}
	// Повторный прогон ничего не меняет и не шлёт второго сообщения.
	e.st.DropTasks()
	if n, _ := e.c.ExpireDue(ctx); n != 0 || len(e.st.Tasks()) != 0 {
		t.Fatalf("повторный прогон: %d, задач %d", n, len(e.st.Tasks()))
	}
}

func TestGraceNotForTrial(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	graceOn(t, e)
	if _, err := e.c.Trial(ctx, e.user.ID); err != nil {
		t.Fatal(err)
	}
	e.clock.Add(3*gDay + time.Minute)
	if n, _ := e.c.ExpireDue(ctx); n != 1 {
		t.Fatalf("пробный должен истечь: %d", n)
	}
	got, _ := e.c.Sub(ctx, e.user.ID)
	if got.Status != core.SubExpired || !got.GraceUntil.IsZero() {
		t.Fatalf("после пробного мягкого доступа нет: %+v", got)
	}
}

func TestGraceOffOrNoSquad(t *testing.T) {
	ctx := context.Background()
	for name, set := range map[string]map[string]string{
		"выключен":  {"grace.enabled": "false"},
		"нет сквад": {"grace.squads": ""}, // настройку убрали уже после включения
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			graceOn(t, e)
			e.boughtLimited(t)
			for k, v := range set {
				if err := e.cfg.Set(k, v); err != nil {
					t.Fatal(err)
				}
			}
			e.clock.Add(30*gDay + time.Minute)
			if n, _ := e.c.ExpireDue(ctx); n != 1 {
				t.Fatalf("подписка должна истечь: %d", n)
			}
		})
	}
}

// Ждущая смена тарифа включается в день окончания, мягкий доступ тогда не нужен.
func TestGraceNotWithQueuedPlan(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	graceOn(t, e)
	e.boughtLimited(t)
	other, err := e.c.SaveTariff(ctx, owner, core.Tariff{Name: "Год", Active: true, Squads: []string{"sq-y"},
		Periods: []core.Period{{Days: 365, Price: 100}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.Buy(ctx, e.user.ID, other.ID, 365); err != nil {
		t.Fatal(err)
	}
	e.clock.Add(30*gDay + time.Minute)
	if n, _ := e.c.ExpireDue(ctx); n != 0 {
		t.Fatalf("истекло %d", n)
	}
	got, _ := e.c.Sub(ctx, e.user.ID)
	if got.TariffID != other.ID || !got.GraceUntil.IsZero() || got.NextTariffID != 0 {
		t.Fatalf("смена должна включиться без мягкого доступа: %+v", got)
	}
}

// Прогон опоздал дальше конца мягкого доступа: бесплатных дней не будет.
func TestGraceSkippedWhenAlreadyOver(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	graceOn(t, e)
	e.boughtLimited(t)
	e.clock.Add(34 * gDay)
	if n, _ := e.c.ExpireDue(ctx); n != 1 {
		t.Fatalf("подписка должна истечь: %d", n)
	}
	got, _ := e.c.Sub(ctx, e.user.ID)
	if got.Status != core.SubExpired || !got.GraceUntil.IsZero() {
		t.Fatalf("%+v", got)
	}
}

// Перенесённая из панели подписка уходит в мягкий доступ со своим числом устройств.
func TestGraceImported(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	graceOn(t, e)
	end := t0.Add(2 * gDay)
	sub := core.Subscription{UserID: e.user.ID, Status: core.SubActive, Imported: true, ExpiresAt: end,
		CreatedAt: t0, UpdatedAt: t0, Own: core.PanelLimits{Username: "old_name", TrafficBytes: 50 << 30, Devices: 2,
			Reset: "MONTH", Squads: []string{"sq-old"}}}
	if err := e.st.Tx(ctx, func(tx core.Tx) error { _, err := tx.SaveSub(sub); return err }); err != nil {
		t.Fatal(err)
	}
	e.clock.Add(3 * gDay)
	if n, _ := e.c.ExpireDue(ctx); n != 0 {
		t.Fatalf("истекло %d", n)
	}
	e.process(t)
	pu, ok := e.panel.User("old_name")
	if !ok || !pu.Enabled || pu.Devices != 2 || pu.TrafficBytes != 1<<30 || !slices.Equal(pu.Squads, []string{"sq-grace"}) {
		t.Fatalf("абонент в панели: %+v %v", pu, ok)
	}
}
