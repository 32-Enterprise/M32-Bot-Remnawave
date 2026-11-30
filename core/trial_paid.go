package core

import (
	"context"
	"errors"
	"time"
)

// Режимы пробного периода (настройка trial.mode).
const (
	TrialFree = "free"
	TrialPaid = "paid"
	TrialBoth = "both"
)

// PaidTrialOffer это платный пробный период: сколько стоит и сколько дней длится.
type PaidTrialOffer struct {
	Price int64 // копейки
	Days  int
}

// PaidTrial отдаёт условия платного пробного. false, если он не предлагается: пробные выключены, режим free,
// цена или срок не заданы.
func (c *Core) PaidTrial() (PaidTrialOffer, bool) {
	mode := c.cfg.String("trial.mode")
	o := PaidTrialOffer{Price: c.cfg.Int("trial.price"), Days: int(c.cfg.Int("trial.paid_days"))}
	on := c.cfg.Bool("trial.enabled") && (mode == TrialPaid || mode == TrialBoth) && o.Price > 0 && o.Days > 0
	return o, on
}

// FreeTrialOn говорит, что бесплатный пробный предлагается: включён, срок задан, режим free или both.
func (c *Core) FreeTrialOn() bool {
	mode := c.cfg.String("trial.mode")
	return c.cfg.Bool("trial.enabled") && c.cfg.Int("trial.days") > 0 && (mode == TrialFree || mode == TrialBoth || mode == "")
}

// BuyTrial покупает платный пробный период с баланса по ключу повтора. afterTariffID и afterDays это тариф,
// который включится после него (автоплатёжем, иначе с баланса). Не хватает денег: в той же транзакции запоминает
// выбор, после пополнения пробный выдастся сам, и отдаёт недостачу. Повтор с тем же ключом ничего не списывает.
// price это цена пробного, которую абонент видел на экране: другая цена даёт ErrPriceChanged без списания.
func (c *Core) BuyTrial(ctx context.Context, userID, afterTariffID int64, afterDays int, price int64, key string) (BuyOutcome, error) {
	if err := CheckRequestKey(key); err != nil {
		return BuyOutcome{}, err
	}
	if price <= 0 {
		return BuyOutcome{}, ErrInvalid
	}
	if err := c.serving(ctx, userID); err != nil {
		return BuyOutcome{}, err
	}
	if err := c.legalOK(ctx, userID); err != nil {
		return BuyOutcome{}, err
	}
	var out BuyOutcome
	err := c.tx(ctx, func(tx Tx) error {
		now := c.clock.Now()
		if err := seen(tx, userID, "trial_buy", key); err != nil {
			return err
		}
		if offer, on := c.PaidTrial(); on && offer.Price != price {
			return ErrPriceChanged
		}
		sub, err := c.buyTrialTx(tx, userID, afterTariffID, afterDays, now)
		var need *NeedMoney
		if errors.As(err, &need) {
			out.Short = &Shortfall{Price: need.Price, Balance: need.Balance, Missing: need.Missing}
			if err := noteShort(tx, userID, itoa(afterTariffID), afterDays, now); err != nil {
				return err
			}
			return tx.SetPendingBuy(PendingBuy{UserID: userID, TariffID: afterTariffID, Days: afterDays, Trial: true, CreatedAt: now})
		}
		if err != nil {
			return err
		}
		if err := tx.DeletePendingBuy(userID); err != nil {
			return err
		}
		out.Sub = sub
		return claim(tx, userID, "trial_buy", key, now)
	})
	return c.replayed(ctx, userID, out, err)
}

// buyTrialTx списывает цену платного пробного с баланса и заводит пробную подписку с тарифом после неё.
// Не хватает денег: NeedMoney и ничего не записано. Пробный один на абонента, как бесплатный.
func (c *Core) buyTrialTx(tx Tx, userID, afterTariffID int64, afterDays int, now time.Time) (Subscription, error) {
	offer, on := c.PaidTrial()
	if !on {
		return Subscription{}, ErrTrialOff
	}
	u, err := activeUser(tx, userID)
	if err != nil {
		return Subscription{}, err
	}
	if u.TrialUsed {
		return Subscription{}, ErrTrialUsed
	}
	if _, err := tx.SubByUser(userID); !errors.Is(err, ErrNotFound) {
		if err != nil {
			return Subscription{}, err
		}
		return Subscription{}, ErrTrialUsed
	}
	t, err := tx.Tariff(afterTariffID)
	if err != nil {
		return Subscription{}, err
	}
	if !t.Active {
		return Subscription{}, ErrTariffHidden
	}
	if _, ok := t.period(afterDays); !ok {
		return Subscription{}, ErrNoPeriod
	}
	buy, err := debit(tx, now, entry{UserID: userID, Amount: offer.Price, Reason: ReasonBuy, Ref: RefTrial, Comment: "trial", Key: keyPaidTrial})
	if err != nil {
		return Subscription{}, needMoney(tx, userID, offer.Price, err)
	}
	if err := c.referralBonus(tx, u, RefRefBuy, buy.ID, offer.Price, now); err != nil {
		return Subscription{}, err
	}
	sub := Subscription{UserID: userID, PeriodDays: offer.Days, Trial: true, Status: SubActive,
		ExpiresAt: now.Add(time.Duration(offer.Days) * day), CreatedAt: now, UpdatedAt: now,
		AfterTariffID: afterTariffID, AfterDays: afterDays}
	if sub.ID, err = tx.SaveSub(sub); err != nil {
		return Subscription{}, err
	}
	if err := tx.SetTrialUsed(userID); err != nil {
		return Subscription{}, err
	}
	vars := userVars(u)
	vars["days"] = itoa(int64(offer.Days))
	if err := enqueueAdmin(tx, AdminTask{Topic: TopicTrials, Key: "admin.trial", Vars: vars}, now); err != nil {
		return Subscription{}, err
	}
	return sub, enqueueSync(tx, sub.ID, now)
}

// startAfterTrial включает тариф после платного пробного, когда пробный кончился, а автоплатёж не сработал:
// покупка с баланса. Пока ждёт ответа списание автоплатежа, баланс не трогаем (пробный остаётся до разбора попытки).
// Нет денег: подписка заканчивается обычным путём с напоминанием купить. Тариф скрыт, удалён или без нужного срока:
// ничего не списывается, абонент получает сообщение. Первое значение true значит, что подписку сейчас не заканчивать.
func (c *Core) startAfterTrial(tx Tx, s Subscription, now time.Time) (bool, error) {
	if !s.Trial || s.AfterTariffID == 0 {
		return false, nil
	}
	if cs, err := tx.LiveConsent(s.UserID); err == nil && cs.Status == ConsentActive && cs.TariffID == s.AfterTariffID {
		if a, err := tx.LastAttempt(cs.ID, s.ExpiresAt); err == nil && (a.Status == AttemptPending || (a.Status == AttemptPaid && !a.Renewed)) {
			return true, nil
		}
	}
	sub, err := c.buyTx(tx, s.UserID, s.AfterTariffID, s.AfterDays, keyAfterTrial, now)
	var need *NeedMoney
	switch {
	case err == nil:
	case errors.As(err, &need) || errors.Is(err, ErrBanned) || errors.Is(err, ErrPlanQueued):
		return false, nil
	case permanent(err):
		name := ""
		if t, terr := tx.Tariff(s.AfterTariffID); terr == nil {
			name = t.Name
		}
		return false, enqueueNotify(tx, NotifyTask{UserID: s.UserID, Key: "notify.after_trial_unavailable",
			Vars: map[string]string{"tariff": name}}, now)
	default:
		return false, err
	}
	t, err := tx.Tariff(sub.TariffID)
	if err != nil {
		return false, err
	}
	return true, enqueueNotify(tx, NotifyTask{UserID: s.UserID, Key: "notify.after_trial",
		Vars: map[string]string{"tariff": t.Name, "until": sub.ExpiresAt.Format("02.01.2006")}}, now)
}
