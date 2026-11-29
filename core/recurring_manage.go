package core

import (
	"context"
	"errors"
	"strconv"
	"time"
)

// DisableRecurring отключает автоплатёж абонента одним действием: списаний больше нет, способ оплаты отзывается
// у кассы. Недоступная касса отключению не мешает: отзыв повторяет фоновая задача.
func (c *Core) DisableRecurring(ctx context.Context, userID int64) error {
	var id int64
	err := c.tx(ctx, func(tx Tx) error {
		cs, err := tx.LiveConsent(userID)
		if errors.Is(err, ErrNotFound) {
			return ErrNoConsent
		}
		if err != nil {
			return err
		}
		cs.Status, cs.RevokedAt = ConsentRevoked, c.clock.Now()
		id = cs.ID
		return tx.SaveConsent(cs)
	})
	if err != nil {
		return err
	}
	c.revokeAtGateway(ctx, id)
	return nil
}

// AdminDisableRecurring отключает автоплатёж абонента от имени админа: списаний больше нет, способ оплаты отзывается
// у кассы, абонент получает сообщение. Нужно право grant: действие влияет на деньги абонента. Запись в журнале
// действий идёт в той же транзакции.
func (c *Core) AdminDisableRecurring(ctx context.Context, actorTg, userID int64) error {
	var id int64
	err := c.asAdmin(ctx, actorTg, PermGrant, "recurring.disable", func(tx Tx, _ Admin, now time.Time) (string, map[string]string, error) {
		cs, err := tx.LiveConsent(userID)
		if errors.Is(err, ErrNotFound) {
			return "", nil, ErrNoConsent
		}
		if err != nil {
			return "", nil, err
		}
		cs.Status, cs.RevokedAt = ConsentRevoked, now
		if err := tx.SaveConsent(cs); err != nil {
			return "", nil, err
		}
		id = cs.ID
		if err := enqueueNotify(tx, NotifyTask{UserID: userID, Key: "notify.recurring_off_admin"}, now); err != nil {
			return "", nil, err
		}
		return userTarget(userID), map[string]string{"consent": itoa(cs.ID), "amount": itoa(cs.Amount)}, nil
	})
	if err == nil {
		c.revokeAtGateway(ctx, id)
	}
	return err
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
	if r, ok := c.recurrer(cs.Gateway); ok && c.methods != nil {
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
// способ оплаты остаётся, согласие записывается заново с новой суммой и текстом условий. Приостановленное
// двумя отказами согласие так не включить: способ мог перестать работать, нужна новая оплата с согласием.
func (c *Core) ConfirmConsent(ctx context.Context, userID int64) (Consent, error) {
	if err := c.serving(ctx, userID); err != nil {
		return Consent{}, err
	}
	if err := c.legalOK(ctx, userID); err != nil {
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
		if sub.Status != SubActive || sub.Trial || sub.NextTariffID != 0 {
			return ErrInvalid
		}
		t, err := tx.Tariff(sub.TariffID)
		if err != nil {
			return err
		}
		p, ok := t.period(sub.PeriodDays)
		if !ok || p.Price <= 0 {
			return ErrNoPeriod
		}
		u, err := tx.User(userID)
		if err != nil {
			return err
		}
		next := Consent{UserID: userID, Gateway: old.Gateway, MethodEnc: old.MethodEnc, TariffID: t.ID, Days: sub.PeriodDays,
			Amount: p.Price, Terms: c.renderTerms(u.Lang, t.Name, p.Price, sub.PeriodDays), Status: ConsentActive, CreatedAt: now}
		old.Status, old.RevokedAt, old.MethodEnc = ConsentRevoked, now, "" // способ перешёл к новому согласию: у кассы его не отзываем
		if err := tx.SaveConsent(old); err != nil {
			return err
		}
		if next.ID, err = tx.CreateConsent(next); err != nil {
			return err
		}
		out = next
		return enqueueNotify(tx, NotifyTask{UserID: userID, Key: "notify.recurring_on",
			Vars: map[string]string{"tariff": t.Name, "amount": itoa(p.Price), "days": strconv.Itoa(sub.PeriodDays)}}, now)
	})
	return out, err
}

// autopayCovers говорит, что продлением этой подписки занимается автоплатёж, а не баланс.
func autopayCovers(tx Tx, s Subscription) (bool, error) {
	cs, err := tx.LiveConsent(s.UserID)
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return cs.Status == ConsentActive && cs.TariffID == s.TariffID && cs.Days == s.PeriodDays, nil
}
