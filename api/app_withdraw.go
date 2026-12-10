package api

import (
	"net/http"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// RefWithdraw это вывод денег за друзей в «Друзьях». On: можно оставить заявку. Вывод выключили, а заявка
// осталась открытой: блок есть с On=false, заявку можно отменить. Суммы в копейках. Later это бонусы, которые ещё
// на удержании (ref.withdraw_hold_days): станут доступны к выводу позже, первые в LaterAt; нет таких: 0 и null.
type RefWithdraw struct {
	On        bool           `json:"on"`
	Min       int64          `json:"min"`
	Available int64          `json:"available"`
	Later     int64          `json:"later"`
	LaterAt   *time.Time     `json:"later_at"`
	Paid      int64          `json:"paid"`
	Open      *WithdrawView  `json:"open"`
	History   []WithdrawView `json:"history"`
}

// WithdrawView это заявка абонента на вывод. Status: open, paid, rejected или canceled. Details маской из последних
// 4 знаков: по ним абонент узнаёт свою карту. Reason это причина отказа.
type WithdrawView struct {
	ID        int64      `json:"id"`
	Amount    int64      `json:"amount"`
	Details   string     `json:"details"`
	Status    string     `json:"status"`
	Reason    string     `json:"reason"`
	CreatedAt time.Time  `json:"created_at"`
	DecidedAt *time.Time `json:"decided_at"`
}

// WithdrawRequest это заявка на вывод: сумма в копейках, реквизиты до 200 знаков и ключ повтора.
type WithdrawRequest struct {
	Amount  int64  `json:"amount"`
	Details string `json:"details"`
	Key     string `json:"key"`
}

// WithdrawCancelRequest это номер открытой заявки, которую абонент отменяет.
type WithdrawCancelRequest struct {
	ID int64 `json:"id"`
}

func (a *App) withdrawRoutes() {
	a.handle("POST /api/app/withdraw", a.withdraw)
	a.handle("POST /api/app/withdraw/cancel", a.withdrawCancel)
}

// withdraw оставляет заявку и отдаёт «Друзей» заново: заморожено, можно вывести и открытая заявка уже другие.
func (a *App) withdraw(w http.ResponseWriter, r *http.Request, au Auth) (any, error) {
	var in WithdrawRequest
	if err := Decode(w, r, &in); err != nil {
		return nil, err
	}
	if _, err := a.Core.RequestWithdraw(r.Context(), au.User.ID, in.Amount, in.Details, in.Key); err != nil {
		return nil, err
	}
	return a.ref(w, r, au)
}

// withdrawCancel отменяет открытую заявку: сумма возвращается на баланс.
func (a *App) withdrawCancel(w http.ResponseWriter, r *http.Request, au Auth) (any, error) {
	var in WithdrawCancelRequest
	if err := Decode(w, r, &in); err != nil {
		return nil, err
	}
	if _, err := a.Core.CancelWithdraw(r.Context(), au.User.ID, in.ID); err != nil {
		return nil, err
	}
	return a.ref(w, r, au)
}

// refWithdraw это блок вывода для «Друзей». Вывод выключен и открытой заявки нет: nil.
func (a *App) refWithdraw(r *http.Request, userID int64) (*RefWithdraw, error) {
	v, err := a.Core.UserWithdraw(r.Context(), userID)
	if err != nil || !v.Show() {
		return nil, err
	}
	out := &RefWithdraw{On: v.On, Min: v.Min, Available: v.Money.Available, Later: v.Money.Later, Paid: v.Money.Paid,
		History: make([]WithdrawView, 0, len(v.History))}
	if at := v.Money.LaterAt; v.Money.Later > 0 && !at.IsZero() {
		out.LaterAt = &at
	}
	for _, x := range v.History {
		view := withdrawView(x)
		if x.Status == core.WithdrawOpen {
			out.Open = &view
		}
		out.History = append(out.History, view)
	}
	return out, nil
}

func withdrawView(w core.Withdrawal) WithdrawView {
	v := WithdrawView{ID: w.ID, Amount: w.Amount, Details: w.Details, Status: string(w.Status), Reason: w.Reason, CreatedAt: w.CreatedAt}
	if !w.DecidedAt.IsZero() {
		d := w.DecidedAt
		v.DecidedAt = &d
	}
	return v
}
