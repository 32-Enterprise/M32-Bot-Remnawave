package core

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"
)

// ConsentRequest это согласие абонента при оплате: на какой тариф и срок, и явная галка.
type ConsentRequest struct {
	TariffID int64
	Days     int
	Agree    bool // галка «включить автоплатёж»: без неё согласие не создаётся
	// Trial значит, что платёж это платный пробный период: TariffID и Days тариф, который включится после него.
	Trial bool
}

// CreateSavingPayment создаёт платёж, при котором касса сохранит способ оплаты, если абонент дал согласие.
// Автоплатёж включится только после того, как касса подтвердит оплату. Условия, которые абонент видел до оплаты,
// сохраняются вместе с согласием. Без галки возвращается ErrConsentRequired.
func (c *Core) CreateSavingPayment(ctx context.Context, userID int64, gateway string, amount int64, source string, req ConsentRequest) (Payment, Invoice, error) {
	if !c.RecurringOn() {
		return Payment{}, Invoice{}, ErrRecurringOff
	}
	if !req.Agree {
		return Payment{}, Invoice{}, ErrConsentRequired
	}
	if _, ok := c.recurrer(gateway); !ok {
		return Payment{}, Invoice{}, ErrNotRecurring
	}
	terms, price, err := c.consentTerms(ctx, userID, req.TariffID, req.Days)
	if err != nil {
		return Payment{}, Invoice{}, err
	}
	offer := &ConsentOffer{TariffID: req.TariffID, Days: req.Days, Amount: price, Terms: terms, Trial: req.Trial}
	return c.createPayment(ctx, userID, gateway, amount, source, offer)
}

// ConsentTerms отдаёт текст условий автоплатежа, который абонент видит до оплаты, и сумму списания.
// Тот же текст сохраняется в журнале согласия.
func (c *Core) ConsentTerms(ctx context.Context, userID, tariffID int64, days int) (string, int64, error) {
	if !c.RecurringOn() {
		return "", 0, ErrRecurringOff
	}
	return c.consentTerms(ctx, userID, tariffID, days)
}

func (c *Core) consentTerms(ctx context.Context, userID, tariffID int64, days int) (string, int64, error) {
	var t Tariff
	var u User
	if err := c.store.Tx(ctx, func(tx Tx) error {
		var err error
		if u, err = tx.User(userID); err != nil {
			return err
		}
		t, err = tx.Tariff(tariffID)
		return err
	}); err != nil {
		return "", 0, err
	}
	p, ok := t.period(days)
	if !ok || p.Price <= 0 {
		return "", 0, ErrNoPeriod
	}
	return c.renderTerms(u.Lang, t.Name, p.Price, days), p.Price, nil
}

// renderTerms собирает текст условий из текста «recurring.terms». Без редактора текстов (тесты) остаётся
// строка из тех же значений: журнал согласия не остаётся пустым.
func (c *Core) renderTerms(lang, tariff string, amount int64, days int) string {
	vars := map[string]string{"tariff": tariff, "amount": moneyText(amount), "days": strconv.Itoa(days),
		"hours": strconv.FormatInt(c.cfg.Int("recurring.before_hours"), 10)}
	raw := ""
	if c.texts != nil {
		raw = c.texts.Raw("recurring.terms", lang)
	}
	if raw == "" {
		raw = "tariff={tariff} amount={amount} days={days} hours={hours}"
	}
	pairs := make([]string, 0, len(vars)*2)
	for k, v := range vars {
		pairs = append(pairs, "{"+k+"}", v)
	}
	return strings.NewReplacer(pairs...).Replace(raw)
}

// moneyText пишет копейки рублями: 25000 это «250 ₽», 25050 это «250,50 ₽».
func moneyText(kop int64) string {
	rub := strconv.FormatInt(kop/100, 10)
	if k := kop % 100; k != 0 {
		rub += "," + strconv.FormatInt(k/10, 10) + strconv.FormatInt(k%10, 10)
	}
	return rub + " ₽"
}

// consentFromOffer превращает согласие при оплате в согласие на автоплатёж, когда касса подтвердила платёж.
// Деньги уже зачислены, поэтому сбой здесь деньги не отменяет: нет способа от кассы или он не зашифровался,
// согласие просто не создаётся, абонент узнаёт об этом.
func (c *Core) consentFromOffer(tx Tx, p Payment, ev GatewayEvent, now time.Time) error {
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
	enc := ""
	if ev.Method != "" && c.methods != nil {
		if enc, err = c.methods.SealMethod(ev.Method); err != nil {
			c.log.Error("способ оплаты не зашифрован, согласие не создано", "payment", p.ID)
			enc = ""
		}
	}
	if enc == "" {
		return enqueueNotify(tx, NotifyTask{UserID: p.UserID, Key: "notify.recurring_not_saved"}, now)
	}
	if old, err := tx.LiveConsent(p.UserID); err == nil {
		old.Status, old.RevokedAt = ConsentRevoked, now // старый способ отзовёт у кассы фоновая задача
		if err := tx.SaveConsent(old); err != nil {
			return err
		}
	} else if !errors.Is(err, ErrNotFound) {
		return err
	}
	if _, err := tx.CreateConsent(Consent{UserID: p.UserID, Gateway: p.Gateway, MethodEnc: enc, TariffID: o.TariffID,
		Days: o.Days, Amount: o.Amount, Terms: o.Terms, Status: ConsentActive, CreatedAt: now}); err != nil {
		return err
	}
	t, err := tx.Tariff(o.TariffID)
	if err != nil {
		return err
	}
	return enqueueNotify(tx, NotifyTask{UserID: p.UserID, Key: "notify.recurring_on",
		Vars: map[string]string{"tariff": t.Name, "amount": itoa(o.Amount), "days": strconv.Itoa(o.Days)}}, now)
}

// Consents отдаёт согласия абонента, новые первыми, вместе с отозванными: это журнал согласий.
func (c *Core) Consents(ctx context.Context, userID int64) ([]Consent, error) {
	return c.store.UserConsents(ctx, userID)
}

// LiveConsent отдаёт текущее согласие абонента (подключённое или приостановленное). Нет согласия: ErrNoConsent.
func (c *Core) LiveConsent(ctx context.Context, userID int64) (Consent, error) {
	var cs Consent
	err := c.store.Tx(ctx, func(tx Tx) error {
		var err error
		cs, err = tx.LiveConsent(userID)
		return err
	})
	if errors.Is(err, ErrNotFound) {
		return Consent{}, ErrNoConsent
	}
	return cs, err
}

// PendingChoice отдаёт запомненный выбор абонента (что купится после пополнения), если он свежий.
// Бот и кабинет по нему предлагают оплату с автоплатежом: тариф и срок для согласия известны.
func (c *Core) PendingChoice(ctx context.Context, userID int64) (PendingBuy, bool) {
	var pb PendingBuy
	err := c.store.Tx(ctx, func(tx Tx) error {
		var err error
		pb, err = tx.PendingBuy(userID)
		return err
	})
	return pb, err == nil && c.clock.Now().Sub(pb.CreatedAt) <= cartTTL
}
