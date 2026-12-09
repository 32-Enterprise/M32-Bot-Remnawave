package api

import "net/http"

// AdminRefLeader это строка «Кто сколько привёл»: абонент, сколько пришло по его ссылке, сколько из них купили,
// сколько денег (копейки) и дней подписки ему начислено за приглашённых.
type AdminRefLeader struct {
	UserID   int64  `json:"user_id"`
	TgID     int64  `json:"tg_id"`
	Username string `json:"username"`
	Email    string `json:"email"` // пусто, если почты нет
	Invited  int    `json:"invited"`
	Bought   int    `json:"bought"`
	Earned   int64  `json:"earned"`
	Days     int    `json:"days"`
}

// AdminRefLeaders это пригласившие, у кого больше всех пришло по ссылке, до 100 строк.
type AdminRefLeaders struct {
	Items []AdminRefLeader `json:"items"`
}

func (a *adminAPI) refLeaders(_ http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	list, err := a.d.Core.RefLeaders(r.Context(), ad.Actor)
	if err != nil {
		return nil, err
	}
	out := AdminRefLeaders{Items: make([]AdminRefLeader, 0, len(list))}
	for _, l := range list {
		out.Items = append(out.Items, AdminRefLeader{UserID: l.UserID, TgID: l.TgID, Username: l.Username, Email: l.Email,
			Invited: l.Invited, Bought: l.Bought, Earned: l.Earned, Days: l.Days})
	}
	return out, nil
}
