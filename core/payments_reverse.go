package core

import (
	"context"
	"time"
)

// paidAfterRefund просит админов проверить оплату, которая пришла после возврата неоплаченного платежа.
// Деньги сами не зачисляются: касса могла прислать события не по порядку. Тревога одна на платёж.
func paidAfterRefund(tx Tx, p Payment, now time.Time) error {
	first, err := tx.AddNotice(p.UserID, "paid_after_refund", itoa(p.ID), now)
	if err != nil || !first {
		return err
	}
	return enqueueAdmin(tx, AdminTask{Topic: TopicPayments, Key: "admin.paid_after_refund", Vars: map[string]string{
		"payment": itoa(p.ID), "user_id": itoa(p.UserID), "gateway": p.Gateway, "amount": itoa(p.Amount)}}, now)
}

// reverse отменяет зачисление, когда касса сообщила о возврате или оспаривании оплаты: деньги снимаются
// с баланса, а чего не хватило, срезается днями подписки. Админы получают сообщение.
// Возврат раньше оплаты запоминается: платёж становится «возвращён», и поздняя оплата его не зачислит.
func (c *Core) reverse(ctx context.Context, gateway string, ev GatewayEvent) error {
	return c.tx(ctx, func(tx Tx) error {
		p, err := findPayment(tx, gateway, ev)
		if err != nil {
			return err
		}
		if p.Status == PayPending || p.Status == PayExpired || p.Status == PayFailed {
			if err := sameExt(p, ev); err != nil {
				return err
			}
			_, err := tx.SetPaymentStatus(p.ID, p.Status, PayRefunded)
			return err
		}
		if p.Status != PayPaid {
			return nil
		}
		if err := sameExt(p, ev); err != nil {
			return err
		}
		now := c.clock.Now()
		if err := c.undoPayment(tx, p, now); err != nil {
			return err
		}
		return enqueueAdmin(tx, AdminTask{Topic: TopicPayments, Key: "admin.payment_reversed", Vars: map[string]string{
			"payment": itoa(p.ID), "user_id": itoa(p.UserID), "gateway": p.Gateway, "amount": itoa(p.Amount)}}, now)
	})
}
