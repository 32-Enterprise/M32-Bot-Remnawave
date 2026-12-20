package core

import (
	"context"
	"errors"
	"time"
)

// Номер подписки, которую ведёт касса, не теряется: пока первого списания нет, он номер платежа в кассе, дальше
// его хранит согласие (хэш для поиска, сам номер зашифрованным). Согласие не включилось или отозвано, а касса
// списала: деньги идут на баланс, подписка отменяется у кассы, админы и абонент узнают об этом.

// subOff это подписка, которую надо отменить у кассы после коммита: по согласию из очереди отзыва (consent) или,
// если номер не удалось зашифровать, прямым вызовом кассы (ref).
type subOff struct {
	consent int64
	ref     string
}

// bindSubTx записывает подписку кассы за абонентом в той же транзакции, что и первое списание. Предложение согласия
// есть и номер зашифрован: автоплатёж включается. Номер не зашифровался: согласие записывается отозванным, подписка
// отменяется у кассы. Предложения уже нет (сутки без списания, отмена у кассы): номер записан отозванным согласием
// раньше, списание доводится как списание без живого согласия.
func (c *Core) bindSubTx(tx Tx, p Payment, sub string, now time.Time) (subOff, error) {
	hash := refHash(p.Gateway, sub)
	o, err := tx.OfferByPayment(p.ID)
	if errors.Is(err, ErrNotFound) {
		cs, err := tx.ConsentByRef(p.Gateway, hash)
		if errors.Is(err, ErrNotFound) {
			off := subOff{ref: sub}
			return off, c.strayNoticeTx(tx, p.UserID, p.Gateway, p.Amount, off, "notify.recurring_sub_stray", now)
		}
		if err != nil {
			return subOff{}, err
		}
		return c.strayTx(tx, cs, sub, now)
	}
	if err != nil {
		return subOff{}, err
	}
	if err := tx.DeleteOffer(p.ID); err != nil {
		return subOff{}, err
	}
	cs := Consent{UserID: p.UserID, Gateway: p.Gateway, MethodEnc: c.sealRef(p.Gateway, sub), TariffID: o.TariffID,
		Days: o.Days, Amount: o.Amount, Terms: o.Terms, Status: ConsentActive, CreatedAt: now, Scheduled: true, RefHash: hash}
	if cs.MethodEnc != "" {
		return subOff{}, c.switchConsentTx(tx, cs, now)
	}
	cs.Status, cs.RevokedAt = ConsentRevoked, now
	if _, err := tx.CreateConsent(cs); err != nil {
		return subOff{}, err
	}
	off := subOff{ref: sub}
	if err := enqueueNotify(tx, NotifyTask{UserID: p.UserID, Key: "notify.recurring_not_saved"}, now); err != nil {
		return off, err
	}
	return off, c.strayNoticeTx(tx, p.UserID, p.Gateway, o.Amount, off, "", now)
}

// strayTx доводит списание подписки, у которой нет живого согласия: деньги уже на балансе, согласие подписки
// отзывается, а её номер снова встаёт в очередь отмены у кассы (повтор отмены у кассы ничего не ломает).
// Другие согласия абонента не трогаются.
func (c *Core) strayTx(tx Tx, cs Consent, sub string, now time.Time) (subOff, error) {
	if cs.Status != ConsentRevoked {
		cs.Status, cs.RevokedAt = ConsentRevoked, now
	}
	off := subOff{consent: cs.ID}
	if cs.MethodEnc == "" {
		if cs.MethodEnc = c.sealRef(cs.Gateway, sub); cs.MethodEnc == "" {
			off = subOff{ref: sub}
		}
	}
	if err := tx.SaveConsent(cs); err != nil {
		return subOff{}, err
	}
	return off, c.strayNoticeTx(tx, cs.UserID, cs.Gateway, cs.Amount, off, "notify.recurring_sub_stray", now)
}

// strayNoticeTx пишет админам одну тревогу о списании без живого согласия: номер подписки в ней только тогда,
// когда его не удалось сохранить для отмены. userKey это сообщение абоненту, пусто: без сообщения.
func (c *Core) strayNoticeTx(tx Tx, userID int64, gateway string, amount int64, off subOff, userKey string, now time.Time) error {
	vars := map[string]string{"user_id": itoa(userID), "gateway": gateway, "amount": itoa(amount)}
	key := "admin.sub_stray"
	if off.ref != "" {
		key, vars["ref"] = "admin.sub_stray_ref", off.ref
	}
	if err := enqueueAdmin(tx, AdminTask{Topic: TopicPayments, Key: key, Vars: vars}, now); err != nil {
		return err
	}
	if userKey == "" {
		return nil
	}
	return enqueueNotify(tx, NotifyTask{UserID: userID, Key: userKey, Vars: map[string]string{"amount": itoa(amount)}}, now)
}

// keepSubTx записывает подписку кассы, которая так и не списала первый раз, отозванным согласием из предложения:
// по номеру позднее списание найдёт абонента. cancel ставит подписку в очередь отмены у кассы (false: касса уже
// отменила её сама).
func (c *Core) keepSubTx(tx Tx, o ConsentOffer, p Payment, cancel bool, now time.Time) error {
	cs := Consent{UserID: p.UserID, Gateway: p.Gateway, TariffID: o.TariffID, Days: o.Days, Amount: o.Amount,
		Terms: o.Terms, Status: ConsentRevoked, CreatedAt: o.CreatedAt, RevokedAt: now, Scheduled: true,
		RefHash: refHash(p.Gateway, p.ExternalID)}
	if cancel {
		cs.MethodEnc = c.sealRef(p.Gateway, p.ExternalID)
	}
	_, err := tx.CreateConsent(cs)
	return err
}

// sealRef шифрует номер подписки кассы. Не вышло: пусто.
func (c *Core) sealRef(gateway, ref string) string {
	if c.methods == nil {
		return ""
	}
	enc, err := c.methods.SealMethod(ref)
	if err != nil {
		c.log.Error("номер подписки кассы не зашифрован", "gateway", gateway)
		return ""
	}
	return enc
}

// cancelSub отменяет подписку у кассы после коммита: по согласию из очереди отзыва (сбой кассы повторит
// revokeSweep) или прямым вызовом, если номер не сохранился (тогда его уже получили админы).
func (c *Core) cancelSub(ctx context.Context, gateway string, off subOff) {
	if off.consent != 0 {
		c.revokeAtGateway(ctx, off.consent)
	}
	if off.ref == "" {
		return
	}
	if r, ok := c.revoker(gateway); ok {
		if err := r.Revoke(ctx, off.ref); err != nil {
			c.log.Warn("касса не отменила подписку, номер которой не сохранён", "gateway", gateway, "err", c.scrub(err.Error()))
		}
	}
}
