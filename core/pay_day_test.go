package core_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// payIDs отдаёт номера платежей страницы списка по порядку.
func payIDs(t *testing.T, e *consoleEnv, f core.PaymentFilter, cursor int64) []int64 {
	t.Helper()
	page, err := e.c.Payments(context.Background(), core.AsActor(owner), f, cursor)
	if err != nil {
		t.Fatal(err)
	}
	var out []int64
	for _, r := range page.Items {
		out = append(out, r.Payment.ID)
	}
	return out
}

func (e *consoleEnv) confirm(t *testing.T, id int64) {
	t.Helper()
	if err := e.c.ConfirmPayment(context.Background(), core.AsActor(owner), id); err != nil {
		t.Fatal(err)
	}
}

// Ручной перевод создан вечером, подтверждён утром: список «Платежей» за сегодня и цифра «Оплаты» сводки
// за сегодня считают его одинаково, по дню оплаты.
func TestPaymentsDayByPaidAt(t *testing.T) {
	ctx := context.Background()
	e := newConsoleEnv(t)
	e.clock.Add(9 * time.Hour) // 21:00
	p := e.pending(t, 3001, 25000)
	e.clock.Add(13 * time.Hour) // 10:00 следующего дня
	e.confirm(t, p.ID)
	now := e.clock.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	o, err := e.c.Overview(ctx, core.AsActor(owner), core.PeriodToday)
	if err != nil || o.Now.Payments != 1 {
		t.Fatalf("сводка за сегодня: %d %v", o.Now.Payments, err)
	}
	for _, f := range []core.PaymentFilter{{From: today}, {Period: core.PeriodToday}} {
		if got := payIDs(t, e, f, 0); !slices.Equal(got, []int64{p.ID}) {
			t.Fatalf("список за сегодня %+v: %v", f, got)
		}
	}
}

// Период списка платежей режется по поясу сводки, как у сводки: оплата в 23:30 по Москве во вчерашнем дне,
// в 00:30 уже в сегодняшнем. День строки и «сегодня» тоже по поясу сводки.
func TestPaymentsPeriodInSummaryZone(t *testing.T) {
	ctx := context.Background()
	e := newConsoleEnv(t)
	if err := e.cfg.Set("summary.tz", "Europe/Moscow"); err != nil {
		t.Fatal(err)
	}
	e.clock.Add(8*time.Hour + 30*time.Minute) // 20:30 UTC, 23:30 по Москве
	late := e.pending(t, 3001, 10000)
	e.confirm(t, late.ID)
	e.clock.Add(time.Hour) // 00:30 по Москве следующего дня
	early := e.pending(t, 3002, 20000)
	e.confirm(t, early.ID)
	o, err := e.c.Overview(ctx, core.AsActor(owner), core.PeriodToday)
	if err != nil || o.Now.Payments != 1 {
		t.Fatalf("сводка за сегодня: %d %v", o.Now.Payments, err)
	}
	if got := payIDs(t, e, core.PaymentFilter{Period: core.PeriodToday}, 0); !slices.Equal(got, []int64{early.ID}) {
		t.Fatalf("список за сегодня: %v", got)
	}
	page, err := e.c.Payments(ctx, core.AsActor(owner), core.PaymentFilter{Period: core.PeriodWeek}, 0)
	if err != nil || len(page.Items) != 2 {
		t.Fatalf("список за неделю: %+v %v", page.Items, err)
	}
	day := func(at time.Time) string { return at.Format("2006-01-02") }
	if day(page.Today) != "2026-01-02" || day(page.Items[0].At) != "2026-01-02" || day(page.Items[1].At) != "2026-01-01" {
		t.Fatalf("дни: сегодня %v, строки %v и %v", page.Today, page.Items[0].At, page.Items[1].At)
	}
	if _, err := e.c.Payments(ctx, core.AsActor(owner), core.PaymentFilter{Period: "неделя"}, 0); err == nil {
		t.Fatal("неизвестный период принят")
	}
}

// Список платежей идёт по времени платежа: оплаченный позже создания встаёт в момент оплаты. Курсор следующей
// страницы держит время и номер последней строки, и строка, оплаченная после выдачи страницы, не повторяется.
func TestPaymentsByPayTime(t *testing.T) {
	e := newConsoleEnv(t)
	first := e.pending(t, 3001, 10000)
	e.clock.Add(time.Hour)
	second := e.pending(t, 3002, 20000)
	e.confirm(t, second.ID)
	e.clock.Add(time.Hour)
	third := e.pending(t, 3003, 30000)
	e.clock.Add(time.Hour)
	e.confirm(t, first.ID)
	if got := payIDs(t, e, core.PaymentFilter{}, 0); !slices.Equal(got, []int64{first.ID, third.ID, second.ID}) {
		t.Fatalf("порядок: %v", got)
	}
	// Страница кончилась на третьем, ждущем: дальше второй, по времени из курсора и по времени самого платежа.
	at := third.CreatedAt
	if got := payIDs(t, e, core.PaymentFilter{AfterAt: at}, third.ID); !slices.Equal(got, []int64{second.ID}) {
		t.Fatalf("после третьего по курсору: %v", got)
	}
	if got := payIDs(t, e, core.PaymentFilter{}, third.ID); !slices.Equal(got, []int64{second.ID}) {
		t.Fatalf("после третьего по его времени: %v", got)
	}
	// Третий оплачен после того, как страница ушла: курсор со временем страницы не возвращает первый ещё раз.
	e.clock.Add(time.Hour)
	e.confirm(t, third.ID)
	if got := payIDs(t, e, core.PaymentFilter{AfterAt: at}, third.ID); !slices.Equal(got, []int64{second.ID}) {
		t.Fatalf("после оплаченного третьего: %v", got)
	}
}
