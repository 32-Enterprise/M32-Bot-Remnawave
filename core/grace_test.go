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

func TestGraceEnds(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	graceOn(t, e)
	sub := e.boughtLimited(t)
	end := sub.ExpiresAt
	e.clock.Add(30*gDay + time.Minute)
	e.c.ExpireDue(ctx)
	e.process(t)
	e.st.DropTasks()

	e.clock.Add(2 * gDay) // на третий день ещё идёт
	if n, _ := e.c.ExpireDue(ctx); n != 0 {
		t.Fatalf("рано: %d", n)
	}
	e.clock.Add(gDay) // прошло больше трёх дней от окончания
	if n, err := e.c.ExpireDue(ctx); err != nil || n != 1 {
		t.Fatalf("ждали одну истёкшую: %d %v", n, err)
	}
	got, _ := e.c.Sub(ctx, e.user.ID)
	if got.Status != core.SubExpired || !got.GraceUntil.IsZero() || !got.GraceEndedAt.Equal(end.Add(3*gDay)) {
		t.Fatalf("после мягкого доступа: %+v", got)
	}
	e.process(t)
	if pu, _ := e.panel.User("u1001"); pu.Enabled {
		t.Fatalf("абонент в панели остался включён: %+v", pu)
	}
	ns := notifyTasks(t, e)
	if len(ns) != 1 || ns[0].Key != "notify.expired" || ns[0].Vars["after_grace"] != "1" {
		t.Fatalf("уведомления: %+v", ns)
	}
	// Второго мягкого доступа на то же окончание нет.
	e.st.DropTasks()
	if n, _ := e.c.ExpireDue(ctx); n != 0 || len(e.st.Tasks()) != 0 {
		t.Fatalf("повторный прогон: %d", n)
	}
}

// Один раз на окончание: подписку вернули в активные тем же сроком (админ), второго мягкого доступа нет.
func TestGraceOncePerEnd(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	graceOn(t, e)
	sub := e.boughtLimited(t)
	e.clock.Add(30*gDay + time.Minute)
	e.c.ExpireDue(ctx)
	e.clock.Add(4 * gDay)
	e.c.ExpireDue(ctx)
	// Та же дата окончания, статус снова активный: на неё мягкий доступ уже был.
	err := e.st.Tx(ctx, func(tx core.Tx) error {
		s, err := tx.Sub(sub.ID)
		s.Status = core.SubActive
		_, err2 := tx.SaveSub(s)
		if err != nil {
			return err
		}
		return err2
	})
	if err != nil {
		t.Fatal(err)
	}
	if n, _ := e.c.ExpireDue(ctx); n != 1 {
		t.Fatalf("должна истечь без мягкого доступа: %d", n)
	}
}

func TestGraceRemindOnceBeforeEnd(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	graceOn(t, e)
	e.cfg.Set("grace.days", "4")
	e.boughtLimited(t)
	e.clock.Add(30*gDay + time.Minute)
	e.c.ExpireDue(ctx)
	e.st.DropTasks()

	e.clock.Add(2 * gDay) // осталось почти два дня
	if n, _ := e.c.RemindDue(ctx); n != 0 {
		t.Fatalf("рано: %d", n)
	}
	e.clock.Add(gDay) // осталось меньше суток
	if n, err := e.c.RemindDue(ctx); err != nil || n != 1 {
		t.Fatalf("за сутки ждали одно напоминание: %d %v", n, err)
	}
	e.clock.Add(time.Hour)
	if n, _ := e.c.RemindDue(ctx); n != 0 {
		t.Fatalf("повтор: %d", n)
	}
	keys := notifyKeys(t, e)
	if !slices.Equal(keys, []string{"notify.grace_remind"}) {
		t.Fatalf("уведомления: %v (обычного «закончится» быть не должно)", keys)
	}
}

// Продлил на второй день: срок от старой даты, лимиты тарифа вернулись, мягкий доступ снят.
func TestGraceBuyKeepsOldDate(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	graceOn(t, e)
	sub := e.boughtLimited(t)
	end := sub.ExpiresAt
	e.clock.Add(30*gDay + time.Minute)
	e.c.ExpireDue(ctx)
	e.process(t)
	e.clock.Add(gDay) // второй день мягкого доступа
	e.st.DropTasks()
	resets := e.panel.TrafficResets(sub.PanelUUID)

	tr, _ := e.c.Tariffs(ctx)
	got, err := e.c.Buy(ctx, e.user.ID, tr[0].ID, 30)
	if err != nil {
		t.Fatal(err)
	}
	if want := end.Add(30 * gDay); !got.ExpiresAt.Equal(want) || !got.GraceUntil.IsZero() || got.Status != core.SubActive {
		t.Fatalf("подписка: %+v, ждали до %v", got, want)
	}
	if !got.GraceEndedAt.Equal(end.Add(3 * gDay)) {
		t.Fatalf("конец мягкого доступа не запомнен: %v", got.GraceEndedAt)
	}
	e.process(t)
	pu, _ := e.panel.User("u1001")
	if !pu.Enabled || pu.TrafficBytes != 100<<30 || !slices.Equal(pu.Squads, []string{"sq-main"}) || !pu.ExpireAt.Equal(got.ExpiresAt) {
		t.Fatalf("лимиты тарифа не вернулись: %+v", pu)
	}
	if e.panel.TrafficResets(sub.PanelUUID) != resets+1 {
		t.Fatal("счётчик мягкого доступа не обнулён")
	}
	// Следующее окончание снова даёт мягкий доступ.
	e.clock.Add(30 * gDay)
	e.c.ExpireDue(ctx)
	again, _ := e.c.Sub(ctx, e.user.ID)
	if again.GraceUntil.IsZero() {
		t.Fatalf("после продления мягкий доступ на новое окончание не включился: %+v", again)
	}
}

// Покупка после конца мягкого доступа считается от сегодня, как у истёкшей подписки.
func TestBuyAfterGraceFromToday(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	graceOn(t, e)
	e.boughtLimited(t)
	e.clock.Add(35 * gDay)
	e.c.ExpireDue(ctx)
	tr, _ := e.c.Tariffs(ctx)
	got, err := e.c.Buy(ctx, e.user.ID, tr[0].ID, 30)
	if err != nil || !got.ExpiresAt.Equal(e.clock.Now().Add(30*gDay)) {
		t.Fatalf("%+v %v", got, err)
	}
}

// Дни от админа и промокод в мягком доступе тоже считаются от старой даты и снимают его.
func TestGraceGrantDaysFromOldDate(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	graceOn(t, e)
	sub := e.boughtLimited(t)
	e.clock.Add(31 * gDay)
	e.c.ExpireDue(ctx)
	got, err := e.c.GrantDays(ctx, owner, e.user.ID, 30)
	if err != nil || !got.ExpiresAt.Equal(sub.ExpiresAt.Add(30*gDay)) || !got.GraceUntil.IsZero() {
		t.Fatalf("%+v %v", got, err)
	}
}
