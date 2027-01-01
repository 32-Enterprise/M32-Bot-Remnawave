package api

import (
	"net/http"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// AdminWithdrawal это заявка абонента на вывод денег за друзей. Details в списке маской из последних 4 знаков,
// в карточке целиком. Status: open, paid, rejected, canceled. AdminTg: кто решил, 0 у открытой и отменённой.
// TakenAt: когда открытую заявку взяли в выплату, после этого абонент её не отменяет; null: не брали.
type AdminWithdrawal struct {
	ID        int64      `json:"id"`
	UserID    int64      `json:"user_id"`
	TgID      int64      `json:"tg_id"`
	Username  string     `json:"username"`
	Email     string     `json:"email"`
	Amount    int64      `json:"amount"`
	Details   string     `json:"details"`
	Status    string     `json:"status"`
	Reason    string     `json:"reason"`
	AdminTg   int64      `json:"admin_tg"`
	CreatedAt time.Time  `json:"created_at"`
	TakenAt   *time.Time `json:"taken_at"`
	DecidedAt *time.Time `json:"decided_at"`
}

// AdminWithdrawalList это страница заявок на вывод, новые первыми.
type AdminWithdrawalList struct {
	Items []AdminWithdrawal `json:"items"`
	Next  int64             `json:"next"`
}

// AdminWithdrawalCard это заявка с реквизитами целиком и деньги абонента за друзей, копейки: заработано,
// выплачено, заморожено в открытой заявке, можно вывести, баланс и бонусы на удержании (ref.withdraw_hold_days):
// станут доступны к выводу позже, первые в LaterAt; нет таких: 0 и null.
type AdminWithdrawalCard struct {
	Item      AdminWithdrawal `json:"item"`
	Earned    int64           `json:"earned"`
	Paid      int64           `json:"paid"`
	Pending   int64           `json:"pending"`
	Available int64           `json:"available"`
	Balance   int64           `json:"balance"`
	Later     int64           `json:"later"`
	LaterAt   *time.Time      `json:"later_at"`
}

// AdminWithdrawReject это причина отказа: её увидит абонент.
type AdminWithdrawReject struct {
	Reason string `json:"reason"`
}

func withdrawalDTO(r core.WithdrawRow) AdminWithdrawal {
	w := r.Withdrawal
	return AdminWithdrawal{ID: w.ID, UserID: w.UserID, TgID: r.TgID, Username: r.Username, Email: r.Email, Amount: w.Amount,
		Details: w.Details, Status: string(w.Status), Reason: w.Reason, AdminTg: w.AdminTg, CreatedAt: w.CreatedAt,
		TakenAt: optTime(w.TakenAt), DecidedAt: optTime(w.DecidedAt)}
}

func (a *adminAPI) withdrawalsList(_ http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	cur, err := queryCursor(r)
	if err != nil {
		return nil, err
	}
	q := r.URL.Query()
	page, err := a.d.Core.Withdrawals(r.Context(), ad.Actor, q.Get("status"), q.Get("q"), cur)
	if err != nil {
		return nil, err
	}
	out := AdminWithdrawalList{Items: make([]AdminWithdrawal, 0, len(page.Items)), Next: page.Next}
	for _, row := range page.Items {
		out.Items = append(out.Items, withdrawalDTO(row))
	}
	return out, nil
}

func (a *adminAPI) withdrawalCard(_ http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	id, err := pathID(r)
	if err != nil {
		return nil, err
	}
	c, err := a.d.Core.WithdrawalCard(r.Context(), ad.Actor, id)
	if err != nil {
		return nil, err
	}
	m := c.Money
	out := AdminWithdrawalCard{Item: withdrawalDTO(c.Row), Earned: m.Earned, Paid: m.Paid, Pending: m.Pending,
		Available: m.Available, Balance: m.Balance, Later: m.Later}
	if m.Later > 0 && !m.LaterAt.IsZero() {
		out.LaterAt = &m.LaterAt
	}
	return out, nil
}

func (a *adminAPI) withdrawalTake(_ http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	id, err := pathID(r)
	if err != nil {
		return nil, err
	}
	_, err = a.d.Core.TakeWithdraw(r.Context(), ad.Actor, id)
	return nil, err
}

func (a *adminAPI) withdrawalPaid(_ http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	id, err := pathID(r)
	if err != nil {
		return nil, err
	}
	_, err = a.d.Core.PayWithdraw(r.Context(), ad.Actor, id)
	return nil, err
}

func (a *adminAPI) withdrawalReject(w http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	id, err := pathID(r)
	if err != nil {
		return nil, err
	}
	var in AdminWithdrawReject
	if err := Decode(w, r, &in); err != nil {
		return nil, err
	}
	_, err = a.d.Core.RejectWithdraw(r.Context(), ad.Actor, id, in.Reason)
	return nil, err
}
