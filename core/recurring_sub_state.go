package core

import (
	"context"
	"errors"
	"strconv"
	"time"
)

// SubState это перемена у подписки, которую ведёт касса: о ней касса шлёт своё уведомление, без платежа.
type SubState string

const (
	SubStateActivated SubState = "activated" // подписка оформлена, деньги придут уведомлением о списании
	SubStatePastDue   SubState = "past_due"  // очередное списание не прошло, касса может списать позже
	SubStateCancelled SubState = "cancelled" // подписку отменили у кассы: абонент в банке, магазин или мы сами
	SubStateFailed    SubState = "failed"    // подписка не оформилась: привязка не прошла
)

// subscriptionState принимает уведомление кассы о перемене у подписки, которую она ведёт. Денег оно не двигает,
// повтор ничего не меняет. Незнакомое состояние пишется в журнал и ничего не меняет.
func (c *Core) subscriptionState(ctx context.Context, gateway string, ev GatewayEvent) error {
	if _, ok := c.subscriber(gateway); !ok || ev.Subscription == "" {
		c.log.Warn("уведомление о подписке не от кассы с подписками", "gateway", gateway)
		return nil
	}
	switch ev.SubState {
	case SubStateActivated:
		return nil // деньги придут уведомлением о списании
	case SubStateCancelled:
		return c.tx(ctx, func(tx Tx) error { return c.subCancelledTx(tx, gateway, ev.Subscription) })
	case SubStateFailed:
		return c.tx(ctx, func(tx Tx) error { return subFailedTx(tx, gateway, ev.Subscription) })
	case SubStatePastDue:
		return c.tx(ctx, func(tx Tx) error { return c.subPastDueTx(tx, gateway, ev.Subscription) })
	}
	c.log.Warn("касса прислала незнакомое состояние подписки", "gateway", gateway, "state", string(ev.SubState))
	return nil
}

// subCancelledTx: касса отменила подписку. Живое согласие с этим номером выключается без отзыва у кассы, абонент
// узнаёт, что автоплатёж выключен. Согласие уже выключено (отключили у нас, и касса подтверждает отмену, или это
// повтор): ничего. Согласия ещё нет, первое списание не дошло: предложение согласия у ждущего платежа становится
// отозванным согласием, иначе позднее списание включило бы автоплатёж, которого у кассы уже нет, а номер подписки
// после него потерялся бы.
func (c *Core) subCancelledTx(tx Tx, gateway, sub string) error {
	cs, err := tx.ConsentByRef(gateway, refHash(gateway, sub))
	if errors.Is(err, ErrNotFound) {
		p, err := subPaymentByRef(tx, gateway, sub)
		if err != nil || p.ID == 0 {
			return err
		}
		o, err := tx.OfferByPayment(p.ID)
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := tx.DeleteOffer(p.ID); err != nil {
			return err
		}
		return c.keepSubTx(tx, o, p, false, c.clock.Now())
	}
	if err != nil || cs.Status == ConsentRevoked {
		return err
	}
	now := c.clock.Now()
	cs.Status, cs.RevokedAt, cs.MethodEnc = ConsentRevoked, now, "" // касса уже отменила: отзывать у неё нечего
	if err := tx.SaveConsent(cs); err != nil {
		return err
	}
	return enqueueNotify(tx, NotifyTask{UserID: cs.UserID, Key: "notify.recurring_off_gateway"}, now)
}

// subFailedTx: подписка не оформилась. Ждущий платёж с этим номером закрывается как неудачный: денег касса не брала.
// Платёж уже зачислен (номер у него теперь номер списания) или закрыт: ничего.
func subFailedTx(tx Tx, gateway, sub string) error {
	p, err := subPaymentByRef(tx, gateway, sub)
	if err != nil || p.ID == 0 {
		return err
	}
	_, err = tx.SetPaymentStatus(p.ID, PayPending, PayFailed)
	return err
}

// subPastDueTx: очередное списание подписки не прошло. Абонент получает одно сообщение со ссылкой на оплату за
// период (отметка по согласию и сроку его подписки), согласие остаётся: касса может списать позже. Согласие
// запоминает просроченный период (overdueTx): позднее списание за него не купит второй срок, если абонент
// продлил подписку сам.
func (c *Core) subPastDueTx(tx Tx, gateway, sub string) error {
	cs, err := tx.ConsentByRef(gateway, refHash(gateway, sub))
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	if err != nil || cs.Status != ConsentActive {
		return err
	}
	now := c.clock.Now()
	period := ""
	if s, err := tx.SubByUser(cs.UserID); err == nil {
		period = strconv.FormatInt(s.ExpiresAt.Unix(), 10)
		if err := overdueTx(tx, cs, s.ExpiresAt); err != nil {
			return err
		}
	} else if !errors.Is(err, ErrNotFound) {
		return err
	}
	fresh, err := tx.AddNotice(cs.UserID, "recurring_past_due", itoa(cs.ID)+":"+period, now)
	if err != nil || !fresh {
		return err
	}
	return enqueueNotify(tx, NotifyTask{UserID: cs.UserID, Key: "notify.recurring_past_due",
		Vars: map[string]string{"amount": itoa(cs.Amount)}}, now)
}

// overdueTx запоминает в согласии подписки кассы, что списание за период до end не дошло: Fails больше нуля,
// NextAt это конец срока, который это списание продлевало. Уже запомнен более ранний период: он и остаётся.
// Отметку снимает списание кассы, которое продлевает подписку; позднее списание за срок, который абонент уже
// оплатил сам, её оставляет.
func overdueTx(tx Tx, cs Consent, end time.Time) error {
	if cs.Fails > 0 && !cs.NextAt.IsZero() {
		return nil
	}
	cs.Fails, cs.NextAt = 1, end
	return tx.SaveConsent(cs)
}

// coveredByOther говорит, что списание кассы в момент now это позднее списание за просроченный срок согласия cs,
// а срок абонента sub этот срок уже покрывает: абонент продлил подписку другим путём. Позднее списание приходит
// в первой половине срока после просроченного; позже приходит плановое списание за следующий срок, и оно
// продлевает подписку, как обычно.
func coveredByOther(cs Consent, sub Subscription, now time.Time) bool {
	if cs.Fails == 0 || cs.NextAt.IsZero() {
		return false
	}
	period := time.Duration(cs.Days) * day
	return now.Before(cs.NextAt.Add(period/2)) && !sub.ExpiresAt.Before(cs.NextAt.Add(period))
}

// subPaymentByRef отдаёт платёж подписки кассы, который ещё ждёт под номером подписки sub. Нет такого: пустой.
func subPaymentByRef(tx Tx, gateway, sub string) (Payment, error) {
	p, err := tx.PaymentByExt(gateway, sub)
	if errors.Is(err, ErrNotFound) || err == nil && !p.Recurring {
		return Payment{}, nil
	}
	return p, err
}

// subPayment говорит, что p это платёж подписки, которую ведёт касса: пока он ждёт, номер кассы у него это номер
// подписки, и зачисляет его только уведомление о первом списании. Списания подписки помечены так же, но создаются
// уже оплаченными, а сюда приходят только ждущие и истёкшие платежи.
func (c *Core) subPayment(p Payment) bool {
	_, ok := c.subscriber(p.Gateway)
	return ok && p.Recurring
}

// subCallbackWait это сколько ждём уведомления о списании подписки, прежде чем звать админов: касса досылает его
// повторами до получаса (Platega: три попытки за 30 минут). Первое списание идёт, когда абонент подтвердит подписку
// в банке, а на это у него тоже до получаса (subConfirmWait): уведомление о нём ждём от создания платежа дольше.
const (
	subCallbackWait = 35 * time.Minute
	subConfirmWait  = 30 * time.Minute
)

// subPaymentSeen доводит ответ кассы на сверку ждущего платежа подписки. Зачислить его сверка не может: номера
// списания у неё нет, а уведомление о том же списании потом зачислило бы его второй раз. Подписка не оформилась
// или отменена без списаний (PayFailed): платёж закрывается как неудачный, ответ true. Списание есть, а уведомления
// не было (ChargedUnseen или касса считает платёж оплаченным): платёж ждёт уведомления, его можно повторить
// из кабинета кассы. Админы получают одно сообщение, если зовёт сверка (alert) и уведомление не пришло за
// subConfirmWait и subCallbackWait от создания платежа: проверка абонентом идёт раньше, чем касса успела бы
// дослать уведомление.
func (c *Core) subPaymentSeen(ctx context.Context, p Payment, ev GatewayEvent, alert bool) bool {
	switch {
	case ev.Status == PayFailed:
		closed := false
		err := c.tx(ctx, func(tx Tx) error {
			var err error
			closed, err = tx.SetPaymentStatus(p.ID, PayPending, PayFailed)
			return err
		})
		if err != nil {
			c.log.Warn("платёж подписки не закрыт", "payment", p.ID, "err", err)
		}
		return closed
	case alert && (ev.ChargedUnseen || ev.Status == PayPaid) && c.clock.Now().Sub(p.CreatedAt) >= subConfirmWait+subCallbackWait:
		c.chargeUnseen(ctx, p)
	}
	return false
}

// chargeUnseen сообщает админам, что касса списала по подписке, а уведомления о списании не было. Один раз
// на платёж: сверка спрашивает кассу каждую минуту.
func (c *Core) chargeUnseen(ctx context.Context, p Payment) {
	err := c.tx(ctx, func(tx Tx) error {
		now := c.clock.Now()
		first, err := tx.AddNotice(p.UserID, "sub_charge_unseen", itoa(p.ID), now)
		if err != nil || !first {
			return err
		}
		return enqueueAdmin(tx, AdminTask{Topic: TopicPayments, Key: "admin.sub_charge_unseen", Vars: map[string]string{
			"payment": itoa(p.ID), "user_id": itoa(p.UserID), "gateway": p.Gateway}}, now)
	})
	if err != nil {
		c.log.Warn("сообщение о списании без уведомления не записано", "payment", p.ID, "err", err)
	}
}
