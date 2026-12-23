package api

import (
	"net/http"

	"github.com/32-Enterprise/worker/core"
)

// AdminFigures это цифры сводки одного периода. Деньги в копейках, доли в целых процентах.
type AdminFigures struct {
	Revenue    int64 `json:"revenue"`     // оплачено за вычетом возвратов
	ActiveSubs int   `json:"active_subs"` // живые подписки на конец периода, у идущего на сейчас
	NewUsers   int   `json:"new_users"`
	Trials     int   `json:"trials"`      // взяли пробный период
	TrialsPaid int   `json:"trials_paid"` // из них оплатили до конца периода
	TrialPct   *int  `json:"trial_pct"`   // доля пробных в оплату, null без пробных
	Payments   int   `json:"payments"`    // оплаченных платежей
	AvgCheck   int64 `json:"avg_check"`   // средний чек, 0 без оплат
	UsersTotal int   `json:"users_total"` // всего абонентов на конец периода
	Blocked    int   `json:"blocked"`     // из них заблокировали бота
	Connected  int   `json:"connected"`   // из новых за период уже подключались к серверам
}

// AdminJoin это новые абоненты за день (у «сегодня» за час) и сколько из них уже подключались.
type AdminJoin struct {
	New       int `json:"new"`
	Connected int `json:"connected"`
}

// AdminSource это новые за период из одного источника: kind campaign (кампания campaign_id с названием name),
// referral (по приглашению) или none (без метки). Paid: из пришедших оплачивали до конца периода.
type AdminSource struct {
	Kind       string `json:"kind"`
	CampaignID int64  `json:"campaign_id"`
	Name       string `json:"name"`
	New        int    `json:"new"`
	Connected  int    `json:"connected"`
	Paid       int    `json:"paid"`
}

// AdminOverview это сводка за период (today, 7d, 30d, year) и прошлый период той же длины. Дни ГГГГ-ММ-ДД
// по поясу сводки, to и prev_to включительно. Days[i] это выручка дня from + i, PrevDays[i] дня prev_from + i.
// Изменения к прошлому периоду в целых процентах, null, если в прошлом периоде ноль; trial_delta в процентных
// пунктах, null без доли пробных в одном из периодов. Joins[i] это новые абоненты дня from + i, у «сегодня»
// (hourly) часа i от полуночи; PrevJoins так же от prev_from. Sources: откуда пришли новые за период, больше
// пришедших выше, без метки последним.
type AdminOverview struct {
	Period        string                `json:"period"`
	From          string                `json:"from"`
	To            string                `json:"to"`
	PrevFrom      string                `json:"prev_from"`
	PrevTo        string                `json:"prev_to"`
	Days          []int64               `json:"days"`
	PrevDays      []int64               `json:"prev_days"`
	Gateways      []AdminGatewayRevenue `json:"gateways"`
	Joins         []AdminJoin           `json:"joins"`
	PrevJoins     []AdminJoin           `json:"prev_joins"`
	Hourly        bool                  `json:"hourly"`
	Sources       []AdminSource         `json:"sources"`
	Now           AdminFigures          `json:"now"`
	Prev          AdminFigures          `json:"prev"`
	RevenuePct    *int                  `json:"revenue_pct"`
	ActiveSubsPct *int                  `json:"active_subs_pct"`
	NewUsersPct   *int                  `json:"new_users_pct"`
	AvgCheckPct   *int                  `json:"avg_check_pct"`
	TrialDelta    *int                  `json:"trial_delta"`
}

func figuresDTO(f core.Figures) AdminFigures {
	out := AdminFigures{Revenue: f.Revenue, ActiveSubs: f.ActiveSubs, NewUsers: f.NewUsers, Trials: f.Trials, TrialsPaid: f.TrialsPaid,
		Payments: f.Payments, AvgCheck: f.AvgCheck, UsersTotal: f.UsersTotal, Blocked: f.Blocked, Connected: f.Connected}
	if f.HasTrialPct {
		out.TrialPct = &f.TrialPct
	}
	return out
}

func changePct(c core.Change) *int {
	if !c.Has {
		return nil
	}
	return &c.Pct
}

func (a *adminAPI) overviewGet(_ http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	o, err := a.d.Core.Overview(r.Context(), ad.Actor, r.URL.Query().Get("period"))
	if err != nil {
		return nil, err
	}
	out := AdminOverview{Period: o.Period, From: o.From.Format(dayLayout), To: o.To.AddDate(0, 0, -1).Format(dayLayout),
		PrevFrom: o.PrevFrom.Format(dayLayout), PrevTo: o.From.AddDate(0, 0, -1).Format(dayLayout),
		Days: append([]int64{}, o.Days...), PrevDays: append([]int64{}, o.PrevDays...), Gateways: make([]AdminGatewayRevenue, 0, len(o.Gateways)),
		Now: figuresDTO(o.Now), Prev: figuresDTO(o.Prev), RevenuePct: changePct(o.Revenue), ActiveSubsPct: changePct(o.ActiveSubs),
		NewUsersPct: changePct(o.NewUsers), AvgCheckPct: changePct(o.AvgCheck)}
	if o.HasTrialDelta {
		out.TrialDelta = &o.TrialDelta
	}
	out.Joins, out.PrevJoins, out.Hourly, out.Sources = joinsDTO(o.Joins), joinsDTO(o.PrevJoins), o.Hourly, sourcesDTO(o.Sources)
	for _, g := range o.Gateways {
		out.Gateways = append(out.Gateways, AdminGatewayRevenue{Gateway: g.Gateway, Title: g.Title, Revenue: g.Revenue})
	}
	return out, nil
}

func joinsDTO(js []core.Join) []AdminJoin {
	out := make([]AdminJoin, 0, len(js))
	for _, j := range js {
		out = append(out, AdminJoin{New: j.New, Connected: j.Connected})
	}
	return out
}

func sourcesDTO(in []core.Source) []AdminSource {
	out := make([]AdminSource, 0, len(in))
	for _, src := range in {
		kind := "none"
		switch {
		case src.CampaignID != 0:
			kind = "campaign"
		case src.Referral:
			kind = "referral"
		}
		out = append(out, AdminSource{Kind: kind, CampaignID: src.CampaignID, Name: src.Name, New: src.New,
			Connected: src.Connected, Paid: src.Paid})
	}
	return out
}
