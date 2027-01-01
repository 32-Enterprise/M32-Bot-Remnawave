package core_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// trialPay заводит абонента с пробным периодом и, если amount больше нуля, его оплату ручной кассой через минуту.
func (e *consoleEnv) trialPay(t *testing.T, tg, amount int64) {
	t.Helper()
	ctx := context.Background()
	u := e.userOf(t, tg)
	if _, err := e.c.Trial(ctx, u.ID); err != nil {
		t.Fatal(err)
	}
	if amount == 0 {
		return
	}
	e.clock.Add(time.Minute)
	p := e.pending(t, tg, amount)
	if err := e.c.ConfirmManual(ctx, core.AsActor(owner), p.ID); err != nil {
		t.Fatal(err)
	}
}

// Рост выручки: за 30 дней 184 300 ₽ против 164 560 ₽ за прошлые 30 дней дают +12%. Цифры полосы считаются
// в копейках и целых процентах: живые подписки, новые, доля пробных в оплату, средний чек.
func TestOverviewGrowth(t *testing.T) {
	ctx := context.Background()
	e := newConsoleEnv(t)
	day := 24 * time.Hour
	at := func(d time.Time) { e.clock.Add(d.Add(12 * time.Hour).Sub(e.clock.Now())) }
	// Две подписки без пробного заведены 1 сентября: одна живёт оба периода, вторая создана 10 декабря.
	at(time.Date(2025, 9, 1, 0, 0, 0, 0, time.UTC))
	e.sub(t, 4001, time.Date(2025, 10, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC))
	e.sub(t, 4002, time.Date(2025, 12, 10, 0, 0, 0, 0, time.UTC), time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC))
	// Прошлый период (3 ноября - 2 декабря): 10 ноября четверо взяли пробный, один оплатил 164 560 ₽.
	at(time.Date(2025, 11, 10, 0, 0, 0, 0, time.UTC))
	e.trialPay(t, 5001, 16_456_000)
	for tg := int64(5002); tg <= 5004; tg++ {
		e.trialPay(t, tg, 0)
	}
	// Этот период (3 декабря - 1 января): 20 декабря трое взяли пробный, двое оплатили 100 000 ₽ и 84 300 ₽.
	at(time.Date(2025, 12, 20, 0, 0, 0, 0, time.UTC))
	e.trialPay(t, 6001, 10_000_000)
	e.trialPay(t, 6002, 8_430_000)
	e.trialPay(t, 6003, 0)
	// Сегодня ivan (пришёл в t0) берёт пробный.
	e.clock.Add(t0.Sub(e.clock.Now()))
	if _, err := e.c.Trial(ctx, e.user.ID); err != nil {
		t.Fatal(err)
	}

	o, err := e.c.Overview(ctx, core.AsActor(owner), core.PeriodMonth)
	if err != nil {
		t.Fatal(err)
	}
	if !o.From.Equal(janDay(2).Add(-30*day)) || !o.To.Equal(janDay(2)) || !o.PrevFrom.Equal(janDay(2).Add(-60*day)) {
		t.Errorf("границы: %v %v %v", o.PrevFrom, o.From, o.To)
	}
	wantNow := core.Figures{Revenue: 18_430_000, ActiveSubs: 3, NewUsers: 4, Trials: 4, TrialsPaid: 2, TrialPct: 50, HasTrialPct: true,
		Payments: 2, AvgCheck: 9_215_000}
	wantPrev := core.Figures{Revenue: 16_456_000, ActiveSubs: 1, NewUsers: 4, Trials: 4, TrialsPaid: 1, TrialPct: 25, HasTrialPct: true,
		Payments: 1, AvgCheck: 16_456_000}
	if o.Now != wantNow || o.Prev != wantPrev {
		t.Errorf("цифры:\n%+v\n%+v\nждали:\n%+v\n%+v", o.Now, o.Prev, wantNow, wantPrev)
	}
	if o.Revenue != (core.Change{Pct: 12, Has: true}) || o.ActiveSubs != (core.Change{Pct: 200, Has: true}) ||
		o.NewUsers != (core.Change{Pct: 0, Has: true}) || o.AvgCheck != (core.Change{Pct: -44, Has: true}) ||
		o.TrialDelta != 25 || !o.HasTrialDelta {
		t.Errorf("изменения: выручка %+v, подписки %+v, новые %+v, чек %+v, пробные %d %v",
			o.Revenue, o.ActiveSubs, o.NewUsers, o.AvgCheck, o.TrialDelta, o.HasTrialDelta)
	}
	if len(o.Days) != 30 || len(o.PrevDays) != 30 || o.Days[17] != 18_430_000 || o.PrevDays[7] != 16_456_000 {
		t.Errorf("по дням: %v\nпрошлые: %v", o.Days, o.PrevDays)
	}
	if len(o.Gateways) != 1 || o.Gateways[0] != (core.GatewayRevenue{Gateway: "manual", Title: "Перевод по реквизитам", Revenue: 18_430_000}) {
		t.Errorf("кассы: %+v", o.Gateways)
	}
}

// Подписка, которая жила на конец прошлого периода и истекла позже, считается живой в прошлом периоде: отток виден.
// Подписка, отключённая до своего срока (перенесена из панели отключённой), не считается ни сейчас, ни в прошлом периоде.
func TestOverviewActiveSubsCountsChurned(t *testing.T) {
	ctx := context.Background()
	e := newConsoleEnv(t)
	sep, feb := time.Date(2025, 9, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	e.sub(t, 4001, sep, time.Date(2025, 12, 20, 0, 0, 0, 0, time.UTC))
	e.sub(t, 4002, sep, feb)
	off := e.userOf(t, 4003)
	if err := e.st.Tx(ctx, func(tx core.Tx) error {
		_, err := tx.SaveSub(core.Subscription{UserID: off.ID, Status: core.SubExpired, Imported: true, CreatedAt: sep, UpdatedAt: sep, ExpiresAt: feb})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.ExpireDue(ctx); err != nil {
		t.Fatal(err)
	}
	o, err := e.c.Overview(ctx, core.AsActor(owner), core.PeriodMonth)
	if err != nil {
		t.Fatal(err)
	}
	if o.Prev.ActiveSubs != 2 || o.Now.ActiveSubs != 1 || o.ActiveSubs != (core.Change{Pct: -50, Has: true}) {
		t.Fatalf("живые подписки: было %d, сейчас %d, изменение %+v", o.Prev.ActiveSubs, o.Now.ActiveSubs, o.ActiveSubs)
	}
}

// Оплата, которой куплен сам платный пробный, не считается переходом пробного в оплату: корзина выдаёт пробный
// в тот же момент, что и зачисление. Оплата после начала пробного считается.
func TestOverviewPaidTrialPaymentIsNotConversion(t *testing.T) {
	ctx := context.Background()
	e := newTrialEnv(t, "paid")
	if out, err := e.buyTrial(t, "trial-key-000000010"); err != nil || out.Short == nil {
		t.Fatalf("без денег: %+v %v", out, err)
	}
	pay := func() {
		t.Helper()
		p, _, err := e.c.CreatePayment(ctx, e.user.ID, "manual", trialPrice)
		if err != nil {
			t.Fatal(err)
		}
		if err := e.c.ConfirmManual(ctx, core.AsActor(owner), p.ID); err != nil {
			t.Fatal(err)
		}
	}
	check := func(name string, paid int) {
		t.Helper()
		o, err := e.c.Overview(ctx, core.AsActor(owner), core.PeriodToday)
		if err != nil || o.Now.Trials != 1 || o.Now.TrialsPaid != paid {
			t.Fatalf("%s: пробных %d, из них в оплату %d (%v), ждали 1 и %d", name, o.Now.Trials, o.Now.TrialsPaid, err, paid)
		}
	}
	pay()
	if !e.sub(t).Trial {
		t.Fatal("после оплаты нет пробного")
	}
	check("оплата пробного", 0)
	e.clock.Add(time.Hour)
	pay()
	check("оплата после начала пробного", 1)
}

// Пояс с переходом на летнее время: у каждого дня своё смещение. 29 марта Берлин перешёл на летнее время, 31 марта
// неделя считает оплату дня перехода один раз, а сегодняшнюю в сегодняшнем дне.
func TestOverviewDSTKeepsToday(t *testing.T) {
	ctx := context.Background()
	e := newConsoleEnv(t)
	if err := e.cfg.Set("summary.tz", "Europe/Berlin"); err != nil {
		t.Fatal(err)
	}
	payAt := func(at time.Time, amount int64) {
		t.Helper()
		e.clock.Add(at.Sub(e.clock.Now()))
		if err := e.c.ConfirmManual(ctx, core.AsActor(owner), e.pending(t, 4001, amount).ID); err != nil {
			t.Fatal(err)
		}
	}
	payAt(time.Date(2026, 3, 29, 12, 0, 0, 0, time.UTC), 50000)
	payAt(time.Date(2026, 3, 31, 10, 0, 0, 0, time.UTC), 100000)
	o, err := e.c.Overview(ctx, core.AsActor(owner), core.PeriodWeek)
	if err != nil {
		t.Fatal(err)
	}
	if want := []int64{0, 0, 0, 0, 50000, 0, 100000}; o.Now.Revenue != 150000 || !slices.Equal(o.Days, want) {
		t.Fatalf("выручка %d, по дням %v, ждали 150000 и %v", o.Now.Revenue, o.Days, want)
	}
}

// У «сегодня» выручка разложена по местным часам: сегодня по текущий час, вчера весь день. 29 марта в Берлине часа
// с двух до трёх не было, 25 октября этот час повторился и складывается в один. У других периодов часов нет.
func TestOverviewHours(t *testing.T) {
	ctx := context.Background()
	e := newConsoleEnv(t)
	if err := e.cfg.Set("summary.tz", "Europe/Berlin"); err != nil {
		t.Fatal(err)
	}
	payAt := func(at time.Time, amount int64) {
		t.Helper()
		e.clock.Add(at.Sub(e.clock.Now()))
		if err := e.c.ConfirmManual(ctx, core.AsActor(owner), e.pending(t, 4001, amount).ID); err != nil {
			t.Fatal(err)
		}
	}
	check := func(name string, now, prev map[int]int64, hours int) {
		t.Helper()
		o, err := e.c.Overview(ctx, core.AsActor(owner), core.PeriodToday)
		if err != nil {
			t.Fatal(err)
		}
		wantNow, wantPrev := make([]int64, hours), make([]int64, 24)
		var sumNow, sumPrev int64
		for h, v := range now {
			wantNow[h], sumNow = v, sumNow+v
		}
		for h, v := range prev {
			wantPrev[h], sumPrev = v, sumPrev+v
		}
		if !slices.Equal(o.Hours, wantNow) || !slices.Equal(o.PrevHours, wantPrev) {
			t.Errorf("%s: часы %v и %v, ждали %v и %v", name, o.Hours, o.PrevHours, wantNow, wantPrev)
		}
		if o.Now.Revenue != sumNow || o.Prev.Revenue != sumPrev || !slices.Equal(o.Days, []int64{sumNow}) || !slices.Equal(o.PrevDays, []int64{sumPrev}) {
			t.Errorf("%s: выручка %d и %d, дни %v и %v", name, o.Now.Revenue, o.Prev.Revenue, o.Days, o.PrevDays)
		}
	}
	payAt(time.Date(2026, 3, 29, 0, 30, 0, 0, time.UTC), 10000) // 01:30
	payAt(time.Date(2026, 3, 29, 1, 30, 0, 0, time.UTC), 20000) // 03:30, часы уже переведены
	check("день перевода вперёд", map[int]int64{1: 10000, 3: 20000}, nil, 4)
	payAt(time.Date(2026, 3, 30, 9, 59, 0, 0, time.UTC), 30000) // 11:59
	check("следующий день", map[int]int64{11: 30000}, map[int]int64{1: 10000, 3: 20000}, 12)
	payAt(time.Date(2026, 10, 25, 0, 10, 0, 0, time.UTC), 40000) // 02:10 до перевода
	payAt(time.Date(2026, 10, 25, 1, 10, 0, 0, time.UTC), 50000) // 02:10 после перевода
	check("день перевода назад", map[int]int64{2: 90000}, nil, 3)

	o, err := e.c.Overview(ctx, core.AsActor(owner), core.PeriodWeek)
	if err != nil || o.Hours != nil || o.PrevHours != nil {
		t.Errorf("неделя: часы %v и %v (%v)", o.Hours, o.PrevHours, err)
	}
}

// Границы каждого периода по поясу summary.tz; без оплат и пробных изменений нет, неизвестный период отклоняется.
func TestOverviewPeriods(t *testing.T) {
	ctx := context.Background()
	msk := time.FixedZone("MSK", 3*3600)
	cases := []struct {
		period, tz   string
		from, prev   time.Time
		days         int
		wantNewUsers int
	}{
		{core.PeriodToday, "UTC", janDay(1), janDay(1).AddDate(0, 0, -1), 1, 1},
		{core.PeriodWeek, "UTC", janDay(2).AddDate(0, 0, -7), janDay(2).AddDate(0, 0, -14), 7, 1},
		{core.PeriodYear, "UTC", janDay(2).AddDate(0, 0, -365), janDay(2).AddDate(0, 0, -730), 365, 1},
		// t0 это 15:00 по Москве: сегодня с полуночи по Москве, 21:00 по UTC прошлого дня.
		{core.PeriodToday, "Europe/Moscow", time.Date(2026, 1, 1, 0, 0, 0, 0, msk), time.Date(2025, 12, 31, 0, 0, 0, 0, msk), 1, 1},
	}
	for _, tc := range cases {
		t.Run(tc.period+" "+tc.tz, func(t *testing.T) {
			e := newConsoleEnv(t)
			if err := e.cfg.Set("summary.tz", tc.tz); err != nil {
				t.Fatal(err)
			}
			o, err := e.c.Overview(ctx, core.AsActor(owner), tc.period)
			if err != nil {
				t.Fatal(err)
			}
			if !o.From.Equal(tc.from) || !o.PrevFrom.Equal(tc.prev) || !o.To.Equal(tc.from.AddDate(0, 0, tc.days)) || len(o.Days) != tc.days ||
				len(o.PrevDays) != tc.days {
				t.Errorf("границы: %v %v %v, дней %d и %d", o.PrevFrom, o.From, o.To, len(o.Days), len(o.PrevDays))
			}
			if o.Now.NewUsers != tc.wantNewUsers || o.Revenue.Has || o.AvgCheck.Has || o.Now.HasTrialPct || o.HasTrialDelta || o.NewUsers.Has ||
				slices.ContainsFunc(o.Days, func(v int64) bool { return v != 0 }) || o.Gateways != nil {
				t.Errorf("пустой период: %+v", o)
			}
		})
	}
	e := newConsoleEnv(t)
	if _, err := e.c.Overview(ctx, core.AsActor(owner), "month"); !errors.Is(err, core.ErrInvalid) {
		t.Errorf("неизвестный период: %v", err)
	}
	e.addHelper(t, 50, core.PermUsers)
	if _, err := e.c.Overview(ctx, core.AsActor(50), core.PeriodToday); !errors.Is(err, core.ErrForbidden) {
		t.Errorf("помощник без stats: %v", err)
	}
}
