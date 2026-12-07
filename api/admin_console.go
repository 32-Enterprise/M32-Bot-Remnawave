package api

import (
	"net/http"
)

// AdminMenu это живое состояние пунктов меню. null значит, что у админа нет права на экран пункта.
type AdminMenu struct {
	PendingPayments  *int             `json:"pending_payments"` // Деньги: платежи в ожидании ответа кассы
	Gateways         *AdminGatewaysOn `json:"gateways"`         // Кассы: включено из всех
	ActiveSubs       *int             `json:"active_subs"`      // Абоненты: живые подписки, пробные тоже
	BroadcastRunning *bool            `json:"broadcast_running"`
	MiniApp          *bool            `json:"miniapp"` // бот в режиме Mini App
	Maintenance      *bool            `json:"maintenance"`
}

// AdminGatewaysOn это сколько касс включено из всех подключённых.
type AdminGatewaysOn struct {
	On  int `json:"on"`
	All int `json:"all"`
}

func (a *adminAPI) menuGet(_ http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	m, err := a.d.Core.MenuState(r.Context(), ad.Actor)
	if err != nil {
		return nil, err
	}
	out := AdminMenu{PendingPayments: m.PendingPays, ActiveSubs: m.ActiveSubs, BroadcastRunning: m.Broadcast, MiniApp: m.MiniApp,
		Maintenance: m.Maintenance}
	if g := m.Gateways; g != nil {
		out.Gateways = &AdminGatewaysOn{On: g.On, All: g.All}
	}
	return out, nil
}
