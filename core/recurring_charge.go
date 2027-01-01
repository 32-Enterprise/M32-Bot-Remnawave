package core

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"
)

const (
	// consentMaxFails это число отказов подряд, после которого согласие приостанавливается.
	consentMaxFails = 2
	// chargeRetry это пауза между попыткой и её повтором.
	chargeRetry = 24 * time.Hour
	// attemptStale это сколько попытка ждёт подтверждения кассы, прежде чем считаться неудачной.
	attemptStale = 2 * time.Hour
	// consentYoung это срок после согласия, пока подписка могла ещё не купиться (покупка идёт сразу после оплаты).
	consentYoung = time.Hour
)

// ChargeDue идёт по согласиям: проверяет, что условия не изменились, списывает перед окончанием подписки,
// разбирает ждущие попытки и отзывает у кассы отключённые способы. Возвращает, сколько списаний отправлено кассам.
func (c *Core) ChargeDue(ctx context.Context) (int, error) {
	var live []Consent
	if err := c.store.Tx(ctx, func(tx Tx) error {
		var err error
		live, err = tx.LiveConsents()
		return err
	}); err != nil {
		return 0, err
	}
	sent := 0
	for _, cs := range live {
		if cs.Status != ConsentActive {
			continue
		}
		ok, err := c.chargeOne(ctx, cs.ID)
		if err != nil {
			c.log.Warn("автоплатёж: списание не отправлено", "consent", cs.ID, "err", err)
			continue
		}
		if ok {
			sent++
		}
	}
	if err := c.settleAttempts(ctx); err != nil {
		c.log.Warn("автоплатёж: ждущие попытки не разобраны", "err", err)
	}
	c.dropOffers(ctx) // до отзыва: подписку кассы из закрытого предложения отменит этот же прогон
	c.revokeSweep(ctx)
	return sent, nil
}

// consentQueued говорит, что согласие дано на тариф и срок ждущей смены подписки: следующий срок оплатила смена,
// согласие списывает в конце её срока.
func consentQueued(cs Consent, s Subscription) bool {
	return s.Status == SubActive && s.NextTariffID != 0 && s.NextTariffID == cs.TariffID && s.NextDays == cs.Days
}

// consentFits говорит, что подписка по тарифу и сроку та, на которую дано согласие.
func consentFits(cs Consent, s Subscription) bool {
	if s.Status != SubActive || s.NextTariffID != 0 {
		return false
	}
	tariffID, days := s.consentPlan()
	return tariffID == cs.TariffID && days == cs.Days
}

// review сверяет согласие с подпиской и ценой. Условия изменились: согласие приостанавливается
// и абонент получает просьбу подтвердить новые. Отдаёт подписку и true, если по согласию можно списывать.
func (c *Core) review(tx Tx, cs Consent, now time.Time) (Subscription, bool, error) {
	t, terr := tx.Tariff(cs.TariffID)
	if terr != nil && !errors.Is(terr, ErrNotFound) {
		return Subscription{}, false, terr
	}
	sub, err := tx.SubByUser(cs.UserID)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return Subscription{}, false, err
	}
	has := err == nil
	price, hasPeriod := int64(0), false
	if terr == nil {
		var p Period
		if p, hasPeriod = t.period(cs.Days); hasPeriod {
			price = c.renewPrice(t, p, sub, has, now)
		}
	}
	switch {
	case !hasPeriod || price != cs.Amount:
		return sub, false, c.pause(tx, cs, PausePrice, now)
	case has && consentQueued(cs, sub):
		return sub, false, nil // до смены списывать нечего, условия те
	case !has || !consentFits(cs, sub):
		if tariffID, _ := sub.consentPlan(); has && sub.Status != SubActive && tariffID == cs.TariffID {
			// Подписка или платный пробный кончились: списывать нечего, согласие ждёт новой покупки.
			return sub, false, nil
		}
		if now.Sub(cs.CreatedAt) < consentYoung {
			return sub, false, nil // покупка сразу после оплаты ещё не прошла
		}
		return sub, false, c.pause(tx, cs, PauseTariff, now)
	case sub.Trial && !t.Active:
		// Скрытый тариф после пробного не продаётся (planBuy), с баланса его тоже не купят: списывать нечего.
		// Условия не менялись, согласие остаётся: тариф откроют до конца пробного, спишется как обычно.
		return sub, false, nil
	}
	return sub, true, nil
}

// pause приостанавливает согласие и говорит об этом абоненту: уведомление несёт тариф и сумму, на которые согласие
// можно подтвердить. Абонент сменил тариф: оно называет тариф, на который был автоплатёж.
func (c *Core) pause(tx Tx, cs Consent, why string, now time.Time) error {
	if cs.Scheduled {
		// Подписку ведёт касса с прежней суммой: её отменяет revokeSweep, абонента просим оформить заново.
		cs.Status, cs.RevokedAt, cs.Why = ConsentRevoked, now, why
	} else {
		cs.Status, cs.Why, cs.PausedAt = ConsentPaused, why, now
	}
	if err := tx.SaveConsent(cs); err != nil {
		return err
	}
	name, amount := "", cs.Amount
	if pr, err := c.proposal(tx, cs.UserID); err == nil {
		name, amount = pr.Tariff, pr.Amount
	}
	if name == "" || (why == PauseTariff && !cs.Scheduled) {
		if t, err := tx.Tariff(cs.TariffID); err == nil {
			name = t.Name
		}
	}
	key := "notify.recurring_paused_" + why
	if cs.Scheduled {
		key = "notify.recurring_resubscribe"
	}
	return enqueueNotify(tx, NotifyTask{UserID: cs.UserID, Key: key,
		Vars: map[string]string{"tariff": name, "amount": itoa(amount)}}, now)
}

// attemptKey это ключ идемпотентности списания: согласие, период и номер попытки.
func attemptKey(cs Consent, a ChargeAttempt) string {
	return fmt.Sprintf("recurring:%d:%d:%d", cs.ID, a.Period.Unix(), a.N)
}

// chargeOne проверяет согласие и, если пора, отправляет списание. Платёж и попытка создаются до обращения
// к кассе: упавший процесс оставит ждущую попытку, а не потерянное списание. Забаненному не списываем:
// согласие отзывается вместе со способом у кассы.
func (c *Core) chargeOne(ctx context.Context, id int64) (bool, error) {
	var cs Consent
	var p Payment
	var a ChargeAttempt
	var banned int64
	started := false
	err := c.tx(ctx, func(tx Tx) error {
		now := c.clock.Now()
		var err error
		if cs, err = tx.Consent(id); err != nil || cs.Status != ConsentActive {
			return err
		}
		if u, err := tx.User(cs.UserID); err != nil {
			return err
		} else if !u.BannedAt.IsZero() {
			banned, err = revokeConsentTx(tx, cs.UserID, now)
			return err
		}
		sub, ok, err := c.review(tx, cs, now)
		if err != nil || !ok {
			return err
		}
		if cs.Scheduled {
			return nil // списывает касса, нам остаётся принять уведомление
		}
		if !sub.Live(now) || sub.ExpiresAt.Sub(now) > c.autopayWindow(sub.PeriodDays) || now.Before(cs.NextAt) {
			return nil
		}
		n := 1
		switch last, err := tx.LastAttempt(cs.ID, sub.ExpiresAt); {
		case errors.Is(err, ErrNotFound):
		case err != nil:
			return err
		case last.Status != AttemptFailed || last.N >= consentMaxFails:
			return nil // ждём ответа кассы, уже оплачено или попытки кончились
		default:
			prev, err := tx.Payment(last.PaymentID)
			if err != nil {
				return err
			}
			if prev.Status == PayRefunded || prev.Status == PayReview {
				// Списание этого срока вернули или оно на проверке: в этом сроке не повторяем, и в мягком доступе
				// тоже (dropAttempt).
				return nil
			}
			n = last.N + 1
		}
		p = Payment{UserID: cs.UserID, Gateway: cs.Gateway, Amount: cs.Amount, ExtAmount: cs.Amount, ExtCurrency: "RUB",
			Recurring: true, Status: PayPending, CreatedAt: now}
		if p.ID, err = tx.CreatePayment(p); err != nil {
			return err
		}
		a = ChargeAttempt{ConsentID: cs.ID, Period: sub.ExpiresAt, N: n, PaymentID: p.ID, Status: AttemptPending, CreatedAt: now}
		if a.ID, err = tx.AddAttempt(a); err != nil {
			return err
		}
		started = true
		return nil
	})
	if banned != 0 {
		c.revokeAtGateway(ctx, banned)
	}
	if err != nil || !started {
		return false, err
	}
	return true, c.sendCharge(ctx, cs, p, a)
}

// consentActive перечитывает согласие в короткой транзакции: отключено или забанен абонент, списывать нельзя.
// Сбой базы уходит ошибкой: это не «отключено», попытку закрывать нельзя.
func (c *Core) consentActive(ctx context.Context, id int64) (bool, error) {
	ok := false
	err := c.store.Tx(ctx, func(tx Tx) error {
		cs, err := tx.Consent(id)
		if err != nil || cs.Status != ConsentActive {
			return err
		}
		u, err := tx.User(cs.UserID)
		if err != nil {
			return err
		}
		ok = u.BannedAt.IsZero()
		return nil
	})
	return ok, err
}

// recordExt запоминает номер платежа кассы: по нему ядро сверяет платёж с кассой, если ответ потерялся.
func (c *Core) recordExt(ctx context.Context, p Payment, ext string) {
	if ext == "" {
		return
	}
	if err := c.tx(ctx, func(tx Tx) error { return tx.SetPaymentExt(p.ID, ext, p.Amount, "RUB") }); err != nil {
		c.log.Warn("номер платежа кассы не записан", "payment", p.ID, "err", err)
	}
}

// sendCharge отправляет списание кассе. Отказ кассы закрывает попытку. Неизвестный ответ (сеть, таймаут) оставляет
// её ждать: касса могла списать, повтор идёт с тем же ключом, а подтверждение придёт вебхуком или сверкой.
// Номер платежа кассы, если она его выдала до ошибки, записывается всегда; касса без ключа повтора записывает его
// до списания (ChargeHooks.RecordExt), и с записанным номером повтора нет. Перед вызовом согласие перечитывается:
// отключённое не списывает, попытка закрывается без отказа.
func (c *Core) sendCharge(ctx context.Context, cs Consent, p Payment, a ChargeAttempt) error {
	r, ok := c.recurrer(cs.Gateway)
	if !ok || c.methods == nil {
		return c.failAttempt(ctx, a.ID, "касса не поддерживает автоплатёж")
	}
	// Сбой базы оставляет попытку ждать: settleOne повторит отправку тем же ключом, попытка не расходуется.
	if active, err := c.consentActive(ctx, cs.ID); err != nil {
		return err
	} else if !active {
		return c.cancelAttempt(ctx, a.ID)
	}
	method, err := c.methods.OpenMethod(cs.MethodEnc)
	if err != nil {
		c.log.Error("способ оплаты не расшифрован: ключ шифрования не тот", "consent", cs.ID)
		return c.failAttempt(ctx, a.ID, "способ оплаты не расшифрован")
	}
	// Касса перечитывает согласие прямо перед списанием. Сбой базы значит «не списывать», а попытка ждёт:
	// касса отдаёт ошибку, а не отказ, поэтому отказ не засчитывается.
	hooks := ChargeHooks{
		Allowed: func() (bool, error) { return c.consentActive(ctx, cs.ID) },
		RecordExt: func(ext string) error {
			return c.tx(ctx, func(tx Tx) error { return tx.SetPaymentExt(p.ID, ext, p.Amount, "RUB") })
		},
	}
	res, err := r.Charge(ctx, method, p, attemptKey(cs, a), hooks)
	c.recordExt(ctx, p, res.ExternalID)
	if err != nil {
		c.log.Warn("касса не ответила на списание", "gateway", cs.Gateway, "payment", p.ID, "err", c.scrub(err.Error()))
		return nil
	}
	if res.Declined {
		return c.failAttempt(ctx, a.ID, res.Reason)
	}
	return nil
}

// cancelAttempt закрывает попытку, которую не стали отправлять: согласие отключено. Отказом она не считается.
func (c *Core) cancelAttempt(ctx context.Context, attemptID int64) error {
	return c.tx(ctx, func(tx Tx) error {
		pend, err := tx.PendingAttempts()
		if err != nil {
			return err
		}
		for _, a := range pend {
			if a.ID == attemptID && a.Status == AttemptPending {
				a.Status = AttemptFailed
				if err := tx.SaveAttempt(a); err != nil {
					return err
				}
				_, err := tx.SetPaymentStatus(a.PaymentID, PayPending, PayFailed)
				return err
			}
		}
		return nil
	})
}

// failAttempt закрывает попытку неудачей: первый отказ повторится через сутки, второй приостановит согласие.
func (c *Core) failAttempt(ctx context.Context, attemptID int64, reason string) error {
	return c.tx(ctx, func(tx Tx) error {
		pend, err := tx.PendingAttempts()
		if err != nil {
			return err
		}
		for _, a := range pend {
			if a.ID == attemptID && a.Status == AttemptPending {
				return c.failTx(tx, a, reason, c.clock.Now())
			}
		}
		return nil
	})
}

// failTx закрывает попытку отказом, если платёж ещё не оплачен: по свежему состоянию в той же транзакции.
// Оплаченный платёж отказом не закрывается, его продлевает renewAttempt. Возвращённый и платёж на проверке
// закрывает dropAttempt.
func (c *Core) failTx(tx Tx, a ChargeAttempt, reason string, now time.Time) error {
	p, err := tx.Payment(a.PaymentID)
	if err != nil {
		return err
	}
	switch p.Status {
	case PayPaid:
		return nil
	case PayRefunded:
		return c.dropAttempt(tx, a, "списание вернули до продления")
	case PayReview:
		return c.dropAttempt(tx, a, "списание пришло не на ту сумму")
	}
	a.Status = AttemptFailed
	if err := tx.SaveAttempt(a); err != nil {
		return err
	}
	if _, err := tx.SetPaymentStatus(a.PaymentID, p.Status, PayFailed); err != nil {
		return err
	}
	cs, err := tx.Consent(a.ConsentID)
	if err != nil {
		return err
	}
	c.log.Warn("автоплатёж: списание не прошло", "consent", cs.ID, "attempt", a.N, "reason", c.scrub(reason))
	if cs.Status != ConsentActive {
		return nil // согласие уже отключено или приостановлено: сообщать нечего
	}
	amount := map[string]string{"amount": itoa(cs.Amount)}
	cs.Fails++
	if cs.Fails >= consentMaxFails {
		cs.Status, cs.Why, cs.PausedAt = ConsentPaused, PauseFails, now
		if err := tx.SaveConsent(cs); err != nil {
			return err
		}
		return enqueueNotify(tx, NotifyTask{UserID: cs.UserID, Key: "notify.recurring_paused_fails", Vars: amount}, now)
	}
	cs.NextAt = now.Add(chargeRetry)
	if err := tx.SaveConsent(cs); err != nil {
		return err
	}
	return enqueueNotify(tx, NotifyTask{UserID: cs.UserID, Key: "notify.recurring_retry", Vars: amount}, now)
}

// dropAttempt закрывает попытку, деньги которой касса взяла, а продлевать не на что: платёж вернули до продления или
// он на проверке из-за суммы. Это не отказ кассы, и повтора в этом периоде нет, иначе касса списала бы второй раз.
// Дальше подписку ведёт баланс, как после отказа, повтор которого не успевает до окончания (autopayCovers), а платный
// пробный кончается через startAfterTrial.
func (c *Core) dropAttempt(tx Tx, a ChargeAttempt, why string) error {
	a.Status = AttemptFailed
	if err := tx.SaveAttempt(a); err != nil {
		return err
	}
	c.log.Warn("автоплатёж: "+why+", в этом периоде не повторяем", "consent", a.ConsentID, "attempt", a.N)
	cs, err := tx.Consent(a.ConsentID)
	if err != nil || !cs.NextAt.Before(a.Period) {
		return err
	}
	cs.NextAt = a.Period
	return tx.SaveConsent(cs)
}

// scrub чистит строку от известных секретов перед журналом.
func (c *Core) scrub(s string) string {
	if c.filter != nil {
		return c.filter.String(s)
	}
	return s
}

// resendAfter это как долго ждём ответа кассы, прежде чем повторить вызов с тем же ключом.
const resendAfter = time.Minute

// settleAttempts разбирает ждущие попытки: оплаченные доводит до продления, отказанные закрывает, зависшие
// повторяет тем же ключом и перед признанием отказа сверяет с кассой.
func (c *Core) settleAttempts(ctx context.Context) error {
	var open []ChargeAttempt
	if err := c.store.Tx(ctx, func(tx Tx) error {
		var err error
		open, err = tx.PendingAttempts()
		return err
	}); err != nil {
		return err
	}
	for _, a := range open {
		if err := c.settleOne(ctx, a.PaymentID); err != nil {
			c.log.Warn("автоплатёж: попытка не разобрана", "payment", a.PaymentID, "err", err)
		}
	}
	return nil
}

// settleOne разбирает одну попытку. Состояние читается и решается в одной транзакции: платёж, который успел
// оплатиться, отказом не закрывается.
func (c *Core) settleOne(ctx context.Context, paymentID int64) error {
	var act string
	var a ChargeAttempt
	var p Payment
	var cs Consent
	err := c.tx(ctx, func(tx Tx) error {
		var err error
		if a, err = tx.AttemptByPayment(paymentID); err != nil {
			return err
		}
		if a.Status == AttemptPaid && !a.Renewed {
			act = "renew"
			return nil
		}
		if a.Status != AttemptPending {
			return nil
		}
		if p, err = tx.Payment(paymentID); err != nil {
			return err
		}
		if cs, err = tx.Consent(a.ConsentID); err != nil {
			return err
		}
		now := c.clock.Now()
		age := now.Sub(a.CreatedAt)
		switch {
		case p.Status == PayPaid:
			act = "renew"
		case p.Status != PayPending:
			return c.failTx(tx, a, "касса отклонила платёж", now)
		case age > attemptStale:
			act = "check"
		case p.ExternalID == "" && age > resendAfter:
			act = "resend"
		}
		return nil
	})
	if err != nil {
		return err
	}
	switch act {
	case "renew":
		return c.renewAttempt(ctx, paymentID)
	case "resend":
		// Тот же ключ: касса с идемпотентностью второй раз не спишет. Касса без ключа повтора номер записывает
		// до списания, поэтому пустой номер значит, что списания не было.
		return c.sendCharge(ctx, cs, p, a)
	case "check":
		return c.expireAttempt(ctx, a, p)
	}
	return nil
}

// expireAttempt закрывает зависшую попытку, но сначала спрашивает кассу: оплаченный платёж зачисляется,
// а не объявляется отказом, возвращённый помечается возвращённым и закрывается без повтора.
func (c *Core) expireAttempt(ctx context.Context, a ChargeAttempt, p Payment) error {
	if g, ok := c.gateway(p.Gateway); ok && p.ExternalID != "" {
		if ev, err := g.Status(ctx, p); err == nil {
			switch ev.Status {
			case PayPaid:
				ev.PaymentID = p.ID
				return c.Credit(ctx, p.Gateway, ev)
			case PayRefunded:
				ev.PaymentID = p.ID
				if err := c.Credit(ctx, p.Gateway, ev); err != nil {
					return err
				}
				return c.failAttempt(ctx, a.ID, "касса вернула списание")
			case PayPending:
				if c.clock.Now().Sub(a.CreatedAt) <= 2*attemptStale {
					return nil // касса ещё обрабатывает: подождём
				}
			}
		}
	}
	return c.tx(ctx, func(tx Tx) error {
		now := c.clock.Now()
		if _, err := tx.SetPaymentStatus(a.PaymentID, PayPending, PayExpired); err != nil {
			return err
		}
		return c.failTx(tx, a, "касса не подтвердила списание", now)
	})
}

// afterRecurringCredit продлевает подписку, если зачислено списание по согласию.
func (c *Core) afterRecurringCredit(ctx context.Context, p Payment) {
	if err := c.renewAttempt(ctx, p.ID); err != nil {
		c.log.Warn("автоплатёж: деньги зачислены, продлить не вышло", "payment", p.ID, "err", err)
	}
}

// renewAttempt продлевает подписку по оплаченной попытке. Попытка закрывается в той же транзакции, что и покупка,
// поэтому двойного продления нет, а другой путь (баланс), уже продливший подписку, не даёт второго срока.
// Деньги к этому моменту на балансе: если продлить нельзя, они там и остаются, абонент об этом знает. Оплаченная
// попытка сбрасывает счётчик отказов и тогда, когда подписку уже продлили другим путём.
func (c *Core) renewAttempt(ctx context.Context, paymentID int64) error {
	err := c.tx(ctx, func(tx Tx) error {
		a, err := tx.AttemptByPayment(paymentID)
		if errors.Is(err, ErrNotFound) || (err == nil && a.Renewed) {
			return nil
		}
		if err != nil {
			return err
		}
		cs, err := tx.Consent(a.ConsentID)
		if err != nil {
			return err
		}
		now := c.clock.Now()
		a.Status = AttemptPaid
		sub, err := tx.SubByUser(cs.UserID)
		if err != nil && !errors.Is(err, ErrNotFound) {
			return err
		}
		if err == nil && sub.ExpiresAt.After(a.Period) {
			a.Renewed = true // подписку уже продлили другим путём: деньги списания остаются на балансе
			if err := tx.SaveAttempt(a); err != nil {
				return err
			}
			cs.Fails, cs.NextAt = 0, time.Time{} // списание прошло: способ работает, отказы подряд кончились
			if err := tx.SaveConsent(cs); err != nil {
				return err
			}
			return keptOnBalance(tx, paymentID, now)
		}
		bought, err := c.buyTx(tx, cs.UserID, cs.TariffID, cs.Days, "attempt:"+itoa(a.ID), now)
		var need *NeedMoney
		switch {
		case err == nil:
		case errors.As(err, &need) || permanent(err) || errors.Is(err, ErrBanned) || errors.Is(err, ErrPlanQueued):
			a.Renewed = true // продлить нельзя и не получится: деньги остались на балансе
			if serr := tx.SaveAttempt(a); serr != nil {
				return serr
			}
			return enqueueNotify(tx, NotifyTask{UserID: cs.UserID, Key: "notify.recurring_failed",
				Vars: map[string]string{"amount": itoa(cs.Amount)}}, now)
		default:
			return err
		}
		a.Renewed = true
		if err := tx.SaveAttempt(a); err != nil {
			return err
		}
		cs.Fails, cs.NextAt = 0, time.Time{}
		if err := tx.SaveConsent(cs); err != nil {
			return err
		}
		return enqueueNotify(tx, NotifyTask{UserID: cs.UserID, Key: "notify.recurring_ok",
			Vars: map[string]string{"until": bought.ExpiresAt.Format("02.01.2006"), "amount": strconv.FormatInt(cs.Amount, 10)}}, now)
	})
	return err
}
