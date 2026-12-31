package core

import (
	"context"
	"errors"
	"strconv"
	"time"
)

// subDue это согласие подписки кассы, срок абонента по которому прошёл без продления: end конец срока, since
// момент, позже которого списание кассы нам неизвестно.
type subDue struct {
	cs         Consent
	end, since time.Time
}

// reconcileSubs ищет потерянные уведомления о продлении подписок, которые ведёт касса. Срок абонента прошёл больше
// subCallbackWait назад, а продления нет: уведомление о списании за этот срок уже должно было прийти. Касса говорит,
// списывала ли она после последнего пришедшего списания (но не раньше начала прошедшего срока): да, значит
// уведомление потерялось, админы получают одну тревогу. Спрашивается касса один раз за срок: согласие запоминает
// просрочку (overdueTx), и продление с баланса больше не ждёт кассу (autopayCovers), а позднее списание за этот срок
// не купит второй, если абонент продлил подписку сам (coveredByOther). Касса не отвечает: сверка спрашивает снова,
// но не дольше subCheckFor, потом просрочка запоминается без вопроса.
func (c *Core) reconcileSubs(ctx context.Context) {
	var due []subDue
	now := c.clock.Now()
	err := c.store.Tx(ctx, func(tx Tx) error {
		live, err := tx.LiveConsents()
		if err != nil {
			return err
		}
		for _, cs := range live {
			if !cs.Scheduled || cs.Status != ConsentActive || cs.Fails > 0 {
				continue
			}
			sub, err := tx.SubByUser(cs.UserID)
			if errors.Is(err, ErrNotFound) {
				continue
			}
			if err != nil {
				return err
			}
			d := subDue{cs: cs, end: sub.ExpiresAt, since: sub.ExpiresAt.Add(-time.Duration(cs.Days) * day)}
			if cs.NextAt.After(d.since) {
				d.since = cs.NextAt
			}
			// since не раньше end: срок не от списаний этого согласия (подписку после первого списания ещё не купили).
			if now.Sub(d.end) >= subCallbackWait && d.since.Before(d.end) {
				due = append(due, d)
			}
		}
		return nil
	})
	if err != nil {
		c.log.Warn("сверка подписок касс не прочитала согласия", "err", err)
		return
	}
	for _, d := range due {
		charged, ok := c.chargedSince(ctx, d)
		if !ok {
			if now.Sub(d.end) < subCallbackWait+subCheckFor {
				continue
			}
			c.log.Warn("касса не отвечает на сверку подписки: просрочка запомнена без вопроса", "gateway", d.cs.Gateway, "consent", d.cs.ID)
		}
		c.subOverdue(ctx, d, charged)
	}
}

// subCheckFor это сколько сверка спрашивает о подписке кассу, которая не отвечает: потом просрочка запоминается
// без вопроса, и продление с баланса не ждёт кассу.
const subCheckFor = time.Hour

// chargedSince спрашивает кассу, списывала ли она по подписке согласия позже d.since. Касса не умеет отвечать или
// номер подписки не расшифрован: ответ «нет», просрочка запоминается без вопроса. Касса не ответила: false вторым
// значением, сверка спросит снова (не дольше subCheckFor).
func (c *Core) chargedSince(ctx context.Context, d subDue) (charged, ok bool) {
	g, _ := c.gateway(d.cs.Gateway)
	ch, can := g.(SubscriptionChecker)
	if !can || c.methods == nil {
		return false, true
	}
	ref, err := c.methods.OpenMethod(d.cs.MethodEnc)
	if err != nil {
		c.log.Error("номер подписки кассы не расшифрован: ключ шифрования не тот", "consent", d.cs.ID)
		return false, true
	}
	charged, err = ch.ChargedSince(ctx, ref, d.since)
	if err != nil {
		c.log.Warn("касса не ответила на сверку подписки", "gateway", d.cs.Gateway, "consent", d.cs.ID, "err", c.scrub(err.Error()))
		return false, false
	}
	return charged, true
}

// subOverdue запоминает в согласии просрочку срока d.end, а если касса списала без уведомления (charged), один раз
// зовёт админов: уведомление можно повторить из кабинета кассы, и подписка продлится. Пока шёл вопрос к кассе,
// пришли списание, просрочка или отзыв (согласие или срок другие): ничего.
func (c *Core) subOverdue(ctx context.Context, d subDue, charged bool) {
	err := c.tx(ctx, func(tx Tx) error {
		now := c.clock.Now()
		cs, err := tx.Consent(d.cs.ID)
		if err != nil || cs.Status != ConsentActive || cs.Fails > 0 {
			return err
		}
		sub, err := tx.SubByUser(cs.UserID)
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		if err != nil || !sub.ExpiresAt.Equal(d.end) {
			return err
		}
		if charged {
			first, err := tx.AddNotice(cs.UserID, "sub_renewal_unseen", itoa(cs.ID)+":"+strconv.FormatInt(d.end.Unix(), 10), now)
			if err != nil {
				return err
			}
			if first {
				if err := enqueueAdmin(tx, AdminTask{Topic: TopicPayments, Key: "admin.sub_renewal_unseen", Vars: map[string]string{
					"user_id": itoa(cs.UserID), "gateway": cs.Gateway}}, now); err != nil {
					return err
				}
			}
		}
		return overdueTx(tx, cs, d.end)
	})
	if err != nil {
		c.log.Warn("сверка подписки кассы не записана", "consent", d.cs.ID, "err", err)
	}
}

// overdueSubs отдаёт подписки с автопродлением, срок которых кончился без продления кассой-подпиской
// (overdueOf): их AutoRenewDue продлевает и после конца срока.
func overdueSubs(tx Tx, before time.Duration, now time.Time) ([]Subscription, error) {
	live, err := tx.LiveConsents()
	if err != nil {
		return nil, err
	}
	var out []Subscription
	for _, cs := range live {
		s, err := tx.SubByUser(cs.UserID)
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if s.AutoRenew && !s.Trial && overdueOf(cs, s, renewWindow(s, before), now) {
			out = append(out, s)
		}
	}
	return out, nil
}

// overdueEnd говорит, что срок подписки s кончился без продления кассой-подпиской (overdueOf по живому согласию
// абонента).
func overdueEnd(tx Tx, s Subscription, window time.Duration, now time.Time) (bool, error) {
	cs, err := tx.LiveConsent(s.UserID)
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	return err == nil && overdueOf(cs, s, window, now), err
}

// overdueOf говорит, что согласие подписки кассы cs помнит просрочку именно того конца срока, которым кончилась
// подписка s, и после него прошло не больше window: до конца срока продление ждало кассу, такое же окно даётся
// после.
func overdueOf(cs Consent, s Subscription, window time.Duration, now time.Time) bool {
	return cs.Scheduled && cs.Status == ConsentActive && cs.Fails > 0 && cs.NextAt.Equal(s.ExpiresAt) &&
		!s.ExpiresAt.After(now) && now.Sub(s.ExpiresAt) <= window
}
