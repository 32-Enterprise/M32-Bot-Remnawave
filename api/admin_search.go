package api

import (
	"net/http"
)

// AdminSearch это ответ поиска по всей админке, не больше 8 в каждом виде. Вида нет в ответе, если ничего
// не нашли, вид не искали (запрос @ник или #номер) или у админа нет права на него.
type AdminSearch struct {
	Users     []AdminUserRow  `json:"users,omitempty"`
	Payments  []AdminPayment  `json:"payments,omitempty"`
	Promos    []AdminPromo    `json:"promos,omitempty"`
	Campaigns []AdminCampaign `json:"campaigns,omitempty"`
}

func (a *adminAPI) searchGet(_ http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	res, err := a.d.Core.AdminSearch(r.Context(), ad.Actor, r.URL.Query().Get("q"))
	if err != nil {
		return nil, err
	}
	var out AdminSearch
	for _, row := range res.Users {
		out.Users = append(out.Users, userRowDTO(row))
	}
	for _, p := range res.Payments {
		out.Payments = append(out.Payments, paymentDTO(p))
	}
	for _, p := range res.Promos {
		out.Promos = append(out.Promos, a.promoDTO(p))
	}
	for _, c := range res.Campaigns {
		out.Campaigns = append(out.Campaigns, a.campaignDTO(c))
	}
	return out, nil
}
