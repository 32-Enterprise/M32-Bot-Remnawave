package core

import (
	"context"
	"sort"
)

// GatewayName это касса для подписи и фильтра: имя и название, которое видит абонент.
type GatewayName struct {
	Name  string
	Title string
}

// PaymentPage это страница платежей, все подключённые кассы для фильтра и итог всех платежей фильтра.
type PaymentPage struct {
	Page[PaymentRow]
	Gateways []GatewayName
	Total    PayTotal // все платежи фильтра, а не только этой страницы
}

// Payments отдаёт платежи всех касс страницами по PageSize с фильтром по статусу, кассе и датам и итог всех
// платежей фильтра: сколько и на какую сумму. Нужно право stats. Новые платежи сверху. У строки ядро считает,
// может ли смотрящий подтвердить или вернуть платёж, и название кассы.
func (c *Core) Payments(ctx context.Context, actor Actor, f PaymentFilter, cursor int64) (PaymentPage, error) {
	var page PaymentPage
	a, err := c.readAs(ctx, actor, PermStats, "payment.list")
	if err != nil {
		return page, err
	}
	switch f.Status {
	case "", PayPending, PayPaid, PayExpired, PayRefunded, PayFailed, PayReview:
	default:
		return page, ErrInvalid
	}
	f.After = cursor
	rows, err := c.store.Payments(ctx, f, PageSize+1)
	if err != nil {
		return page, err
	}
	if len(rows) > PageSize {
		rows = rows[:PageSize]
		page.Next = rows[PageSize-1].Payment.ID
	}
	for i := range rows {
		c.fillPaymentRow(a, &rows[i])
	}
	if page.Total, err = c.store.PaymentTotal(ctx, f); err != nil {
		return page, err
	}
	page.Items, page.Gateways = rows, c.gatewayNames()
	return page, nil
}

// fillPaymentRow ставит в строку платежа название кассы и что смотрящий админ a может с платежом сделать.
// Подтвердить вручную можно неоплаченный платёж ручной кассы с правом grant (как ConfirmPayment), вернуть
// только оплаченный платёж звёздами абонента с Telegram и только владельцу (как RefundStars).
func (c *Core) fillPaymentRow(a Admin, r *PaymentRow) {
	p := r.Payment
	r.GatewayTitle = c.gatewayTitle(p.Gateway)
	unpaid := p.Status == PayPending || p.Status == PayExpired || p.Status == PayFailed
	r.CanConfirm = p.Gateway == "manual" && unpaid && permits(a, PermGrant) == nil
	g, ok := c.gateway("stars")
	_, refunds := g.(Refunder)
	r.CanRefund = a.Owner && p.Gateway == "stars" && p.Status == PayPaid && r.TgID != 0 && ok && refunds
}

// gatewayTitle это название кассы для абонента. Кассы уже нет в процессе (отключили): её имя.
func (c *Core) gatewayTitle(name string) string {
	if _, ok := c.gateway(name); ok {
		if t := c.cfg.String(name + ".title"); t != "" {
			return t
		}
	}
	return name
}

// gatewayNames отдаёт подключённые кассы по порядку в списке касс.
func (c *Core) gatewayNames() []GatewayName {
	out := make([]GatewayName, 0, len(c.gateways))
	for _, g := range c.gateways {
		out = append(out, GatewayName{Name: g.Name(), Title: c.gatewayTitle(g.Name())})
	}
	sort.SliceStable(out, func(i, j int) bool { return c.cfg.Int(out[i].Name+".sort") < c.cfg.Int(out[j].Name+".sort") })
	return out
}
