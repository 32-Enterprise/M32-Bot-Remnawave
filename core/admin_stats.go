package core

import (
	"context"
	"sort"
	"time"
)

// maxStatsDays это самый длинный период сводки: на большой базе дольше считать нечего, а смотреть полгода по дням незачем.
const maxStatsDays = 90

// DayStat это выручка одного дня за вычетом возвратов этого дня.
type DayStat struct {
	Day      time.Time
	Gross    int64 // оплачено
	Refunded int64 // возвращено в этот день
	Revenue  int64 // Gross - Refunded
}

// GatewayRevenue это выручка кассы за период за вычетом возвратов.
type GatewayRevenue struct {
	Gateway string
	Title   string // название кассы для абонента, как в платежах
	Revenue int64
}

// Stats это сводка за период.
type Stats struct {
	From, To   time.Time
	Days       []DayStat
	Gateways   []GatewayRevenue
	Revenue    int64 // всего за период, копейки
	NewUsers   int
	Trials     int
	FirstPaid  int
	ActiveSubs int // на конец периода (или на сейчас, если период ещё идёт)
	StuckTasks int
	StuckUsers []int64 // абоненты, у которых зависла задача: панель, уведомление, письмо, отмена автоплатежа звёздами
	Pay        PaySummary
}

// Stats считает сводку за период [from, to): выручку по дням и кассам (зачисленные платежи за вычетом возвратов,
// копейки), новых абонентов, взятые пробные периоды, оплативших впервые, активные подписки на конец периода
// и зависшие задачи очереди. Нужно право stats. Период до 90 дней, иначе ErrPeriodTooLong и ничего не считается.
// Дни считаются в часовом поясе from.
func (c *Core) Stats(ctx context.Context, actor Actor, from, to time.Time) (Stats, error) {
	if _, err := c.readAs(ctx, actor, PermStats, "stats.get"); err != nil {
		return Stats{From: from, To: to}, err
	}
	return c.stats(ctx, from, to)
}

// stats считает сводку без проверки права: её зовут Stats и итог дня, который идёт не от имени админа.
func (c *Core) stats(ctx context.Context, from, to time.Time) (Stats, error) {
	st := Stats{From: from, To: to}
	if !to.After(from) {
		return st, ErrInvalid
	}
	if to.Sub(from) > maxStatsDays*24*time.Hour {
		return st, ErrPeriodTooLong
	}
	data, err := c.store.StatsData(ctx, statsQuery(from, to, c.clock.Now()))
	if err != nil {
		return st, err
	}
	st.NewUsers, st.Trials, st.FirstPaid, st.ActiveSubs = data.NewUsers, data.Trials, data.FirstPaid, data.ActiveSubs
	st.StuckTasks, st.StuckUsers = data.StuckTasks, data.StuckUsers
	if st.Pay, err = c.payPeriods(ctx, from, to); err != nil {
		return st, err
	}
	var byGateway map[string]int64
	st.Days, byGateway = foldDays(data, from, to)
	for _, d := range st.Days {
		st.Revenue += d.Revenue
	}
	st.Gateways = c.gatewayRevenue(byGateway)
	return st, nil
}

// statsQuery это запрос сводки за [from, to) на момент now: активные подписки на конец периода или на сейчас,
// если период ещё идёт; дни по часовому поясу from.
func statsQuery(from, to, now time.Time) StatsQuery {
	at := now
	if to.Before(now) {
		at = to
	}
	return StatsQuery{From: from, To: to, At: at, Now: now, StuckBefore: now.Add(-stuckAfter), Zones: zoneSpans(from, to)}
}

// zoneSpans делит период [from, to) на части с одним смещением пояса from от UTC.
func zoneSpans(from, to time.Time) []ZoneSpan {
	var out []ZoneSpan
	for t := from; t.Before(to); {
		_, off := t.Zone()
		out = append(out, ZoneSpan{From: t, OffsetSec: off})
		_, end := t.ZoneBounds()
		if !end.After(t) {
			break // смещение больше не меняется
		}
		t = end
	}
	return out
}

// localDay это номер местного дня момента t в его поясе: (unix + смещение в этот момент) / 86400.
func localDay(t time.Time) int64 {
	_, off := t.Zone()
	return (t.Unix() + int64(off)) / 86400
}

// foldDays раскладывает суммы хранилища по дням периода [from, to) и считает выручку касс за период.
// Дни считаются в часовом поясе from, у каждого дня своё смещение.
func foldDays(data StatsData, from, to time.Time) ([]DayStat, map[string]int64) {
	var days []DayStat
	byGateway := map[string]int64{}
	for i := 0; from.AddDate(0, 0, i).Before(to); i++ {
		day := from.AddDate(0, 0, i)
		key := localDay(day)
		days = append(days, foldSlot(data, key, day, byGateway))
	}
	return days, byGateway
}

// foldHours раскладывает суммы запроса по часам на 24 местных часа дня from и считает выручку касс за этот день.
// Час, повторённый при переводе часов назад, складывается в один, пропущенный остаётся нулём.
func foldHours(data StatsData, from time.Time) ([]DayStat, map[string]int64) {
	byGateway := map[string]int64{}
	hours := make([]DayStat, 24)
	first := localDay(from) * 24
	for h := range hours {
		hours[h] = foldSlot(data, first+int64(h), from, byGateway)
	}
	return hours, byGateway
}

// foldSlot складывает оплаты и возвраты одного дня или часа и добавляет их к выручке касс.
func foldSlot(data StatsData, key int64, day time.Time, byGateway map[string]int64) DayStat {
	d := DayStat{Day: day}
	for gw, v := range data.Paid[key] {
		d.Gross += v
		byGateway[gw] += v
	}
	for gw, v := range data.Refunded[key] {
		d.Refunded += v
		byGateway[gw] -= v
	}
	d.Revenue = d.Gross - d.Refunded
	return d
}

// gatewayRevenue это выручка касс по порядку имён с названиями касс.
func (c *Core) gatewayRevenue(byGateway map[string]int64) []GatewayRevenue {
	var out []GatewayRevenue
	for gw, v := range byGateway {
		out = append(out, GatewayRevenue{Gateway: gw, Title: c.gatewayTitle(gw), Revenue: v})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Gateway < out[j].Gateway })
	return out
}
