package api

import (
	"net/http"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// AdminCampaign это рекламная кампания со ссылкой для бота.
type AdminCampaign struct {
	ID             int64     `json:"id"`
	Code           string    `json:"code"`
	Name           string    `json:"name"`
	PartnerPercent int       `json:"partner_percent"`
	Active         bool      `json:"active"`
	CreatedAt      time.Time `json:"created_at"`
	// Link это t.me/<бот>?start=c_<код>. Пусто, пока бот не узнал своё имя.
	Link string `json:"link"`
}

// AdminCampaignList это кампании, новые первыми.
type AdminCampaignList struct {
	Items []AdminCampaign `json:"items"`
}

// AdminCampaignReport это отчёт кампании за период. Revenue и PartnerShare в копейках. Доля партнёра это расчётная
// цифра выручка × процент, выплаты делаются вручную.
type AdminCampaignReport struct {
	Campaign     AdminCampaign `json:"campaign"`
	From         string        `json:"from"`
	To           string        `json:"to"`
	Hits         int           `json:"hits"`
	New          int           `json:"new_users"`
	Trials       int           `json:"trials"`
	Payments     int           `json:"payments"`
	Revenue      int64         `json:"revenue"`
	PartnerShare int64         `json:"partner_share"`
}

func (a *adminAPI) campaignDTO(c core.Campaign) AdminCampaign {
	link := ""
	if a.d.Bot != nil {
		if name := a.d.Bot(); name != "" {
			link = "https://t.me/" + name + "?start=c_" + c.Code
		}
	}
	return AdminCampaign{ID: c.ID, Code: c.Code, Name: c.Name, PartnerPercent: c.PartnerPercent, Active: c.Active,
		CreatedAt: c.CreatedAt, Link: link}
}

func (a *adminAPI) campaignsList(_ http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	list, err := a.d.Core.Campaigns(r.Context(), ad.Admin.TgID)
	if err != nil {
		return nil, err
	}
	out := AdminCampaignList{Items: make([]AdminCampaign, 0, len(list))}
	for _, c := range list {
		out.Items = append(out.Items, a.campaignDTO(c))
	}
	return out, nil
}

// campaignSave создаёт кампанию (адрес без id) или меняет название, долю и признак «включена». Код не меняется.
func (a *adminAPI) campaignSave(w http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	var in struct {
		Code           string `json:"code"`
		Name           string `json:"name"`
		PartnerPercent int    `json:"partner_percent"`
		Active         *bool  `json:"active"`
	}
	if err := Decode(w, r, &in); err != nil {
		return nil, err
	}
	c := core.Campaign{Code: in.Code, Name: in.Name, PartnerPercent: in.PartnerPercent, Active: in.Active == nil || *in.Active}
	if r.PathValue("id") != "" {
		id, err := pathID(r)
		if err != nil {
			return nil, err
		}
		c.ID = id
	}
	saved, err := a.d.Core.SaveCampaign(r.Context(), ad.Admin.TgID, c)
	if err != nil {
		return nil, err
	}
	return a.campaignDTO(saved), nil
}

// campaignReport считает кампанию за период ?from=&to= (даты включительно, по умолчанию последние 7 дней).
func (a *adminAPI) campaignReport(_ http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	id, err := pathID(r)
	if err != nil {
		return nil, err
	}
	loc := a.loc()
	now := time.Now().In(loc)
	if a.s.deps.Now != nil {
		now = a.s.deps.Now().In(loc)
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	from, to := today.AddDate(0, 0, -6), today
	q := r.URL.Query()
	if raw := q.Get("from"); raw != "" {
		if from, err = time.ParseInLocation(dayLayout, raw, loc); err != nil {
			return nil, core.ErrInvalid
		}
	}
	if raw := q.Get("to"); raw != "" {
		if to, err = time.ParseInLocation(dayLayout, raw, loc); err != nil {
			return nil, core.ErrInvalid
		}
	}
	rep, err := a.d.Core.CampaignReport(r.Context(), ad.Admin.TgID, id, from, to.AddDate(0, 0, 1)) // «по» включает весь день
	if err != nil {
		return nil, err
	}
	return AdminCampaignReport{Campaign: a.campaignDTO(rep.Campaign), From: from.Format(dayLayout), To: to.Format(dayLayout),
		Hits: rep.Hits, New: rep.New, Trials: rep.Trials, Payments: rep.Payments, Revenue: rep.Revenue,
		PartnerShare: rep.PartnerShare}, nil
}
