package platega

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/32-Enterprise/worker/core"
)

// Подписка Platega это СБП-подписка, которую ведёт сама касса: абонент один раз подтверждает её в банке, дальше
// Platega списывает сумму раз в период и шлёт уведомление о каждом списании. Ядро узнаёт первое списание по номеру
// подписки, следующие продлевают подписку абонента.
const (
	methodSubscription = 6  // способ оплаты «подписка»
	intervalDay        = 1  // период подписки в днях
	maxSubDays         = 31 // интервал «день» Platega принимает до 31
)

var (
	_ core.Subscriber         = (*Gateway)(nil)
	_ core.SubscriptionLimits = (*Gateway)(nil)
)

type subReq struct {
	PaymentMethod  int        `json:"paymentMethod"`
	PaymentDetails subDetails `json:"paymentDetails"`
	Description    string     `json:"description"`
	Metadata       metadata   `json:"metadata"`
}

type subDetails struct {
	Amount        int64  `json:"amount"` // целые рубли
	Currency      string `json:"currency"`
	Interval      int    `json:"interval"`
	IntervalCount int    `json:"intervalCount"`
}

// Subscribes говорит, оформит ли Platega подписку: интервал «день» до 31 дня, сумма целыми рублями. Месяцы и годы
// у Platega календарные, а сроки тарифов в днях, поэтому длинные сроки идут без автоплатежа Platega.
func (g *Gateway) Subscribes(days int, amount int64) bool {
	return days >= 1 && days <= maxSubDays && amount > 0 && amount%100 == 0
}

// CreateSubscription оформляет подписку: Platega списывает p.Amount раз в days дней, первый раз сразу после
// подтверждения в банке (на него у абонента 30 минут). Номер подписки из ответа становится номером платежа
// в кассе: по нему ядро узнает первое списание.
func (g *Gateway) CreateSubscription(ctx context.Context, p core.Payment, days int) (core.Invoice, error) {
	if !g.Subscribes(days, p.Amount) {
		return core.Invoice{}, errors.New("касса Platega не оформит подписку на такой срок или сумму")
	}
	req := subReq{PaymentMethod: methodSubscription, Description: "Подписка", Metadata: buyer(p),
		PaymentDetails: subDetails{Amount: p.Amount / 100, Currency: "RUB", Interval: intervalDay, IntervalCount: days}}
	var tx apiTx
	if err := g.do(ctx, http.MethodPost, "/transaction/process", req, &tx); err != nil {
		return core.Invoice{}, err
	}
	if tx.TransactionID == "" || tx.Redirect == "" {
		return core.Invoice{}, errors.New("касса Platega не вернула номер подписки или ссылку")
	}
	return core.Invoice{ExternalID: tx.TransactionID, URL: tx.Redirect, ExtAmount: p.Amount, ExtCurrency: "RUB"}, nil
}

// Revoke отменяет подписку у Platega. Отмена у кассы идемпотентна: повтор тоже подтверждается. Отмена считается
// сделанной только по ответу кассы со статусом отмены, любой другой ответ это ошибка, и ядро повторит отмену:
// лишний повтор безопаснее списания после отключения.
func (g *Gateway) Revoke(ctx context.Context, ref string) error {
	if ref == "" {
		return errors.New("нет номера подписки Platega")
	}
	var out struct {
		Status string `json:"status"`
	}
	if err := g.do(ctx, http.MethodPost, "/subscription/"+url.PathEscape(ref)+"/cancel", nil, &out); err != nil {
		return err
	}
	if s := strings.ToLower(out.Status); s != "cancelled" && s != "canceled" {
		return errors.New("касса Platega не подтвердила отмену подписки")
	}
	return nil
}
