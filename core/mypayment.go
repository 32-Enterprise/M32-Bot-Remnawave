package core

import (
	"context"
	"errors"
	"time"
)

// checkEvery это как часто абонент может просить сверить платёж с кассой: кнопка и опрос кабинета
// не должны долбить API кассы.
const checkEvery = 3 * time.Second

// MyPayment отдаёт платёж абонента. Чужой платёж не отдаётся: ErrNotFound, как будто его нет.
// Ожидающий платёж сверяется с кассой не чаще раза в 3 секунды: вебхук мог задержаться.
func (c *Core) MyPayment(ctx context.Context, userID, paymentID int64) (Payment, error) {
	p, err := c.readPayment(ctx, userID, paymentID)
	if err != nil || p.Status != PayPending || p.ExternalID == "" {
		return p, err
	}
	g, ok := c.gateway(p.Gateway)
	if !ok || !c.mayCheck(ctx, paymentID) {
		return p, nil
	}
	ev, err := g.Status(ctx, p)
	if err != nil {
		c.statusFailed("касса не ответила на проверку", p, err)
		return p, nil
	}
	switch {
	case c.subPayment(p):
		c.subPaymentSeen(ctx, p, ev, false) // платёж подписки зачисляет только уведомление о списании, тревогу зовёт сверка
	case ev.Status == PayPaid:
		ev.PaymentID = p.ID
		if err := c.Credit(ctx, p.Gateway, ev); err != nil {
			return p, err
		}
	}
	return c.readPayment(ctx, userID, paymentID)
}

// statusFailed пишет в журнал, почему касса не дала статус платежа: оплата у неё не совпала с платежом
// или она не ответила (msg).
func (c *Core) statusFailed(msg string, p Payment, err error) {
	if errors.Is(err, ErrOtherInvoice) {
		c.log.Warn("оплата у кассы не совпала с платежом", "gateway", p.Gateway, "payment", p.ID)
		return
	}
	c.log.Warn(msg, "gateway", p.Gateway, "payment", p.ID, "err", err)
}

func (c *Core) readPayment(ctx context.Context, userID, paymentID int64) (Payment, error) {
	var p Payment
	err := c.store.Tx(ctx, func(tx Tx) error {
		var err error
		p, err = tx.Payment(paymentID)
		if err == nil && p.UserID != userID {
			return ErrNotFound
		}
		return err
	})
	return p, err
}

// mayCheck пропускает одну сверку платежа за checkEvery.
func (c *Core) mayCheck(ctx context.Context, paymentID int64) bool {
	ok := false
	_ = c.tx(ctx, func(tx Tx) error {
		now := c.clock.Now()
		key := "paycheck:" + itoa(paymentID)
		_, until, err := tx.Limit(key)
		if err != nil || now.Before(until) {
			return err
		}
		ok = true
		return tx.SetLimit(key, 1, now.Add(checkEvery))
	})
	return ok
}

// FindPending ищет ожидающий платёж кассы по абоненту и сумме. Нужен кассам, которые не знают нашего номера
// платежа (донат Tribute): абонент сам вводит сумму на странице кассы. Платёж с этим номером в кассе уже есть:
// отдаём его, это повтор уведомления. Иначе самый старый ожидающий с точно той же суммой. Нет: ErrNotFound,
// а деньги абонента, которым платёж не нашёлся, не теряются молча (unmatchedPay).
func (c *Core) FindPending(ctx context.Context, gateway string, tgID, extAmount int64, externalID string) (Payment, error) {
	var found Payment
	err := c.store.Tx(ctx, func(tx Tx) error {
		if externalID == "" {
			return nil
		}
		p, err := tx.PaymentByExt(gateway, externalID)
		if err == nil {
			found = p
		}
		return nil
	})
	if err != nil || found.ID != 0 {
		return found, err
	}
	u, err := c.store.UserByTg(ctx, tgID)
	if err != nil {
		return Payment{}, err
	}
	list, err := c.store.PendingPayments(ctx, c.clock.Now().Add(time.Second))
	if err != nil {
		return Payment{}, err
	}
	for _, p := range list { // список идёт по возрастанию номера: первый подходящий самый старый
		if p.Gateway == gateway && p.UserID == u.ID && p.ExtAmount == extAmount {
			return p, nil
		}
	}
	if err := c.unmatchedPay(ctx, gateway, u.ID, extAmount, externalID); err != nil {
		return Payment{}, err
	}
	return Payment{}, ErrNotFound
}

// unmatchedPay сообщает о деньгах абонента, которым не нашёлся платёж: донат не на ту сумму, после того как счёт
// истёк, ежемесячный или повторный по старой ссылке. Сами они не зачисляются, как оплата не на ту сумму (amountAlert):
// админы получают тревогу, абонент «платёж на проверке». Касса может повторить уведомление, поэтому тревога одна
// на номер оплаты в кассе.
func (c *Core) unmatchedPay(ctx context.Context, gateway string, userID, extAmount int64, externalID string) error {
	c.log.Warn("оплата без своего платежа не зачислена", "gateway", gateway, "user", userID, "amount", extAmount)
	now := c.clock.Now()
	return c.tx(ctx, func(tx Tx) error {
		first, err := tx.AddNotice(userID, "pay_unmatched", gateway+":"+externalID, now)
		if err != nil || !first {
			return err
		}
		err = enqueueAdmin(tx, AdminTask{Topic: TopicPayments, Key: "admin.pay_unmatched", Vars: map[string]string{
			"user_id": itoa(userID), "gateway": gateway, "amount": itoa(extAmount)}}, now)
		if err != nil {
			return err
		}
		return enqueueNotify(tx, NotifyTask{UserID: userID, Key: "notify.pay_review", Vars: map[string]string{"gateway": gateway}}, now)
	})
}
