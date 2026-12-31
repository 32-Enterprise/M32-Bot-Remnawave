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

// partialRefund записывает частичный возврат: сколько всего касса вернула по платежу, в валюте кассы и в копейках
// (та же доля суммы платежа). Касса шлёт сумму всех возвратов (ЮKassa, Stripe) или каждый возврат отдельно с его
// номером (CloudPayments): повтор уведомления и накопленная сумма не больше записанной ничего не меняют. Ядро отменяет
// зачисление только целиком, а снять всю сумму значило бы отнять у абонента то, что ему не возвращали. Поэтому
// баланс не меняется, в журнал пишется предупреждение, админы получают тревогу с суммой нового возврата: баланс правит
// админ. true значит, что вернули всё: это возврат остатка, его отменяет reverse.
func (c *Core) partialRefund(tx Tx, p Payment, ev GatewayEvent, now time.Time) (bool, error) {
	total := ev.Refunded
	if ev.RefundID != "" {
		first, err := tx.AddNotice(p.UserID, "partial_refund", itoa(p.ID)+":"+ev.RefundID, now)
		if err != nil || !first {
			return false, err
		}
		total += p.PartRefundedExt
	}
	if total >= p.ExtAmount {
		return true, nil
	}
	ok, err := tx.MarkPartRefund(p.ID, p.Amount*total/p.ExtAmount, total, now)
	if err != nil || !ok {
		return false, err
	}
	back := total - p.PartRefundedExt
	c.log.Warn("частичный возврат, зачисление не отменено", "payment", p.ID, "gateway", p.Gateway, "refund", back,
		"refunded", total, "paid", p.ExtAmount)
	return false, enqueueAdmin(tx, AdminTask{Topic: TopicPayments, Key: "admin.partial_refund", Vars: map[string]string{
		"payment": itoa(p.ID), "user_id": itoa(p.UserID), "gateway": p.Gateway, "amount": extMoney(back, p.ExtCurrency)}}, now)
}

// reverse отменяет зачисление, когда касса сообщила о возврате или оспаривании оплаты: деньги снимаются
// с баланса, а чего не хватило, срезается днями подписки. Админы получают сообщение с возвращённым остатком.
// Возврат раньше оплаты запоминается: платёж становится «возвращён», и поздняя оплата его не зачислит.
// Частичный возврат (всего вернули меньше суммы платежа) зачисление не трогает, а записывается, см. partialRefund.
// Возврат остатка после частичных снимает только то, что ещё не возвращалось (undoPayment).
func (c *Core) reverse(ctx context.Context, gateway string, ev GatewayEvent) error {
	return c.tx(ctx, func(tx Tx) error {
		p, err := findPayment(tx, gateway, ev)
		if err != nil {
			return err
		}
		if ev.Refunded > 0 && p.Status != PayRefunded {
			if err := sameExt(p, ev); err != nil {
				return err
			}
			if whole, err := c.partialRefund(tx, p, ev, c.clock.Now()); err != nil || !whole {
				return err
			}
		}
		if p.Status == PayPending || p.Status == PayExpired || p.Status == PayFailed || p.Status == PayReview {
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
			"payment": itoa(p.ID), "user_id": itoa(p.UserID), "gateway": p.Gateway, "amount": itoa(p.Amount - p.PartRefunded)}}, now)
	})
}
