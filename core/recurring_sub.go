package core

import (
	"context"
	"errors"
	"strconv"
	"time"
)

// subscriptionCharge принимает уведомление кассы о списании по подписке, которую ведёт касса. Платежа у нас ещё нет:
// он создаётся здесь на сумму согласия, зачисляется по обычным правилам (сумма из уведомления обязана совпасть),
// потом подписка продлевается покупкой тарифа. Продлить нельзя (тариф скрыт, цена выросла, бан, другой тариф):
// деньги остаются на балансе, абонент и админы получают сообщение, а подписка у кассы отменяется.
// Согласия с таким номером подписки ещё нет: это первое списание, его зачисляет firstChargeTx.
// handled false значит, что это не списание подписки (первый платёж уже наш или номер платежа известен).
func (c *Core) subscriptionCharge(ctx context.Context, gateway string, ev GatewayEvent) (bool, error) {
	if _, ok := c.subscriber(gateway); !ok {
		return false, nil
	}
	var cs Consent
	var first, seen Payment
	var credited, firstPay bool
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
		now := c.clock.Now()
		if cs, err = tx.ConsentByRef(gateway, refHash(gateway, ev.Subscription)); errors.Is(err, ErrNotFound) {
			firstPay = true
			first, seen, err = c.firstChargeTx(tx, gateway, ev, now)
			return err
		} else if err != nil {
			return err
		}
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
		return false, nil // подписки такой нет: обычный путь вернёт «не найден»
	}
	if firstPay {
		// Способ подписки кассы это её номер: по нему следующее списание найдёт согласие, а отключение отменит подписку.
		ev.PaymentID, ev.Method = seen.ID, ev.Subscription
		return true, c.afterCredit(ctx, gateway, ev, first, seen, err)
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

// firstChargeTx зачисляет первое списание подписки, которую ведёт касса. Согласия ещё нет, а платёж, которым абонент
// оформил подписку, ждёт под номером подписки: касса выдала его вместо номера платежа. Номер кассы у платежа
// меняется на номер списания в той же транзакции, поэтому повтор уведомления найдёт платёж уже оплаченным,
// а следующее списание с новым номером пойдёт продлением по согласию. Зачисляется только платёж подписки,
// который ещё не оплачен (ждёт, истёк или закрыт как неудачный: деньги касса всё равно взяла).
func (c *Core) firstChargeTx(tx Tx, gateway string, ev GatewayEvent, now time.Time) (Payment, Payment, error) {
	if ev.ExternalID == "" {
		return Payment{}, Payment{}, errNotSubscriptionCharge
	}
	p, err := tx.PaymentByExt(gateway, ev.Subscription)
	if errors.Is(err, ErrNotFound) {
		return Payment{}, Payment{}, errNotSubscriptionCharge
	}
	if err != nil {
		return Payment{}, Payment{}, err
	}
	if !p.Recurring || p.Status == PayPaid || p.Status == PayRefunded {
		return Payment{}, Payment{}, errNotSubscriptionCharge
	}
	if err := tx.SetPaymentExt(p.ID, ev.ExternalID, p.ExtAmount, p.ExtCurrency); err != nil {
		return Payment{}, Payment{}, err
	}
	ev.PaymentID = p.ID
	return c.creditTx(tx, gateway, ev, now)
}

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
		if sub, err := tx.SubByUser(cs.UserID); err == nil && sub.switchWaits(cs.TariffID, now) {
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
	// Отзывается только согласие этого списания: у абонента может быть уже новое согласие с другой подпиской.
	_ = c.tx(ctx, func(tx Tx) error {
		now := c.clock.Now()
		cur, err := tx.Consent(cs.ID)
		if err != nil {
			return err
		}
		if cur.Status != ConsentRevoked {
			cur.Status, cur.RevokedAt = ConsentRevoked, now // подписка у кассы больше не нужна
			if err := tx.SaveConsent(cur); err != nil {
				return err
			}
		}
		if err := enqueueNotify(tx, NotifyTask{UserID: cs.UserID, Key: "notify.recurring_failed",
			Vars: map[string]string{"amount": itoa(cs.Amount)}}, now); err != nil {
			return err
		}
		return enqueueAdmin(tx, AdminTask{Topic: TopicErrors, Key: "admin.sub_failed",
			Vars: map[string]string{"user_id": itoa(cs.UserID), "tariff": itoa(cs.TariffID)}}, now)
	})
	c.revokeAtGateway(ctx, cs.ID)
}
