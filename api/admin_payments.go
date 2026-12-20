package api

import (
	"net/http"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// AdminPaymentList это страница платежей, все подключённые кассы для фильтра и итог всех платежей фильтра.
type AdminPaymentList struct {
	Items    []AdminPayment     `json:"items"`
	Next     int64              `json:"next"`
	Gateways []AdminGatewayName `json:"gateways"`
	Total    AdminPayTotal      `json:"total"`
}

// AdminPayTotal это все платежи фильтра, а не одной страницы: сколько и на какую сумму.
type AdminPayTotal struct {
	Count  int   `json:"count"`
	Amount int64 `json:"amount"` // копейки
}

// AdminGatewayName это касса для фильтра и подписи: имя и название, которое видит абонент.
type AdminGatewayName struct {
	Name  string `json:"name"`
	Title string `json:"title"`
}

// parseDay читает дату из запроса: 2026-01-31 это начало дня в поясе сводки loc (summary.tz), как на «Сводке»,
// или полное время RFC 3339. Пусто: нулевое время.
func parseDay(s string, loc *time.Location) (time.Time, error) {
	if s == "" {
		return time.Time{}, nil
	}
	if t, err := time.ParseInLocation(dayLayout, s, loc); err == nil {
		return t, nil
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, nil
	}
	return time.Time{}, core.ErrInvalid
}

func (a *adminAPI) paymentsList(_ http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	cur, err := queryCursor(r)
	if err != nil {
		return nil, err
	}
	q := r.URL.Query()
	f := core.PaymentFilter{Status: core.PayStatus(q.Get("status")), Gateway: q.Get("gateway")}
	if f.ID, err = queryID(q.Get("id")); err != nil {
		return nil, err
	}
	if f.From, err = parseDay(q.Get("from"), a.loc()); err != nil {
		return nil, err
	}
	if f.To, err = parseDay(q.Get("to"), a.loc()); err != nil {
		return nil, err
	}
	if !f.To.IsZero() && len(q.Get("to")) == 10 {
		f.To = f.To.AddDate(0, 0, 1) // «по дату» включает весь этот день
	}
	page, err := a.d.Core.Payments(r.Context(), ad.Actor, f, cur)
	if err != nil {
		return nil, err
	}
	out := AdminPaymentList{Items: make([]AdminPayment, 0, len(page.Items)), Next: page.Next,
		Gateways: make([]AdminGatewayName, 0, len(page.Gateways)), Total: AdminPayTotal{Count: page.Total.Count, Amount: page.Total.Amount}}
	for _, row := range page.Items {
		out.Items = append(out.Items, paymentDTO(row))
	}
	for _, g := range page.Gateways {
		out.Gateways = append(out.Gateways, AdminGatewayName{Name: g.Name, Title: g.Title})
	}
	return out, nil
}

func (a *adminAPI) paymentConfirm(_ http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	id, err := pathID(r)
	if err != nil {
		return nil, err
	}
	return nil, a.d.Core.ConfirmPayment(r.Context(), ad.Actor, id)
}

func (a *adminAPI) paymentRefund(_ http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	id, err := pathID(r)
	if err != nil {
		return nil, err
	}
	return nil, a.d.Core.RefundStars(r.Context(), ad.Actor, id)
}
