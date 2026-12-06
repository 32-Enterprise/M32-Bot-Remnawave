package api

import (
	"net/http"
	"time"
)

// AdminConfirm это заявка «Да», которую создал смотрящий админ: что просил, до какого срока и чем кончилось.
// Status: wait (ждёт ответа в Telegram), yes, no или expired.
type AdminConfirm struct {
	ID         int64      `json:"id"`
	Kind       string     `json:"kind"`
	Status     string     `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
	ExpiresAt  time.Time  `json:"expires_at"`
	AnsweredAt *time.Time `json:"answered_at"`
}

// AdminConfirmList это заявки админа за последние 10 минут, новые первыми.
type AdminConfirmList struct {
	Items []AdminConfirm `json:"items"`
}

func (a *adminAPI) confirmsList(_ http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	list, err := a.d.Core.PendingConfirms(r.Context(), ad.Actor)
	if err != nil {
		return nil, err
	}
	out := AdminConfirmList{Items: make([]AdminConfirm, 0, len(list))}
	for _, c := range list {
		out.Items = append(out.Items, AdminConfirm{ID: c.ID, Kind: c.Kind, Status: c.Status, CreatedAt: c.CreatedAt,
			ExpiresAt: c.ExpiresAt, AnsweredAt: optTime(c.AnsweredAt)})
	}
	return out, nil
}
