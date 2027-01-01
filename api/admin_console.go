package api

import (
	"net/http"
	"time"
)

// AdminMenu это живое состояние пунктов меню. null значит, что у админа нет права на экран пункта.
type AdminMenu struct {
	PendingPayments  *int             `json:"pending_payments"` // Деньги: платежи в ожидании ответа кассы
	Gateways         *AdminGatewaysOn `json:"gateways"`         // Кассы: включено из всех
	ActiveSubs       *int             `json:"active_subs"`      // Абоненты: живые подписки, пробные тоже
	BroadcastRunning *bool            `json:"broadcast_running"`
	MiniApp          *bool            `json:"miniapp"` // бот в режиме Mini App
	Maintenance      *bool            `json:"maintenance"`
	OpenWithdrawals  *int             `json:"open_withdrawals"` // Выводы: заявки на вывод денег за друзей ждут решения
	// SetupLeft это сколько шагов первой настройки осталось: null, если она не показывается или админ не владелец.
	SetupLeft *int `json:"setup_left"`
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
		Maintenance: m.Maintenance, OpenWithdrawals: m.OpenWithdrawals, SetupLeft: m.SetupLeft}
	if g := m.Gateways; g != nil {
		out.Gateways = &AdminGatewaysOn{On: g.On, All: g.All}
	}
	return out, nil
}

// AdminSignal это пункт «Нужно внимание». Kind: pending_payments, withdrawals, gateway_no_keys, requests, stuck_tasks,
// no_chat, no_support, mail_no_smtp, mail_failing, trial_no_squads, maintenance, setup. Screen это раздел админки, где сигнал решается, Target что открыть
// на нём (касса, вид заявки или настройка), у зависших задач кто не отвечает: panel, mail, telegram, stars или other.
type AdminSignal struct {
	Kind   string     `json:"kind"`
	Screen string     `json:"screen"`
	Target string     `json:"target"`
	Title  string     `json:"title"` // название кассы
	Count  int        `json:"count"`
	Amount int64      `json:"amount"` // сумма ждущих платежей или заявок на вывод, копейки
	Since  *time.Time `json:"since"`  // самый старый ждущий платёж или заявка, первый отказ почты
	Users  []int64    `json:"users"`  // абоненты зависших задач, не больше 20
}

// AdminAttention это блок «Нужно внимание». Пустой список значит, что всё в порядке.
type AdminAttention struct {
	Items []AdminSignal `json:"items"`
}

func (a *adminAPI) attentionGet(_ http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	list, err := a.d.Core.Attention(r.Context(), ad.Actor)
	if err != nil {
		return nil, err
	}
	out := AdminAttention{Items: make([]AdminSignal, 0, len(list))}
	for _, s := range list {
		out.Items = append(out.Items, AdminSignal{Kind: s.Kind, Screen: s.Screen, Target: s.Target, Title: s.Title, Count: s.Count,
			Amount: s.Amount, Since: optTime(s.Since), Users: append([]int64{}, s.Users...)})
	}
	return out, nil
}
