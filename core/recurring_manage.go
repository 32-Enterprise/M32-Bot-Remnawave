package core

import (
	"context"
	"errors"
	"strconv"
	"time"
)

// DisableRecurring отключает автоплатёж абонента одним действием: списаний больше нет, способ оплаты отзывается
// у кассы, автоплатёж звёздами отменяется в Telegram через очередь. Недоступная касса отключению не мешает:
// отзыв повторяет фоновая задача. Отключать нечего: ErrNoConsent.
func (c *Core) DisableRecurring(ctx context.Context, userID int64) error {
	var cs Consent
	err := c.tx(ctx, func(tx Tx) error {
		var err error
		cs, err = disableRecurringTx(tx, userID, c.clock.Now())
		return err
	})
	if err != nil {
		return err
	}
	c.revokeAtGateway(ctx, cs.ID)
	return nil
}

// AdminDisableRecurring отключает автоплатёж абонента от имени админа: списаний больше нет, способ оплаты отзывается
// у кассы, автоплатёж звёздами отменяется, абонент получает сообщение. Нужно право grant: действие влияет на деньги
// абонента. Запись в журнале действий идёт в той же транзакции.
func (c *Core) AdminDisableRecurring(ctx context.Context, actor Actor, userID int64) error {
	var cs Consent
	err := c.asAdmin(ctx, actor, PermGrant, "recurring.disable", func(tx Tx, _ Admin, now time.Time) (string, map[string]string, error) {
		var err error
		if cs, err = disableRecurringTx(tx, userID, now); err != nil {
			return "", nil, err
		}
		if err := enqueueNotify(tx, NotifyTask{UserID: userID, Key: "notify.recurring_off_admin"}, now); err != nil {
			return "", nil, err
		}
		return userTarget(userID), map[string]string{"consent": itoa(cs.ID), "amount": itoa(cs.Amount)}, nil
	})
	if err == nil {
		c.revokeAtGateway(ctx, cs.ID)
	}
	return err
}

// disableRecurringTx отзывает согласие на автоплатёж и отменяет автоплатежи звёздами. Отдаёт отозванное согласие
// (пустое, если его не было). Нет ни того, ни другого: ErrNoConsent.
func disableRecurringTx(tx Tx, userID int64, now time.Time) (Consent, error) {
	cs, err := tx.LiveConsent(userID)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return Consent{}, err
	}
	if err == nil {
		cs.Status, cs.RevokedAt = ConsentRevoked, now
		if err := tx.SaveConsent(cs); err != nil {
			return Consent{}, err
		}
	}
	n, err := cancelStarSubsTx(tx, userID, 0, now)
	if err != nil {
		return Consent{}, err
	}
	if cs.ID == 0 && n == 0 {
		return Consent{}, ErrNoConsent
	}
	return cs, nil
}

// revokeAtGateway отзывает способ оплаты отозванного согласия у кассы и стирает его у нас.
// Сбой кассы оставляет способ зашифрованным до следующей попытки.
func (c *Core) revokeAtGateway(ctx context.Context, id int64) {
	var cs Consent
	if err := c.store.Tx(ctx, func(tx Tx) error {
		var err error
		cs, err = tx.Consent(id)
		return err
	}); err != nil || cs.Status != ConsentRevoked || cs.MethodEnc == "" {
		return
	}
	if r, ok := c.revoker(cs.Gateway); ok && c.methods != nil {
		method, err := c.methods.OpenMethod(cs.MethodEnc)
		if err != nil {
			c.log.Error("способ оплаты не расшифрован, отзыв у кассы не сделан", "consent", cs.ID)
			return
		}
		if err := r.Revoke(ctx, method); err != nil {
			c.log.Warn("касса не отозвала способ оплаты, повторим", "gateway", cs.Gateway, "consent", cs.ID, "err", c.scrub(err.Error()))
			return
		}
	}
	if err := c.tx(ctx, func(tx Tx) error {
		cur, err := tx.Consent(id)
		if err != nil {
			return err
		}
		cur.MethodEnc = ""
		return tx.SaveConsent(cur)
	}); err != nil {
		c.log.Warn("способ оплаты отозван у кассы, но не стёрт у нас", "consent", id, "err", err)
	}
}

// revokeSweep доводит до конца отзывы, которые не прошли сразу, и отзывы способов замещённых согласий.
func (c *Core) revokeSweep(ctx context.Context) {
	var list []Consent
	if err := c.store.Tx(ctx, func(tx Tx) error {
		var err error
		list, err = tx.RevokedWithMethod()
		return err
	}); err != nil {
		c.log.Warn("отозванные способы оплаты не прочитаны", "err", err)
		return
	}
	for _, cs := range list {
		c.revokeAtGateway(ctx, cs.ID)
	}
}

// ConfirmConsent подтверждает новые условия приостановленного согласия (цена или тариф изменились): сохранённый
// способ оплаты остаётся, согласие записывается заново с новой суммой и текстом условий (proposal, при ждущей смене
// на её тариф и срок, и до дня смены тоже). tariffID и amount это то, что абонент видел на экране: не совпали
// с текущими, ErrConsentChanged и экран показывается заново. Приостановленное двумя отказами согласие так не включить:
// способ мог перестать работать, нужна новая оплата с согласием.
func (c *Core) ConfirmConsent(ctx context.Context, userID, tariffID, amount int64) (Consent, error) {
	if err := c.asUser(ctx, userID, userAct{legal: true}, "", nil); err != nil {
		return Consent{}, err
	}
	if !c.RecurringOn() {
		return Consent{}, ErrRecurringOff
	}
	var out Consent
	err := c.tx(ctx, func(tx Tx) error {
		now := c.clock.Now()
		old, err := tx.LiveConsent(userID)
		if errors.Is(err, ErrNotFound) {
			return ErrNoConsent
		}
		if err != nil {
			return err
		}
		if old.Status != ConsentPaused || (old.Why != PausePrice && old.Why != PauseTariff) {
			return ErrInvalid
		}
		sub, err := tx.SubByUser(userID)
		if err != nil {
			return err
		}
		if sub.Status != SubActive {
			return ErrInvalid
		}
		pr, err := c.proposal(tx, userID)
		if err != nil {
			return err
		}
		if pr.TariffID != tariffID || pr.Amount != amount {
			return ErrConsentChanged
		}
		next := Consent{UserID: userID, Gateway: old.Gateway, MethodEnc: old.MethodEnc, TariffID: pr.TariffID, Days: pr.Days,
			Amount: pr.Amount, Terms: pr.Terms, Status: ConsentActive, CreatedAt: now}
		old.Status, old.RevokedAt, old.MethodEnc = ConsentRevoked, now, "" // способ перешёл к новому согласию: у кассы его не отзываем
		if err := tx.SaveConsent(old); err != nil {
			return err
		}
		if next.ID, err = tx.CreateConsent(next); err != nil {
			return err
		}
		out = next
		return enqueueNotify(tx, NotifyTask{UserID: userID, Key: "notify.recurring_on",
			Vars: map[string]string{"tariff": pr.Tariff, "amount": itoa(pr.Amount), "days": strconv.Itoa(pr.Days)}}, now)
	})
	return out, err
}

// revokeConsentTx отзывает живое согласие абонента внутри транзакции. Отдаёт его номер, 0 если согласия нет.
// Способ у кассы отзывает revokeAtGateway после коммита.
func revokeConsentTx(tx Tx, userID int64, now time.Time) (int64, error) {
	cs, err := tx.LiveConsent(userID)
	if errors.Is(err, ErrNotFound) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	cs.Status, cs.RevokedAt = ConsentRevoked, now
	return cs.ID, tx.SaveConsent(cs)
}

// autopayCovers говорит, что продлением этой подписки занимается автоплатёж, а не баланс, и отдаёт его согласие.
func autopayCovers(tx Tx, s Subscription) (Consent, bool, error) {
	cs, err := tx.LiveConsent(s.UserID)
	if errors.Is(err, ErrNotFound) {
		return cs, false, nil
	}
	if err != nil {
		return cs, false, err
	}
	if cs.Status != ConsentActive || cs.TariffID != s.TariffID || cs.Days != s.PeriodDays {
		return cs, false, nil
	}
	if cs.Scheduled {
		// Подписку ведёт касса. Прошлый срок она не продлила (просрочка, Fails больше нуля): продление с баланса её
		// не ждёт, а позднее списание кассы за тот срок второй срок не купит (coveredByOther).
		return cs, cs.Fails == 0, nil
	}
	// Следующее списание не раньше окончания (повтор после отказа через сутки или списание этого срока вернули):
	// автоплатёж не успевает, продлевает баланс.
	if !cs.NextAt.Before(s.ExpiresAt) {
		return cs, false, nil
	}
	return cs, true, nil
}
