package core

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// recurringDays это срок автоплатежа звёздами. Другого Telegram не даёт.
const recurringDays = 30

// Refunder это касса, которая умеет возвращать оплату. У Stars возврат делает бот через Telegram.
type Refunder interface {
	Refund(ctx context.Context, p Payment, userTgID int64) error
}

// ErrAlreadyRefunded возвращает Refunder, когда Telegram отвечает, что оплата уже возвращена.
// Тогда возврат считается сделанным: так повтор после сбоя базы доводит отмену зачисления до конца.
var ErrAlreadyRefunded = errors.New("оплата уже возвращена")

// ChargeRecurring проводит очередное списание автоплатежа звёздами. Сначала платёж и зачисление по реально
// уплаченным звёздам и текущему курсу, отдельной транзакцией: Telegram звёзды уже списал, и деньги не должны
// пропасть ни при какой ошибке продления. Потом продление на 30 дней с баланса. Если продлить нельзя
// (тариф скрыт, абонент сменил тариф, денег по новой цене не хватает), деньги остаются на балансе,
// абонент и админы получают уведомление. Не хватает только на докупленные устройства: срок продлевается без них
// (starsNoDevices). Номер списания от Telegram уникален, повтор ничего не делает.
// first: это первое списание новой подписки, его номер нужен, чтобы отменить подписку в Telegram. Абонент забанен,
// перешёл на другой тариф или тариф ему больше не продаётся (скрыт, удалён, без нужного срока): подписка отменяется
// в Telegram, следующих списаний без услуги не будет.
// Первое списание второй подписки на тот же тариф, пока идёт первая (счёт выставлен до неё): вторая отменяется
// в Telegram сразу, её деньги остаются на балансе, продлевает первая.
func (c *Core) ChargeRecurring(ctx context.Context, userID, tariffID int64, chargeID string, stars int64, first bool) (Subscription, error) {
	amount := stars * c.cfg.Int("stars.rate")
	if chargeID == "" || stars <= 0 || amount <= 0 {
		return Subscription{}, ErrInvalid
	}
	twice := false
	err := c.tx(ctx, func(tx Tx) error {
		now := c.clock.Now()
		var err error
		if twice, err = noteStarSub(tx, userID, tariffID, chargeID, first, now); err != nil {
			return err
		}
		p := Payment{UserID: userID, Gateway: "stars", Amount: amount, ExtAmount: stars, ExtCurrency: "XTR",
			Recurring: true, Status: PayPending, CreatedAt: now}
		if p.ID, err = tx.CreatePayment(p); err != nil {
			return err
		}
		if ok, err := tx.MarkPaid(p.ID, chargeID, now); err != nil || !ok {
			return err
		}
		if _, err := credit(tx, now, entry{UserID: userID, Amount: amount, Reason: ReasonTopup,
			Ref: RefPayment, RefID: p.ID}); err != nil {
			return err
		}
		if err := c.welcomeBonus(tx, userID, now); err != nil {
			return err
		}
		if twice {
			if err := dropSecondStarSub(tx, userID, chargeID, amount, now); err != nil {
				return err
			}
		}
		return enqueueAdmin(tx, AdminTask{Topic: TopicPayments, Key: "admin.payment_recurring",
			Vars: map[string]string{"user_id": itoa(userID), "stars": itoa(stars), "amount": itoa(amount)}}, now)
	})
	// Деньги этого списания уже на балансе (сейчас или при прошлой попытке). Повтор после сбоя
	// продления доводит его до конца, а отметка по номеру списания не даёт продлить дважды.
	if err != nil && !errors.Is(err, ErrDuplicate) {
		return Subscription{}, err
	}
	if twice {
		return c.subAfterCharge(ctx, userID)
	}

	var sub Subscription
	done := false
	err = c.tx(ctx, func(tx Tx) error {
		now := c.clock.Now()
		fresh, err := tx.AddNotice(userID, "recurring_renew", chargeID, now)
		if err != nil {
			return err
		}
		if !fresh {
			done = true
			return nil
		}
		// Автоплатёж звёздами продлевает только свой тариф. Абонент перешёл на другой: смену назад он не ставит.
		if cur, err := tx.SubByUser(userID); err == nil && cur.switchWaits(tariffID, now) {
			return ErrOtherTariff
		} else if err != nil && !errors.Is(err, ErrNotFound) {
			return err
		}
		key := requestKey("recurring_renew", chargeID)
		sub, err = c.buyTx(tx, userID, tariffID, recurringDays, key, now)
		if errors.Is(err, ErrNotEnoughMoney) {
			sub, err = c.starsNoDevices(tx, userID, tariffID, key, now, err)
		}
		return err
	})
	if done {
		return c.subAfterCharge(ctx, userID)
	}
	if err != nil {
		c.log.Warn("автоплатёж звёздами: деньги зачислены, продлить не вышло", "user", userID, "tariff", tariffID, "err", err)
		stop := errors.Is(err, ErrOtherTariff) || errors.Is(err, ErrBanned) || permanent(err)
		if nerr := c.tx(ctx, func(tx Tx) error {
			now := c.clock.Now()
			if stop { // продлевать этой подпиской больше нечего: следующие списания ушли бы без услуги
				if _, err := cancelStarSubsTx(tx, userID, tariffID, now); err != nil {
					return err
				}
			}
			if err := enqueueNotify(tx, NotifyTask{UserID: userID, Key: "notify.recurring_failed",
				Vars: map[string]string{"amount": itoa(amount)}}, now); err != nil {
				return err
			}
			return enqueueAdmin(tx, AdminTask{Topic: TopicErrors, Key: "admin.recurring_failed",
				Vars: map[string]string{"user_id": itoa(userID), "tariff": itoa(tariffID)}}, now)
		}); nerr != nil {
			c.log.Error("автоплатёж звёздами: уведомление и отмена не записаны", "user", userID, "err", nerr)
		}
		return Subscription{}, err
	}
	return sub, nil
}

// starsNoDevices продлевает подписку автоплатежом звёздами без докупленных устройств: сумма в Telegram постоянная,
// и устройства, докупленные после оформления, в неё не входят. Они работают до конца оплаченного срока, как перед
// подаренными днями, абонент об этом узнаёт. Устройств нет или денег не хватает и на сам срок: ошибка short.
func (c *Core) starsNoDevices(tx Tx, userID, tariffID int64, key string, now time.Time, short error) (Subscription, error) {
	s, err := tx.SubByUser(userID)
	if errors.Is(err, ErrNotFound) || err == nil && s.renewDevices(tariffID, now) == 0 {
		return Subscription{}, short
	}
	if err != nil {
		return Subscription{}, err
	}
	s.endPaidDevices(now)
	if _, err := tx.SaveSub(s); err != nil {
		return Subscription{}, err
	}
	sub, err := c.buyTx(tx, userID, tariffID, recurringDays, key, now)
	if err != nil {
		return Subscription{}, err
	}
	return sub, enqueueNotify(tx, NotifyTask{UserID: userID, Key: "notify.stars_no_devices",
		Vars: map[string]string{"devices": s.ExtraDevicesUntil.Format("02.01.2006"), "until": sub.ExpiresAt.Format("02.01.2006")}}, now)
}

// subAfterCharge отдаёт подписку абонента после списания, которое её сейчас не продлевало. Нет подписки: пустая.
func (c *Core) subAfterCharge(ctx context.Context, userID int64) (Subscription, error) {
	cur, err := c.store.SubByUser(ctx, userID)
	if errors.Is(err, ErrNotFound) {
		return Subscription{}, nil
	}
	return cur, err
}

// CheckStarsSub проверяет, можно ли оформить автоплатёж звёздами на тариф tariffID: тариф есть и продаётся этому
// абоненту (скрытый только тому, у кого он уже есть, ErrTariffHidden), не встанет ждущей сменой и автоплатежа
// звёздами на него ещё нет. Telegram списывает раз в 30 дней от первой оплаты, а ждущая смена
// начнётся только после текущего тарифа: такой автоплатёж абонент подключит, когда текущий закончится
// (ErrSubscribeLater), как и подписку кассы. Второй автоплатёж на тот же тариф списывал бы второй раз за тот же срок
// (ErrStarsSubOn): отключённый не мешает оформить заново.
func (c *Core) CheckStarsSub(ctx context.Context, userID, tariffID int64) error {
	t, err := c.Tariff(ctx, tariffID)
	if err != nil {
		return err
	}
	if !t.Active {
		sub, err := c.store.SubByUser(ctx, userID)
		if err != nil && !errors.Is(err, ErrNotFound) {
			return err
		}
		if err != nil || !sub.ownTariff(tariffID) {
			return ErrTariffHidden
		}
	}
	queued, err := c.switchQueued(ctx, userID, tariffID)
	if err != nil {
		return err
	}
	if queued {
		return ErrSubscribeLater
	}
	return c.store.Tx(ctx, func(tx Tx) error {
		s, err := tx.StarSub(userID, tariffID)
		if err == nil && s.CanceledAt.IsZero() {
			return ErrStarsSubOn
		}
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		return err
	})
}

// RefundStars возвращает оплату Stars. Сначала возврат в Telegram, и только после его подтверждения
// отменяется зачисление: со счёта абонента списываются деньги, а если их не хватает, срок подписки.
// Если Telegram отказал, ничего не меняется, а ошибка несёт причину.
func (c *Core) RefundStars(ctx context.Context, actor Actor, paymentID int64) error {
	if _, err := c.readAs(ctx, actor, PermOwner, "refund"); err != nil {
		return err
	}
	var p Payment
	var u User
	if err := c.store.Tx(ctx, func(tx Tx) error {
		var err error
		if p, err = tx.Payment(paymentID); err != nil {
			return err
		}
		u, err = tx.User(p.UserID)
		return err
	}); err != nil {
		return err
	}
	if p.Gateway != "stars" || p.Status != PayPaid {
		return ErrInvalid
	}
	g, ok := c.gateway("stars")
	r, can := g.(Refunder)
	if !ok || !can {
		return ErrNoGateway
	}
	if u.TgID == 0 {
		return ErrInvalid // звёзды платят из Telegram: у абонента без Telegram такого платежа быть не может
	}
	if err := r.Refund(ctx, p, u.TgID); err != nil && !errors.Is(err, ErrAlreadyRefunded) {
		return fmt.Errorf("%w: %v", ErrRefundFailed, err)
	}
	err := c.asAdmin(ctx, actor, PermOwner, "payment.refund", func(tx Tx, a Admin, now time.Time) (string, map[string]string, error) {
		if err := c.undoPayment(tx, p, now); err != nil {
			return "", nil, err
		}
		// Сумма звёздами и рублями, как в других тревогах о звёздах: копейки бот пишет рублями.
		vars := map[string]string{"payment": itoa(p.ID), "stars": itoa(p.ExtAmount), "amount": itoa(p.Amount)}
		if err := c.ownerWebAlert(ctx, tx, a, "admin.owner_stars_refund", vars, now); err != nil {
			return "", nil, err
		}
		return itoa(p.ID), map[string]string{"amount": itoa(p.Amount)}, nil
	})
	if err != nil {
		c.log.Error("возврат прошёл в Telegram, но не отменён в базе", "payment", p.ID, "err", err)
	}
	return err
}

// undoPayment отменяет зачисление платежа после возврата: сначала бонусы за него (unwindRef), потом деньги самого
// платежа с баланса вместе с замороженными в открытой заявке на вывод (takeBack), чего не хватило, покрывает coverRest:
// ждущая смена тарифа, незабранные подарки, дни подписки. Снимается только остаток Amount - PartRefunded: записанные
// частичные возвраты админ правит по тревоге. Абонент получает сообщение «платёж возвращён» с этим остатком один раз:
// статус меняется из «оплачен» только однажды.
func (c *Core) undoPayment(tx Tx, p Payment, now time.Time) error {
	spent, err := refSpent(tx, p)
	if err != nil {
		return err
	}
	ok, err := tx.MarkRefunded(p.ID, now)
	if err != nil || !ok {
		return err
	}
	if err := c.unwindRef(tx, p, spent, now); err != nil {
		return err
	}
	rest := p.Amount - p.PartRefunded
	vars := map[string]string{"amount": itoa(rest), "gateway": p.Gateway, "payment_id": itoa(p.ID)}
	if err := enqueueNotify(tx, NotifyTask{UserID: p.UserID, Key: "notify.refunded", Vars: vars}, now); err != nil {
		return err
	}
	take, err := c.takeBack(tx, entry{UserID: p.UserID, Reason: ReasonRefund, Ref: RefRefund, RefID: p.ID}, rest, reasonOwnRefund, now)
	if err != nil {
		return err
	}
	return c.coverRest(tx, p.UserID, rest-take, now)
}

// StarsFor30 отдаёт цену автоплатежа звёздами на тариф для абонента: 30-дневный срок вместе с докупленными
// устройствами, как у продления (renewPrice), по текущему курсу, с округлением вверх. 0 значит, что автоплатёж
// звёздами недоступен: выключен, нет 30-дневного срока или курс не задан.
func (c *Core) StarsFor30(ctx context.Context, userID int64, t Tariff) (int64, error) {
	rate := c.cfg.Int("stars.rate")
	p, ok := t.period(recurringDays)
	if !c.cfg.Bool("stars.subscription") || !c.cfg.Bool("stars.enabled") || !ok || rate <= 0 || p.Price <= 0 {
		return 0, nil
	}
	sub, err := c.store.SubByUser(ctx, userID)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return 0, err
	}
	return (c.renewPrice(t, p, sub, err == nil, c.clock.Now()) + rate - 1) / rate, nil
}
