package core

import (
	"cmp"
	"context"
	"slices"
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
	UsersTotal  int // всего абонентов на конец периода
	Blocked     int // из них заблокировали бота
	Connected   int // из новых за период уже подключались к серверам
}

// Join это новые абоненты за день (или час) и сколько из них уже подключались к серверам.
type Join struct {
	New, Connected int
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
	Gateways       []GatewayRevenue // выручка касс за период
	// Joins и PrevJoins это новые абоненты по дням периода, у «сегодня» по часам (Hourly): Joins[i] за день
	// (час) From + i, PrevJoins[i] за день (час) PrevFrom + i.
	Joins, PrevJoins []Join
	Hourly           bool
	// Sources это откуда пришли новые за период: сначала больше пришедших, без метки последним.
	Sources    []Source
	Now, Prev  Figures
	Revenue    Change
	ActiveSubs Change
	NewUsers   Change
	AvgCheck   Change
	// TrialDelta это разница доли пробных в оплату в процентных пунктах; HasTrialDelta ложно без доли в одном из периодов.
	TrialDelta    int
	HasTrialDelta bool
}

// Overview считает цифры сводки за период (сегодня, 7 дней, 30 дней, год) и за прошлый период той же длины:
// выручку с графиком по дням, выручку касс, живые подписки, новых, долю пробных в оплату и средний чек
// с изменением к прошлому периоду. Нужно право stats. Неизвестный период: ErrInvalid.
func (c *Core) Overview(ctx context.Context, actor Actor, period string) (Overview, error) {
	o := Overview{Period: period}
	if _, err := c.readAs(ctx, actor, PermStats, "stats.overview"); err != nil {
		return o, err
	}
	days, ok := periodDays[period]
	if !ok {
		return o, ErrInvalid
	}
	now := c.clock.Now()
	today := now.In(c.Location())
	o.To = time.Date(today.Year(), today.Month(), today.Day()+1, 0, 0, 0, 0, today.Location())
	o.From = o.To.AddDate(0, 0, -days)
	o.PrevFrom = o.From.AddDate(0, 0, -days)
	cur, err := c.figures(ctx, o.From, o.To, now)
	if err != nil {
		return o, err
	}
	prev, err := c.figures(ctx, o.PrevFrom, o.From, now)
	if err != nil {
		return o, err
	}
	o.Now, o.Prev, o.Days, o.PrevDays, o.Gateways = cur.f, prev.f, cur.days, prev.days, c.gatewayRevenue(cur.byGateway)
	o.Joins, o.PrevJoins, o.Hourly, o.Sources = cur.joins, prev.joins, days == 1, cur.sources
	o.Revenue = change(cur.f.Revenue, prev.f.Revenue)
	o.ActiveSubs = change(int64(cur.f.ActiveSubs), int64(prev.f.ActiveSubs))
	o.NewUsers = change(int64(cur.f.NewUsers), int64(prev.f.NewUsers))
	o.AvgCheck = change(cur.f.AvgCheck, prev.f.AvgCheck)
	if cur.f.HasTrialPct && prev.f.HasTrialPct {
		o.TrialDelta, o.HasTrialDelta = cur.f.TrialPct-prev.f.TrialPct, true
	}
	return o, nil
}

// periodFigures это цифры одного периода, выручка по дням и выручка касс.
type periodFigures struct {
	f         Figures
	days      []int64
	joins     []Join
	sources   []Source
	byGateway map[string]int64
}

// figures считает цифры периода [from, to) на момент now.
func (c *Core) figures(ctx context.Context, from, to, now time.Time) (periodFigures, error) {
	data, err := c.store.StatsData(ctx, statsQuery(from, to, now))
	if err != nil {
		return periodFigures{}, err
	}
	days, byGateway := foldDays(data, from, to)
	out := periodFigures{byGateway: byGateway, days: make([]int64, 0, len(days))}
	f := Figures{ActiveSubs: data.ActiveSubs, NewUsers: data.NewUsers, Trials: data.Trials, TrialsPaid: data.TrialsPaid, Payments: data.PaidCount,
		UsersTotal: data.UsersTotal, Blocked: data.Blocked}
	out.joins, out.sources = foldJoins(data.Joins, from, to), sortSources(data.Sources)
	for _, j := range data.Joins {
		f.Connected += j.Connected
	}
	var gross int64
	for _, d := range days {
		out.days = append(out.days, d.Revenue)
		f.Revenue += d.Revenue
		gross += d.Gross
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

// foldJoins раскладывает новых по часам хранилища на дни периода [from, to), а у периода в один день на 24 часа.
// Дни и часы считаются в часовом поясе from.
func foldJoins(byHour map[int64]Join, from, to time.Time) []Join {
	_, offset := from.Zone()
	first := (from.Unix() + int64(offset)) / 3600
	hours := int((to.Unix() - from.Unix()) / 3600)
	per := 24
	if hours <= 24 {
		per = 1
	}
	out := make([]Join, (hours+per-1)/per)
	for hour, j := range byHour {
		i := int(hour-first) / per
		if hour < first || i >= len(out) {
			continue
		}
		out[i].New += j.New
		out[i].Connected += j.Connected
	}
	return out
}

// Source это новые за период из одного источника. Кампания с номером CampaignID, иначе по приглашению (Referral)
// или без метки: пришли сами, по ссылке без кампании или из рекламы без своей ссылки.
type Source struct {
	CampaignID int64
	Name       string // название кампании
	Referral   bool
	New        int
	Connected  int // из них уже подключались к серверам
	Paid       int // из них оплачивали до конца периода
}

// sortSources ставит источники по числу пришедших, при равенстве кампании по номеру, потом приглашения,
// а «без метки» всегда последним: его смотрят как остаток.
func sortSources(in []Source) []Source {
	out := slices.Clone(in)
	none := func(s Source) bool { return s.CampaignID == 0 && !s.Referral }
	slices.SortFunc(out, func(a, b Source) int {
		if none(a) != none(b) {
			if none(a) {
				return 1
			}
			return -1
		}
		if a.New != b.New {
			return b.New - a.New
		}
		if a.Referral != b.Referral {
			if a.Referral {
				return 1
			}
			return -1
		}
		return cmp.Compare(a.CampaignID, b.CampaignID)
	})
	return out
}
