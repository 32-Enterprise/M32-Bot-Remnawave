package core

import (
	"context"
	"errors"
	"strconv"
	"time"
)

// Исход уведомления о списании подписки кассы.
const (
	subRenew  = iota + 1 // списание по живому согласию: продление
	subFirst             // первое списание: зачислен платёж, которым подписку оформили
	subStray             // списание подписки без живого согласия: деньги на балансе, подписка отменяется
	subRepeat            // повтор уведомления о зачисленном списании по живому согласию: продление, если его ещё нет
)

// subscriptionCharge принимает уведомление кассы о списании по подписке, которую ведёт касса. Платежа у нас ещё нет:
// он создаётся здесь на сумму согласия, зачисляется по обычным правилам (сумма из уведомления обязана совпасть),
// потом подписка продлевается покупкой тарифа. Продлить нельзя (тариф скрыт, цена выросла, бан, другой тариф):
// деньги остаются на балансе, абонент и админы получают сообщение, а подписка у кассы отменяется.
// Живого согласия с таким номером подписки нет: ждущий платёж подписки это первое списание (firstChargeTx),
// иначе согласие подписки отозвано или не включилось, и списание идёт на баланс (strayTx).
// Повтор уведомления о списании, которое уже зачислено, продлевает подписку, если продления ещё нет (repeatTx):
// сбой базы после зачисления касса получает ошибкой, и её повтор доводит продление. Деньги первого списания идут
// на покупку из выбора, и его повтор ничего не меняет.
// handled false значит, что это не списание подписки (первый платёж уже наш или номер платежа известен).
func (c *Core) subscriptionCharge(ctx context.Context, gateway string, ev GatewayEvent) (bool, error) {
	if _, ok := c.subscriber(gateway); !ok {
		return false, nil
	}
	var cs Consent
	var first, seen Payment
	var off subOff
	kind := 0
	err := c.tx(ctx, func(tx Tx) error {
		// Сбой базы при поиске это не «не найдено»: касса получит ошибку и пришлёт уведомление снова.
		if ev.PaymentID != 0 {
			if err := notSubCharge(tx.Payment(ev.PaymentID)); err != nil {
				return err
			}
		}
		p, err := tx.PaymentByExt(gateway, ev.ExternalID)
		if err == nil {
			if cs, err = repeatTx(tx, gateway, ev, p); err == nil {
				kind = subRepeat
			}
			return err
		}
		if !errors.Is(err, ErrNotFound) {
			return err
		}
		now := c.clock.Now()
		cs, err = tx.ConsentByRef(gateway, refHash(gateway, ev.Subscription))
		known := err == nil
		if err != nil && !errors.Is(err, ErrNotFound) {
			return err
		}
		if known && cs.Status == ConsentActive {
			kind = subRenew
			return c.subChargeTx(tx, gateway, cs, ev, now)
		}
		first, seen, off, err = c.firstChargeTx(tx, gateway, ev, now)
		if !errors.Is(err, errNotSubscriptionCharge) {
			kind = subFirst
			return err
		}
		if !known {
			return err
		}
		kind = subStray
		if err := c.subChargeTx(tx, gateway, cs, ev, now); err != nil {
			return err
		}
		off, err = c.strayTx(tx, cs, ev.Subscription, now)
		return err
	})
	if errors.Is(err, errNotSubscriptionCharge) {
		return false, nil // подписки такой у нас не было: обычный путь вернёт «не найден»
	}
	if kind == subFirst {
		// Согласие записано в той же транзакции: сохранять способ после зачисления уже нечего.
		ev.PaymentID, ev.Method = seen.ID, ""
		err = c.afterCredit(ctx, gateway, ev, first, seen, err)
		if err == nil {
			c.cancelSub(ctx, gateway, off)
		}
		return true, err
	}
	if err != nil {
		if errors.Is(err, ErrAmountMismatch) {
			c.log.Warn("списание подписки кассы на другую сумму не зачислено", "gateway", gateway, "consent", cs.ID)
			_ = c.ReportError(ctx, "admin.amount_mismatch_sub", map[string]string{"user_id": itoa(cs.UserID), "gateway": gateway})
		}
		return true, err
	}
	if kind == subRenew || kind == subRepeat {
		return true, c.renewSubscription(ctx, cs, ev.ExternalID)
	}
	c.cancelSub(ctx, gateway, off)
	return true, nil
}

var errNotSubscriptionCharge = errors.New("не списание подписки")

// subChargeTx зачисляет списание подписки кассы на баланс абонента согласия cs: платёж создаётся на сумму согласия,
// сумма из уведомления обязана с ней совпасть.
func (c *Core) subChargeTx(tx Tx, gateway string, cs Consent, ev GatewayEvent, now time.Time) error {
	p := Payment{UserID: cs.UserID, Gateway: gateway, Amount: cs.Amount, ExtAmount: cs.Amount, ExtCurrency: "RUB",
		Recurring: true, Status: PayPending, CreatedAt: now}
	var err error
	if p.ID, err = tx.CreatePayment(p); err != nil {
		return err
	}
	ev.PaymentID = p.ID
	_, _, err = c.creditTx(tx, gateway, ev, now)
	return err
}

// firstChargeTx зачисляет первое списание подписки, которую ведёт касса. Согласия ещё нет, а платёж, которым абонент
// оформил подписку, ждёт под номером подписки: касса выдала его вместо номера платежа. Номер кассы у платежа
// меняется на номер списания в той же транзакции, поэтому повтор уведомления найдёт платёж уже оплаченным,
// а номер подписки переходит в согласие (bindSubTx), и следующее списание найдёт его. Зачисляется только платёж
// подписки, который ещё не оплачен (ждёт, истёк или закрыт как неудачный: деньги касса всё равно взяла).
// Отметка продления по номеру списания пишется тут же: повтор уведомления узнаётся как повтор списания (repeatTx)
// и второй срок не покупает. Первый платёж абонент оплатил сам, как пополнение, а покупка из выбора идёт после
// зачисления и может не выйти (цена выросла, выбор устарел): «Баланс пополнен» говорит ему, что деньги на балансе.
func (c *Core) firstChargeTx(tx Tx, gateway string, ev GatewayEvent, now time.Time) (Payment, Payment, subOff, error) {
	if ev.ExternalID == "" {
		return Payment{}, Payment{}, subOff{}, errNotSubscriptionCharge
	}
	p, err := tx.PaymentByExt(gateway, ev.Subscription)
	if errors.Is(err, ErrNotFound) {
		return Payment{}, Payment{}, subOff{}, errNotSubscriptionCharge
	}
	if err != nil {
		return Payment{}, Payment{}, subOff{}, err
	}
	if !p.Recurring || p.Status == PayPaid || p.Status == PayRefunded {
		return Payment{}, Payment{}, subOff{}, errNotSubscriptionCharge
	}
	if err := tx.SetPaymentExt(p.ID, ev.ExternalID, p.ExtAmount, p.ExtCurrency); err != nil {
		return Payment{}, Payment{}, subOff{}, err
	}
	ev.PaymentID = p.ID
	credited, seen, err := c.creditTx(tx, gateway, ev, now)
	if err != nil || credited.ID == 0 {
		return credited, seen, subOff{}, err
	}
	if _, err := tx.AddNotice(credited.UserID, "recurring_sub", ev.ExternalID, now); err != nil {
		return credited, seen, subOff{}, err
	}
	if err := enqueueNotify(tx, NotifyTask{UserID: credited.UserID, Key: "notify.topup",
		Vars: map[string]string{"amount": itoa(credited.Amount)}}, now); err != nil {
		return credited, seen, subOff{}, err
	}
	off, err := c.bindSubTx(tx, credited, ev.Subscription, now)
	return credited, seen, off, err
}

// repeatTx узнаёт повтор уведомления о списании подписки, которое уже зачислено платежом p по живому согласию
// с тем же абонентом. Отдаёт согласие, иначе errNotSubscriptionCharge, и повтор идёт обычным путём. Повтор первого
// списания тоже узнаётся, но ничего не продлевает: его отметку продления записал firstChargeTx.
func repeatTx(tx Tx, gateway string, ev GatewayEvent, p Payment) (Consent, error) {
	if p.Status != PayPaid {
		return Consent{}, errNotSubscriptionCharge
	}
	cs, err := tx.ConsentByRef(gateway, refHash(gateway, ev.Subscription))
	if errors.Is(err, ErrNotFound) || err == nil && (cs.Status != ConsentActive || cs.UserID != p.UserID) {
		return Consent{}, errNotSubscriptionCharge
	}
	return cs, err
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
// Как у попытки списания (renewAttempt): если это позднее списание за просроченный период, а срок абонента его
// уже покрывает, второй срок не покупается, деньги остаются на балансе. Продлить нельзя (renewRefused): деньги
// остаются на балансе, согласие отзывается, подписка у кассы отменяется. Другая ошибка (сбой базы) возвращается:
// согласие остаётся, касса пришлёт уведомление снова, и повтор продлит.
func (c *Core) renewSubscription(ctx context.Context, cs Consent, chargeID string) error {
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
		sub, err := tx.SubByUser(cs.UserID)
		if err == nil && sub.switchWaits(cs.TariffID, now) {
			return ErrOtherTariff
		} else if err != nil && !errors.Is(err, ErrNotFound) {
			return err
		}
		// Позднее списание за просроченный период, который абонент уже продлил сам: деньги остаются на балансе,
		// отметка просрочки тоже, и продление с баланса не ждёт кассу. Остальные списания продлевают подписку,
		// снимают отметку и становятся последним пришедшим.
		if err == nil && coveredByOther(cur, sub, now) {
			return enqueueNotify(tx, NotifyTask{UserID: cs.UserID, Key: "notify.recurring_sub_covered",
				Vars: map[string]string{"amount": itoa(cs.Amount)}}, now)
		}
		cur.Fails, cur.NextAt = 0, now
		if err := tx.SaveConsent(cur); err != nil {
			return err
		}
		sub, err = c.buyTx(tx, cs.UserID, cs.TariffID, cs.Days, requestKey("recurring_sub", chargeID), now)
		if err != nil {
			return err
		}
		return enqueueNotify(tx, NotifyTask{UserID: cs.UserID, Key: "notify.recurring_ok",
			Vars: map[string]string{"until": sub.ExpiresAt.Format("02.01.2006"), "amount": strconv.FormatInt(cs.Amount, 10)}}, now)
	})
	if err == nil {
		return nil
	}
	if !renewRefused(err) {
		c.log.Warn("подписка кассы: деньги зачислены, продление ждёт повтора уведомления", "user", cs.UserID, "consent", cs.ID, "err", err)
		return err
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
	return nil
}

// renewRefused говорит, что продлить подписку по списанию нельзя и повтор не поможет: согласие уже не живо,
// абонент на другом тарифе или ждёт смены, тариф или срок пропали, бан, не хватает денег (цена выросла).
func renewRefused(err error) bool {
	var need *NeedMoney
	return errors.As(err, &need) || permanent(err) || errors.Is(err, ErrBanned) || errors.Is(err, ErrPlanQueued) ||
		errors.Is(err, ErrOtherTariff) || errors.Is(err, ErrNoConsent)
}
