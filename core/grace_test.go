package core_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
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
	tr, err := e.c.SaveTariff(context.Background(), core.AsActor(owner), core.Tariff{Name: "Месяц", Active: true, TrafficBytes: 100 << 30,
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
	other, err := e.c.SaveTariff(ctx, core.AsActor(owner), core.Tariff{Name: "Год", Active: true, Squads: []string{"sq-y"},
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
	got, err := e.c.GrantDays(ctx, core.AsActor(owner), e.user.ID, 30)
	if err != nil || !got.ExpiresAt.Equal(sub.ExpiresAt.Add(30*gDay)) || !got.GraceUntil.IsZero() {
		t.Fatalf("%+v %v", got, err)
	}
}

// Короткое продление в мягком доступе не отнимает оплаченное: если от старой даты оно кончилось бы раньше
// нынешнего момента, дни считаются от сегодня.
func TestGraceShortRenewalCountsFromNow(t *testing.T) {
	ctx := context.Background()
	setup := func(t *testing.T) (*env, core.Subscription) {
		e := newEnv(t)
		graceOn(t, e)
		e.cfg.Set("grace.days", "10")
		sub := e.boughtLimited(t)
		short, err := e.c.SaveTariff(ctx, core.AsActor(owner), core.Tariff{Name: "Три дня", Active: true, Devices: 3, TrafficBytes: 100 << 30,
			Squads: []string{"sq-main"}, Periods: []core.Period{{Days: 3, Price: 100}}})

		if err != nil {
			t.Fatal(err)
		}
		_ = short
		e.clock.Add(30*gDay + 5*gDay)
		e.c.ExpireDue(ctx)
		e.process(t)
		return e, sub
	}
	e, _ := setup(t)
	tr, _ := e.c.Tariffs(ctx)
	var month, three core.Tariff
	for _, x := range tr {
		if x.Name == "Месяц" {
			month = x
		} else {
			three = x
		}
	}
	// Три дня на пятый день: старая дата + 3 дня уже позади, считаем от сегодня.
	_ = month
	got, err := e.c.Buy(ctx, e.user.ID, three.ID, 3)
	if err != nil {
		t.Fatal(err)
	}
	if want := e.clock.Now().Add(3 * gDay); !got.ExpiresAt.Equal(want) || got.Status != core.SubActive || !got.GraceUntil.IsZero() {
		t.Fatalf("три дня: %+v, ждали до %v", got, want)
	}
	e.process(t)
	if pu, _ := e.panel.User("u1001"); !pu.Enabled || !pu.ExpireAt.Equal(got.ExpiresAt) {
		t.Fatalf("в панели: %+v", pu)
	}

	// Тридцать дней в том же положении считаются от старой даты.
	e2, sub2 := setup(t)
	tr2, _ := e2.c.Tariffs(ctx)
	var month2 core.Tariff
	for _, x := range tr2 {
		if x.Name == "Месяц" {
			month2 = x
		}
	}
	e2.topup(t, 10000)
	got2, err := e2.c.Buy(ctx, e2.user.ID, month2.ID, 30)
	if err != nil || !got2.ExpiresAt.Equal(sub2.ExpiresAt.Add(30*gDay)) {
		t.Fatalf("тридцать дней: %+v %v", got2, err)
	}

	// Дни от админа считаются так же.
	e3, _ := setup(t)
	g3, err := e3.c.GrantDays(ctx, core.AsActor(owner), e3.user.ID, 2)
	if err != nil || !g3.ExpiresAt.Equal(e3.clock.Now().Add(2*gDay)) || g3.Status != core.SubActive {
		t.Fatalf("два дня от админа: %+v %v", g3, err)
	}
}

// Докупленные устройства не переезжают на другой тариф; на том же они остаются и входят в цену продления.
func TestGraceExtraDevices(t *testing.T) {
	ctx := context.Background()
	run := func(t *testing.T) (*env, core.Tariff, core.Tariff) {
		e := newEnv(t)
		graceOn(t, e)
		e.boughtLimited(t)
		e.topup(t, 100000)
		if err := e.cfg.Set("addons.device_month", "3000"); err != nil {
			t.Fatal(err)
		}
		if _, err := e.c.BuyDevice(ctx, e.user.ID); err != nil {
			t.Fatal(err)
		}
		other, err := e.c.SaveTariff(ctx, core.AsActor(owner), core.Tariff{Name: "Другой", Active: true, Devices: 2, Squads: []string{"sq-o"},
			Periods: []core.Period{{Days: 30, Price: 100}}})

		if err != nil {
			t.Fatal(err)
		}
		tr, _ := e.c.Tariffs(ctx)
		var same core.Tariff
		for _, x := range tr {
			if x.Name == "Месяц" {
				same = x
			}
		}
		e.clock.Add(31 * gDay)
		e.c.ExpireDue(ctx)
		if s, _ := e.c.Sub(ctx, e.user.ID); s.ExtraDevices != 1 || !s.InGrace(e.clock.Now()) {
			t.Fatalf("в мягком доступе докупленное остаётся: %+v", s)
		}
		return e, same, other
	}

	e, _, other := run(t)
	got, err := e.c.Buy(ctx, e.user.ID, other.ID, 30)
	if err != nil || got.ExtraDevices != 0 || got.ExtraTrafficBytes != 0 {
		t.Fatalf("другой тариф: %+v %v", got, err)
	}
	e.process(t)
	if pu, _ := e.panel.User("u1001"); pu.Devices != 2 {
		t.Fatalf("устройств в панели %d, ждали 2", pu.Devices)
	}

	e, same, _ := run(t)
	before := e.balance(t)
	got, err = e.c.Buy(ctx, e.user.ID, same.ID, 30)
	if err != nil || got.ExtraDevices != 1 {
		t.Fatalf("тот же тариф: %+v %v", got, err)
	}
	if spent := before - e.balance(t); spent != 100+3000 {
		t.Fatalf("списано %d, ждали цену срока и устройство: 3100", spent)
	}
}

// Подписка без оплаты (промокод) в мягкий доступ не уходит, перенесённая из панели уходит.
func TestGraceOnlyPaid(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	graceOn(t, e)
	tr := e.limitedTariff(t)
	sub := core.Subscription{UserID: e.user.ID, TariffID: tr.ID, PeriodDays: 30, Price: 0, Status: core.SubActive,
		ExpiresAt: t0.Add(gDay), CreatedAt: t0, UpdatedAt: t0}
	if err := e.st.Tx(ctx, func(tx core.Tx) error { _, err := tx.SaveSub(sub); return err }); err != nil {
		t.Fatal(err)
	}
	e.clock.Add(2 * gDay)
	if n, _ := e.c.ExpireDue(ctx); n != 1 {
		t.Fatalf("подписка без оплаты должна истечь: %d", n)
	}
}

// Возврат Stars режет срок и не открывает второй мягкий доступ.
func TestGraceNotAfterRefundCut(t *testing.T) {
	ctx := context.Background()
	e := newStarsEnv(t)
	graceOn(t, e.env)
	if _, err := e.c.ChargeRecurring(ctx, e.user.ID, e.tariff.ID, "charge-1", 100, false); err != nil {
		t.Fatal(err)
	}
	var paid core.Payment
	for id := int64(1); id < 50; id++ {
		if p := e.st.Payment(id); p.Recurring {
			paid = p
		}
	}
	if err := e.c.RefundStars(ctx, core.AsActor(1), paid.ID); err != nil {
		t.Fatal(err)
	}
	e.clock.Add(time.Minute)
	if n, _ := e.c.ExpireDue(ctx); n != 1 {
		t.Fatalf("после возврата подписка должна истечь без мягкого доступа: %d", n)
	}
	if s, _ := e.c.Sub(ctx, e.user.ID); !s.GraceUntil.IsZero() {
		t.Fatalf("мягкий доступ открылся: %+v", s)
	}
}

// Тариф без сквадов не меняет сквады в панели: после мягкого доступа абонент возвращается на свои прежние.
func TestGraceRestoresSquadsWhenTariffHasNone(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	graceOn(t, e)
	tr, err := e.c.SaveTariff(ctx, core.AsActor(owner), core.Tariff{Name: "Без сквадов", Active: true, Periods: []core.Period{{Days: 30, Price: 100}}})
	if err != nil {
		t.Fatal(err)
	}
	e.topup(t, 10000)
	if _, err := e.c.Buy(ctx, e.user.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	e.panel.Edit("u1001", func(u *core.PanelUser) { u.Squads = []string{"sq-orig"} })

	e.clock.Add(31 * gDay)
	e.c.ExpireDue(ctx)
	e.process(t)
	if pu, _ := e.panel.User("u1001"); !slices.Equal(pu.Squads, []string{"sq-grace"}) {
		t.Fatalf("в мягком доступе: %v", pu.Squads)
	}
	if _, err := e.c.Buy(ctx, e.user.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	if pu, _ := e.panel.User("u1001"); !slices.Equal(pu.Squads, []string{"sq-orig"}) {
		t.Fatalf("после продления сквады не вернулись: %v", pu.Squads)
	}
	if s, _ := e.c.Sub(ctx, e.user.ID); s.GraceSquadsKept || len(s.GraceSquads) != 0 {
		t.Fatalf("снимок остался: %+v", s)
	}
}

// Если у тарифа сквады есть, возвращаются они, а не снимок.
func TestGraceRestoresTariffSquads(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	graceOn(t, e)
	e.boughtLimited(t)
	e.clock.Add(31 * gDay)
	e.c.ExpireDue(ctx)
	e.process(t)
	tr, _ := e.c.Tariffs(ctx)
	if _, err := e.c.Buy(ctx, e.user.ID, tr[0].ID, 30); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	if pu, _ := e.panel.User("u1001"); !slices.Equal(pu.Squads, []string{"sq-main"}) {
		t.Fatalf("сквады тарифа: %v", pu.Squads)
	}
}

// Мягкий доступ кончился по сроку: панель возвращается на прежние сквады, подписка выключена.
func TestGraceEndRestoresSquads(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	graceOn(t, e)
	tr, _ := e.c.SaveTariff(ctx, core.AsActor(owner), core.Tariff{Name: "Без сквадов", Active: true, Periods: []core.Period{{Days: 30, Price: 100}}})
	e.topup(t, 10000)
	e.c.Buy(ctx, e.user.ID, tr.ID, 30)
	e.process(t)
	e.panel.Edit("u1001", func(u *core.PanelUser) { u.Squads = []string{"sq-orig"} })
	e.clock.Add(31 * gDay)
	e.c.ExpireDue(ctx)
	e.process(t)
	e.clock.Add(4 * gDay)
	e.c.ExpireDue(ctx)
	e.process(t)
	pu, _ := e.panel.User("u1001")
	if pu.Enabled || !slices.Equal(pu.Squads, []string{"sq-orig"}) {
		t.Fatalf("после конца: %+v", pu)
	}
}

// Сброс счётчика при входе, который не успели выполнить до продления, не делается: подписка уже не в том мягком доступе.
func TestGraceResetSkippedWhenStale(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	graceOn(t, e)
	sub := e.boughtLimited(t)
	base := e.panel.TrafficResets(sub.PanelUUID)
	e.clock.Add(31 * gDay)
	e.c.ExpireDue(ctx) // задача входа ждёт в очереди
	tr, _ := e.c.Tariffs(ctx)
	e.topup(t, 10000)
	if _, err := e.c.Buy(ctx, e.user.ID, tr[0].ID, 30); err != nil { // продлил, не дождавшись очереди
		t.Fatal(err)
	}
	e.process(t)
	if got := e.panel.TrafficResets(sub.PanelUUID) - base; got != 1 {
		t.Fatalf("сбросов %d, ждали один (только при выходе)", got)
	}
}

// Сброс не проходит: после пяти попыток подписка всё равно синхронизируется, админы получают тревогу.
func TestGraceResetGivesUp(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	graceOn(t, e)
	e.boughtLimited(t)
	e.panel.FailReset = true
	e.clock.Add(31 * gDay)
	e.c.ExpireDue(ctx)
	for range 6 {
		e.process(t)
		e.clock.Add(31 * time.Minute)
	}
	e.process(t) // тревога ушла в очередь последним прогоном
	if pu, _ := e.panel.User("u1001"); !slices.Equal(pu.Squads, []string{"sq-grace"}) {
		t.Fatalf("подписка не синхронизирована: %v", pu.Squads)
	}
	alerts := 0
	for _, a := range e.notes.ToAdmins {
		if a.Key == "admin.traffic_reset_failed" {
			alerts++
		}
	}
	if alerts != 1 {
		t.Fatalf("тревог %d, ждали одну", alerts)
	}
	if n := e.st.Pending(core.KindPanelSync); n != 0 {
		t.Fatalf("в очереди осталось %d", n)
	}
}
