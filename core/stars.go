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
// абонент и админы получают уведомление. Номер списания от Telegram уникален, повтор ничего не делает.
// first: это первое списание новой подписки, его номер нужен, чтобы отменить подписку в Telegram. Абонент забанен
// или перешёл на другой тариф: подписка отменяется в Telegram, следующих списаний без услуги не будет.
func (c *Core) ChargeRecurring(ctx context.Context, userID, tariffID int64, chargeID string, stars int64, first bool) (Subscription, error) {
	amount := stars * c.cfg.Int("stars.rate")
	if chargeID == "" || stars <= 0 || amount <= 0 {
		return Subscription{}, ErrInvalid
	}
	err := c.tx(ctx, func(tx Tx) error {
		now := c.clock.Now()
		if err := noteStarSub(tx, userID, tariffID, chargeID, first, now); err != nil {
			return err
		}
		p := Payment{UserID: userID, Gateway: "stars", Amount: amount, ExtAmount: stars, ExtCurrency: "XTR",
			Recurring: true, Status: PayPending, CreatedAt: now}
		var err error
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
		return enqueueAdmin(tx, AdminTask{Topic: TopicPayments, Key: "admin.payment_recurring",
			Vars: map[string]string{"user_id": itoa(userID), "stars": itoa(stars), "amount": itoa(amount)}}, now)
	})
	// Деньги этого списания уже на балансе (сейчас или при прошлой попытке). Повтор после сбоя
	// продления доводит его до конца, а отметка по номеру списания не даёт продлить дважды.
	if err != nil && !errors.Is(err, ErrDuplicate) {
		return Subscription{}, err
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
		if cur, err := tx.SubByUser(userID); err == nil && !cur.Trial && cur.TariffID != tariffID &&
			cur.Status == SubActive && cur.ExpiresAt.After(now) {
			return ErrOtherTariff
		} else if err != nil && !errors.Is(err, ErrNotFound) {
			return err
		}
		sub, err = c.buyTx(tx, userID, tariffID, recurringDays, requestKey("recurring_renew", chargeID), now)
		return err
	})
	if done {
		cur, serr := c.store.SubByUser(ctx, userID)
		if errors.Is(serr, ErrNotFound) {
			return Subscription{}, nil
		}
		return cur, serr
	}
	if err != nil {
		c.log.Warn("автоплатёж звёздами: деньги зачислены, продлить не вышло", "user", userID, "tariff", tariffID, "err", err)
		stop := errors.Is(err, ErrOtherTariff) || errors.Is(err, ErrBanned)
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

// RefundStars возвращает оплату Stars. Сначала возврат в Telegram, и только после его подтверждения
// отменяется зачисление: со счёта абонента списываются деньги, а если их не хватает, срок подписки.
// Если Telegram отказал, ничего не меняется, а ошибка несёт причину.
func (c *Core) RefundStars(ctx context.Context, adminID, paymentID int64) error {
	if _, err := c.readAs(ctx, adminID, PermOwner, "refund"); err != nil {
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
	err := c.asAdmin(ctx, adminID, PermOwner, "payment.refund", func(tx Tx, a Admin, now time.Time) (string, map[string]string, error) {
		if err := c.undoPayment(tx, p, now); err != nil {
			return "", nil, err
		}
		if err := c.ownerWeb(ctx, tx, a, "payment.refund", "платёж "+itoa(p.ID)+", "+itoa(p.Amount), now); err != nil {
			return "", nil, err
		}
		return itoa(p.ID), map[string]string{"amount": itoa(p.Amount)}, nil
	})
	if err != nil {
		c.log.Error("возврат прошёл в Telegram, но не отменён в базе", "payment", p.ID, "err", err)
	}
	return err
}

// undoPayment отменяет зачисление платежа после возврата.
// Абонент получает сообщение «платёж возвращён» один раз: статус меняется из «оплачен» только однажды.
func (c *Core) undoPayment(tx Tx, p Payment, now time.Time) error {
	ok, err := tx.MarkRefunded(p.ID, now)
	if err != nil || !ok {
		return err
	}
	vars := map[string]string{"amount": itoa(p.Amount), "gateway": p.Gateway, "payment_id": itoa(p.ID)}
	if err := enqueueNotify(tx, NotifyTask{UserID: p.UserID, Key: "notify.refunded", Vars: vars}, now); err != nil {
		return err
	}
	u, err := tx.User(p.UserID)
	if err != nil {
		return err
	}
	take := min(u.Balance, p.Amount)
	if take > 0 {
		if _, err := debit(tx, now, entry{UserID: p.UserID, Amount: take, Reason: ReasonRefund,
			Ref: RefRefund, RefID: p.ID}); err != nil {
			return err
		}
	}
	rest, err := c.closeGifts(tx, p.UserID, p.Amount-take, now)
	if err != nil || rest <= 0 {
		return err
	}
	sub, err := tx.SubByUser(p.UserID)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if sub.Trial || sub.Price <= 0 || sub.PeriodDays <= 0 {
		return nil
	}
	// Срезаем столько дней, сколько стоит невозвращённый остаток по цене подписки.
	cut := (rest*int64(sub.PeriodDays) + sub.Price - 1) / sub.Price
	sub.ExpiresAt = sub.ExpiresAt.Add(-time.Duration(cut) * day)
	if sub.ExpiresAt.Before(now) {
		sub.ExpiresAt = now
	}
	// Срез срока после возврата не открывает новый мягкий доступ: на этот период он уже использован.
	sub.GraceEndedAt = sub.ExpiresAt
	sub.UpdatedAt = now
	if _, err := tx.SaveSub(sub); err != nil {
		return err
	}
	return enqueueSync(tx, sub.ID, now)
}

// closeGifts закрывает незабранные подарки покупателя, начиная с новых, пока не покроет невозвращённый остаток:
// деньги за них уже ушли с возвратом платежа, поэтому на баланс ничего не зачисляется. Отдаёт, сколько осталось.
func (c *Core) closeGifts(tx Tx, userID, rest int64, now time.Time) (int64, error) {
	if rest <= 0 {
		return rest, nil
	}
	open, err := tx.OpenGifts(userID)
	if err != nil {
		return rest, err
	}
	for _, g := range open {
		if rest <= 0 {
			break
		}
		ok, err := tx.RefundGiftRow(g.ID, now)
		if err != nil {
			return rest, err
		}
		if !ok {
			continue
		}
		rest -= g.Price
		if err := enqueueNotify(tx, NotifyTask{UserID: userID, Key: "notify.gift_closed"}, now); err != nil {
			return rest, err
		}
	}
	return rest, nil
}

// StarsFor30 отдаёт цену автоплатежа звёздами на тариф: 30-дневный срок по текущему курсу, с округлением вверх.
// 0 значит, что автоплатёж звёздами недоступен: выключен, нет 30-дневного срока или курс не задан.
func (c *Core) StarsFor30(t Tariff) int64 {
	rate := c.cfg.Int("stars.rate")
	p, ok := t.period(30)
	if !c.cfg.Bool("stars.subscription") || !c.cfg.Bool("stars.enabled") || !ok || rate <= 0 || p.Price <= 0 {
		return 0
	}
	return (p.Price + rate - 1) / rate
}
