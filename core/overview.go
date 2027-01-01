package core

import (
	"context"
	"time"
)

// Периоды сводки. Период кончается концом сегодняшнего дня по поясу summary.tz, прошлый период той же длины
// идёт сразу перед ним: у «сегодня» это вчера.
const (
	PeriodToday = "today"
	PeriodWeek  = "7d"
	PeriodMonth = "30d"
	PeriodYear  = "year"
)

// periodDays это длина периода сводки в днях.
var periodDays = map[string]int{PeriodToday: 1, PeriodWeek: 7, PeriodMonth: 30, PeriodYear: 365}

// periodSpan это границы периода сводки [from, to) на момент now в поясе сводки: сегодняшний день и дни перед ним.
// Неизвестный период: ok false.
func (c *Core) periodSpan(period string, now time.Time) (from, to time.Time, ok bool) {
	days, ok := periodDays[period]
	if !ok {
		return from, to, false
	}
	today := now.In(c.Location())
	to = time.Date(today.Year(), today.Month(), today.Day()+1, 0, 0, 0, 0, today.Location())
	return to.AddDate(0, 0, -days), to, true
}

// Figures это цифры сводки за один период. Деньги в копейках, доли в целых процентах.
type Figures struct {
	Revenue     int64 // оплачено за вычетом возвратов
	ActiveSubs  int   // живые подписки на конец периода, у идущего периода на сейчас
	NewUsers    int
	Trials      int  // взяли пробный период
	TrialsPaid  int  // из них оплатили после начала пробного и до конца периода
	TrialPct    int  // доля пробных в оплату
	HasTrialPct bool // ложно, если пробных не было и делить не на что
	Payments    int  // оплаченных платежей, и позже возвращённых тоже
	AvgCheck    int64
}

// Change это изменение цифры к прошлому периоду в целых процентах. Has ложно, если в прошлом периоде был ноль
// или меньше: процент от него ничего не говорит.
type Change struct {
	Pct int
	Has bool
}

// Overview это цифры сводки за период и за прошлый период той же длины.
type Overview struct {
	Period   string
	From, To time.Time // период [From, To)
	PrevFrom time.Time // прошлый период [PrevFrom, From)
	// Days и PrevDays это выручка по дням для графика: Days[i] за день From + i, PrevDays[i] за день PrevFrom + i.
	Days, PrevDays []int64
	// Hours и PrevHours это выручка по местным часам, только у «сегодня»: сегодня по текущий час, вчера все 24.
	Hours, PrevHours []int64
	Gateways         []GatewayRevenue // выручка касс за период
	Now, Prev        Figures
	Revenue          Change
	ActiveSubs       Change
	NewUsers         Change
	AvgCheck         Change
	// TrialDelta это разница доли пробных в оплату в процентных пунктах; HasTrialDelta ложно без доли в одном из периодов.
	TrialDelta    int
	HasTrialDelta bool
}

// Overview считает цифры сводки за период (сегодня, 7 дней, 30 дней, год) и за прошлый период той же длины:
// выручку с графиком по дням (у сегодня и по часам), выручку касс, живые подписки, новых, долю пробных в оплату и средний чек
// с изменением к прошлому периоду. Нужно право stats. Неизвестный период: ErrInvalid.
func (c *Core) Overview(ctx context.Context, actor Actor, period string) (Overview, error) {
	o := Overview{Period: period}
	if _, err := c.readAs(ctx, actor, PermStats, "stats.overview"); err != nil {
		return o, err
	}
	now := c.clock.Now()
	from, to, ok := c.periodSpan(period, now)
	if !ok {
		return o, ErrInvalid
	}
	o.From, o.To = from, to
	o.PrevFrom = o.From.AddDate(0, 0, -periodDays[period])
	cur, err := c.figures(ctx, o.From, o.To, now)
	if err != nil {
		return o, err
	}
	prev, err := c.figures(ctx, o.PrevFrom, o.From, now)
	if err != nil {
		return o, err
	}
	o.Now, o.Prev, o.Days, o.PrevDays, o.Gateways = cur.f, prev.f, cur.days, prev.days, c.gatewayRevenue(cur.byGateway)
	if period == PeriodToday {
		o.Hours, o.PrevHours = cur.hours[:now.In(from.Location()).Hour()+1], prev.hours
	}
	o.Revenue = change(cur.f.Revenue, prev.f.Revenue)
	o.ActiveSubs = change(int64(cur.f.ActiveSubs), int64(prev.f.ActiveSubs))
	o.NewUsers = change(int64(cur.f.NewUsers), int64(prev.f.NewUsers))
	o.AvgCheck = change(cur.f.AvgCheck, prev.f.AvgCheck)
	if cur.f.HasTrialPct && prev.f.HasTrialPct {
		o.TrialDelta, o.HasTrialDelta = cur.f.TrialPct-prev.f.TrialPct, true
	}
	return o, nil
}

// periodFigures это цифры одного периода, выручка по дням, у одного дня и по часам, и выручка касс.
type periodFigures struct {
	f         Figures
	days      []int64
	hours     []int64
	byGateway map[string]int64
}

// figures считает цифры периода [from, to) на момент now.
func (c *Core) figures(ctx context.Context, from, to, now time.Time) (periodFigures, error) {
	q := statsQuery(from, to, now)
	q.Hourly = from.AddDate(0, 0, 1).Equal(to)
	data, err := c.store.StatsData(ctx, q)
	if err != nil {
		return periodFigures{}, err
	}
	var slots []DayStat
	var out periodFigures
	if q.Hourly {
		slots, out.byGateway = foldHours(data, from)
	} else {
		slots, out.byGateway = foldDays(data, from, to)
	}
	f := Figures{ActiveSubs: data.ActiveSubs, NewUsers: data.NewUsers, Trials: data.Trials, TrialsPaid: data.TrialsPaid, Payments: data.PaidCount}
	var gross int64
	for _, d := range slots {
		out.days = append(out.days, d.Revenue)
		f.Revenue += d.Revenue
		gross += d.Gross
	}
	if q.Hourly {
		out.hours, out.days = out.days, []int64{f.Revenue}
	}
	if f.Payments > 0 {
		f.AvgCheck = roundDiv(gross, int64(f.Payments))
	}
	if f.Trials > 0 {
		f.TrialPct, f.HasTrialPct = int(roundDiv(int64(f.TrialsPaid)*100, int64(f.Trials))), true
	}
	out.f = f
	return out, nil
}

// change это изменение now к prev в целых процентах с округлением к ближайшему.
func change(now, prev int64) Change {
	if prev <= 0 {
		return Change{}
	}
	return Change{Pct: int(roundDiv((now-prev)*100, prev)), Has: true}
}

// roundDiv делит a на положительное b с округлением к ближайшему, половину от нуля.
func roundDiv(a, b int64) int64 {
	if a < 0 {
		return -((-a*2 + b) / (b * 2))
	}
	return (a*2 + b) / (b * 2)
}
