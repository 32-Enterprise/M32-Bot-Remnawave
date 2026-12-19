package api

import (
	"errors"
	"net/http"

	"github.com/32-Enterprise/worker/core"
)

func (a *App) recurringRoutes() {
	a.handle("POST /api/app/recurring/terms", a.recurringTerms)
	a.handle("POST /api/app/recurring/off", a.recurringOff)
	a.handle("POST /api/app/recurring/confirm", a.recurringConfirm)
	a.handle("POST /api/app/trial/paid", a.paidTrial)
}

// recurringView собирает автоплатёж для главной.
func (a *App) recurringView(r *http.Request, userID int64) (RecurringView, error) {
	out := RecurringView{Enabled: a.Core.RecurringOn(), Gateways: []string{}}
	for _, g := range a.Core.AutopayGateways(r.Context(), userID) {
		out.Gateways = append(out.Gateways, g.Name)
	}
	if pb, ok := a.Core.PendingChoice(r.Context(), userID); ok {
		out.Pending = &PendingView{TariffID: pb.TariffID, Days: pb.Days, Trial: pb.Trial}
	}
	cs, err := a.Core.LiveConsent(r.Context(), userID)
	if errors.Is(err, core.ErrNoConsent) {
		return out, nil
	}
	if err != nil {
		return out, err
	}
	v := &ConsentView{Status: string(cs.Status), Why: cs.Why, TariffID: cs.TariffID, Days: cs.Days, Amount: cs.Amount,
		Gateway: cs.Gateway, CreatedAt: cs.CreatedAt,
		CanConfirm: cs.Status == core.ConsentPaused && (cs.Why == core.PausePrice || cs.Why == core.PauseTariff)}
	if t, err := a.Core.Tariff(r.Context(), cs.TariffID); err == nil {
		v.Tariff = t.Name
	}
	if v.CanConfirm {
		if pr, err := a.Core.ConsentProposal(r.Context(), userID); err == nil {
			v.Proposal = &ProposalView{TariffID: pr.TariffID, Tariff: pr.Tariff, Days: pr.Days, Amount: pr.Amount}
		} else {
			v.CanConfirm = false // подтверждать нечего: подписки нет или тариф недоступен
		}
	}
	out.Consent = v
	return out, nil
}

func paidTrialView(c *core.Core) *PaidTrialView {
	o, on := c.PaidTrial()
	if !on {
		return nil
	}
	return &PaidTrialView{Price: o.Price, Days: o.Days, FreeToo: c.FreeTrialOn()}
}

// recurringTerms отдаёт условия автоплатежа для тарифа и срока: их человек видит до оплаты.
func (a *App) recurringTerms(w http.ResponseWriter, r *http.Request, au Auth) (any, error) {
	in, err := choice(w, r)
	if err != nil {
		return nil, err
	}
	text, amount, err := a.Core.ConsentTerms(r.Context(), au.User.ID, in.TariffID, in.Days)
	if err != nil {
		return nil, err
	}
	return TermsResponse{Text: text, Amount: amount}, nil
}

// recurringOff отключает автоплатёж одним запросом.
func (a *App) recurringOff(w http.ResponseWriter, r *http.Request, au Auth) (any, error) {
	var in EmptyRequest
	if err := Decode(w, r, &in); err != nil {
		return nil, err
	}
	if err := a.Core.DisableRecurring(r.Context(), au.User.ID); err != nil {
		return nil, err
	}
	return struct{}{}, nil
}

// recurringConfirm подтверждает новые условия приостановленного согласия.
func (a *App) recurringConfirm(w http.ResponseWriter, r *http.Request, au Auth) (any, error) {
	var in ConfirmRequest
	if err := Decode(w, r, &in); err != nil {
		return nil, err
	}
	if in.TariffID <= 0 || in.Amount <= 0 {
		return nil, core.ErrInvalid
	}
	if _, err := a.Core.ConfirmConsent(r.Context(), au.User.ID, in.TariffID, in.Amount); err != nil {
		return nil, err
	}
	return a.recurringView(r, au.User.ID)
}

// paidTrial покупает платный пробный с баланса. Не хватает денег: ядро запоминает выбор, ответ несёт недостачу.
func (a *App) paidTrial(w http.ResponseWriter, r *http.Request, au Auth) (any, error) {
	var in PaidTrialRequest
	if err := Decode(w, r, &in); err != nil {
		return nil, err
	}
	if in.TariffID <= 0 || in.Days <= 0 || in.Days > 3650 {
		return nil, core.ErrInvalid
	}
	o, err := a.Core.BuyTrial(r.Context(), au.User.ID, in.TariffID, in.Days, in.Price, in.Key)
	if err != nil {
		return nil, err
	}
	if o.Short != nil {
		return nil, &core.NeedMoney{Price: o.Short.Price, Balance: o.Short.Balance, Missing: o.Short.Missing}
	}
	v, err := a.subView(r, o.Sub)
	if err != nil {
		return nil, err
	}
	return BuyResponse{Sub: *v}, nil
}
