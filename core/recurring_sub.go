package core

import (
	"context"
	"errors"
	"strconv"
)

// subscriptionCharge принимает уведомление кассы о списании по подписке, которую ведёт касса. Платежа у нас ещё нет:
// он создаётся здесь на сумму согласия, зачисляется по обычным правилам (сумма из уведомления обязана совпасть),
// потом подписка продлевается покупкой тарифа. Продлить нельзя (тариф скрыт, цена выросла, бан, другой тариф):
// деньги остаются на балансе, абонент и админы получают сообщение, а подписка у кассы отменяется.
// handled false значит, что это не списание подписки (первый платёж уже наш или номер платежа известен).
func (c *Core) subscriptionCharge(ctx context.Context, gateway string, ev GatewayEvent) (bool, error) {
	if _, ok := c.subscriber(gateway); !ok {
		return false, nil
	}
	var cs Consent
	var credited bool
	err := c.tx(ctx, func(tx Tx) error {
		// Сбой базы при поиске это не «не найдено»: касса получит ошибку и пришлёт уведомление снова.
		if ev.PaymentID != 0 {
			if err := notSubCharge(tx.Payment(ev.PaymentID)); err != nil {
				return err
			}
		}
		if err := notSubCharge(tx.PaymentByExt(gateway, ev.ExternalID)); err != nil {
			return err
		}
		var err error
		if cs, err = tx.ConsentByRef(gateway, refHash(gateway, ev.Subscription)); errors.Is(err, ErrNotFound) {
			return errNotSubscriptionCharge // подписки такой нет: обычный путь вернёт «не найден»
		} else if err != nil {
			return err
		}
		now := c.clock.Now()
		p := Payment{UserID: cs.UserID, Gateway: gateway, Amount: cs.Amount, ExtAmount: cs.Amount, ExtCurrency: "RUB",
			Status: PayPending, CreatedAt: now}
		if p.ID, err = tx.CreatePayment(p); err != nil {
			return err
		}
		ev.PaymentID = p.ID
		if _, _, err = c.creditTx(tx, gateway, ev, now); err != nil {
			return err
		}
		credited = true
		return nil
	})
	if errors.Is(err, errNotSubscriptionCharge) {
		return false, nil
	}
	if err != nil {
		if errors.Is(err, ErrAmountMismatch) {
			c.log.Warn("списание подписки кассы на другую сумму не зачислено", "gateway", gateway, "consent", cs.ID)
			_ = c.ReportError(ctx, "admin.amount_mismatch_sub", map[string]string{"user_id": itoa(cs.UserID), "gateway": gateway})
		}
		return true, err
	}
	if credited {
		c.renewSubscription(ctx, cs, ev.ExternalID)
	}
	return true, nil
}

var errNotSubscriptionCharge = errors.New("не списание подписки")

// notSubCharge: платёж уже наш, значит это не списание подписки. Нет платежа: nil, сбой базы: ошибка.
func notSubCharge(_ Payment, err error) error {
	switch {
	case err == nil:
		return errNotSubscriptionCharge
	case errors.Is(err, ErrNotFound):
		return nil
	}
	return err
}

// renewSubscription продлевает подписку после зачисления списания кассы. Один раз на списание (отметка по его номеру).
func (c *Core) renewSubscription(ctx context.Context, cs Consent, chargeID string) {
	var revoked int64
	err := c.tx(ctx, func(tx Tx) error {
		now := c.clock.Now()
		fresh, err := tx.AddNotice(cs.UserID, "recurring_sub", chargeID, now)
		if err != nil || !fresh {
			return err
		}
		cur, err := tx.Consent(cs.ID)
		if err != nil {
			return err
		}
		if cur.Status != ConsentActive {
			return ErrNoConsent
		}
		if sub, err := tx.SubByUser(cs.UserID); err == nil && !sub.Trial && sub.TariffID != cs.TariffID &&
			sub.Status == SubActive && sub.ExpiresAt.After(now) {
			return ErrOtherTariff
		} else if err != nil && !errors.Is(err, ErrNotFound) {
			return err
		}
		sub, err := c.buyTx(tx, cs.UserID, cs.TariffID, cs.Days, requestKey("recurring_sub", chargeID), now)
		if err != nil {
			return err
		}
		return enqueueNotify(tx, NotifyTask{UserID: cs.UserID, Key: "notify.recurring_ok",
			Vars: map[string]string{"until": sub.ExpiresAt.Format("02.01.2006"), "amount": strconv.FormatInt(cs.Amount, 10)}}, now)
	})
	if err == nil {
		return
	}
	c.log.Warn("подписка кассы: деньги зачислены, продлить не вышло", "user", cs.UserID, "consent", cs.ID, "err", err)
	_ = c.tx(ctx, func(tx Tx) error {
		now := c.clock.Now()
		var rerr error
		if revoked, rerr = revokeConsentTx(tx, cs.UserID, now); rerr != nil { // подписка у кассы больше не нужна
			return rerr
		}
		if err := enqueueNotify(tx, NotifyTask{UserID: cs.UserID, Key: "notify.recurring_failed",
			Vars: map[string]string{"amount": itoa(cs.Amount)}}, now); err != nil {
			return err
		}
		return enqueueAdmin(tx, AdminTask{Topic: TopicErrors, Key: "admin.sub_failed",
			Vars: map[string]string{"user_id": itoa(cs.UserID), "tariff": itoa(cs.TariffID)}}, now)
	})
	if revoked != 0 {
		c.revokeAtGateway(ctx, revoked)
	}
}
