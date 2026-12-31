package api

import (
	"net/http"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// AdminConfirm это заявка «Да», которую создал смотрящий админ: что просил, до какого срока и чем кончилось.
// Status: wait (ждёт ответа в Telegram), running («Да» нажато, действие идёт), yes (выполнено),
// failed (после «Да» не выполнилось, причина в error), no или expired.
type AdminConfirm struct {
	ID         int64      `json:"id"`
	Kind       string     `json:"kind"`
	Status     string     `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
	ExpiresAt  time.Time  `json:"expires_at"`
	AnsweredAt *time.Time `json:"answered_at"`
	Error      *ErrorBody `json:"error,omitempty"`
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
		out.Items = append(out.Items, confirmOf(c, a.s.deps.Text))
	}
	return out, nil
}

// confirmOf переводит заявку ядра в ответ. У сбоя после «Да» только код и текст по ключу: подробности в журнале.
func confirmOf(c core.ConfirmState, text func(key, lang string, vars map[string]string) string) AdminConfirm {
	out := AdminConfirm{ID: c.ID, Kind: c.Kind, Status: c.Status, CreatedAt: c.CreatedAt, ExpiresAt: c.ExpiresAt,
		AnsweredAt: optTime(c.AnsweredAt)}
	if c.Err != nil {
		ce, _ := classify(c.Err)
		out.Error = &ErrorBody{Code: ce.Code, Text: text(ce.Key, "ru", nil)}
	}
	return out
}
