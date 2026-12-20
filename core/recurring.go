package core

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/32-Enterprise/worker/texts"
)

// ConsentRequest это согласие абонента при оплате: на какой тариф и срок, и явная галка.
type ConsentRequest struct {
	TariffID int64
	Days     int
	Agree    bool // галка «включить автоплатёж»: без неё согласие не создаётся
	// Amount это сумма списания, которую человек видел в условиях. Не совпала с текущей: ErrConsentChanged.
	Amount int64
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
	_, rec := c.recurrer(gateway)
	_, sub := c.subscriber(gateway)
	if !rec && !sub {
		return Payment{}, Invoice{}, ErrNotRecurring
	}
	if !rec { // подписка кассы на тариф, который включится ждущей сменой, списывала бы раньше его начала
		queued, err := c.switchQueued(ctx, userID, req.TariffID)
		if err != nil {
			return Payment{}, Invoice{}, err
		}
		if queued {
			return Payment{}, Invoice{}, ErrSubscribeLater
		}
	}
	terms, price, err := c.consentTerms(ctx, userID, req.TariffID, req.Days)
	if err != nil {
		return Payment{}, Invoice{}, err
	}
	if req.Amount != price {
		return Payment{}, Invoice{}, ErrConsentChanged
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
	if days <= minAutopayDays {
		return "", 0, ErrRecurringShort
	}
	var t Tariff
	var u User
	var sub Subscription
	has := false
	if err := c.store.Tx(ctx, func(tx Tx) error {
		var err error
		if u, err = tx.User(userID); err != nil {
			return err
		}
		if t, err = tx.Tariff(tariffID); err != nil {
			return err
		}
		sub, err = tx.SubByUser(userID)
		has = err == nil
		if err != nil && !errors.Is(err, ErrNotFound) {
			return err
		}
		return nil
	}); err != nil {
		return "", 0, err
	}
	p, ok := t.period(days)
	if !ok || p.Price <= 0 {
		return "", 0, ErrNoPeriod
	}
	price := c.renewPrice(t, p, sub, has, c.clock.Now())
	return c.renderTerms(u.Lang, t.Name, price, days), price, nil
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
	return texts.Fill(raw, vars)
}

// subDescription это описание подписки кассы для формы оплаты: текст «recurring.sub_description» с названием
// тарифа на языке абонента. Без редактора текстов (тесты) это название тарифа.
func (c *Core) subDescription(lang, tariff string) string {
	if c.texts == nil {
		return tariff
	}
	return texts.Fill(c.texts.Raw("recurring.sub_description", lang), map[string]string{"tariff": tariff})
}

// moneyText пишет копейки рублями тем же видом, что и бот: «250 ₽», «1 000 ₽».
func moneyText(kop int64) string { return texts.Money(kop) }

// consentFromOffer превращает согласие при оплате в согласие на автоплатёж, когда касса подтвердила платёж.
// Её зовут после зачисления своей транзакцией (saveMethod): способ не зашифровался, согласие не создаётся,
// абонент узнаёт об этом.
func (c *Core) consentFromOffer(tx Tx, p Payment, ev GatewayEvent, now time.Time) error {
	o, err := tx.OfferByPayment(p.ID)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if ev.Method == "" {
		return nil // способ может прийти позже (вебхук после сверки): предложение живёт сутки, потом его закрывает ChargeDue
	}
	if err := tx.DeleteOffer(p.ID); err != nil {
		return err
	}
	enc := ""
	if c.methods != nil {
		if enc, err = c.methods.SealMethod(ev.Method); err != nil {
			c.log.Error("способ оплаты не зашифрован, согласие не создано", "payment", p.ID)
			enc = ""
		}
	}
	if enc == "" {
		return enqueueNotify(tx, NotifyTask{UserID: p.UserID, Key: "notify.recurring_not_saved"}, now)
	}
	cs := Consent{UserID: p.UserID, Gateway: p.Gateway, MethodEnc: enc, TariffID: o.TariffID,
		Days: o.Days, Amount: o.Amount, Terms: o.Terms, Status: ConsentActive, CreatedAt: now}
	if _, ok := c.subscriber(p.Gateway); ok {
		cs.Scheduled, cs.RefHash = true, refHash(p.Gateway, ev.Method)
	}
	return c.switchConsentTx(tx, cs, now)
}

// switchConsentTx включает согласие cs вместо живого согласия абонента: прежнее отзывается, его способ у кассы
// отзовёт фоновая задача. Абонент узнаёт, что автоплатёж подключён. Согласие подписки кассы создаётся первым
// списанием: оно и есть последнее пришедшее списание (NextAt).
func (c *Core) switchConsentTx(tx Tx, cs Consent, now time.Time) error {
	if cs.Scheduled {
		cs.NextAt = now
	}
	if old, err := tx.LiveConsent(cs.UserID); err == nil {
		old.Status, old.RevokedAt = ConsentRevoked, now
		if err := tx.SaveConsent(old); err != nil {
			return err
		}
	} else if !errors.Is(err, ErrNotFound) {
		return err
	}
	if _, err := tx.CreateConsent(cs); err != nil {
		return err
	}
	t, err := tx.Tariff(cs.TariffID)
	if err != nil {
		return err
	}
	return enqueueNotify(tx, NotifyTask{UserID: cs.UserID, Key: "notify.recurring_on",
		Vars: map[string]string{"tariff": t.Name, "amount": itoa(cs.Amount), "days": strconv.Itoa(cs.Days)}}, now)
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

// minAutopayDays это срок, до которого включительно автоплатёж не предлагается: повтор через сутки не успел бы до окончания.
const minAutopayDays = 2

// renewPrice это цена продления в момент now: цена срока и, для того же тарифа, пока период продолжается,
// оплаченные докупленные устройства (у тарифа без лимита устройств без них). Ровно столько спишет покупка
// (buyTx), поэтому столько же стоит в согласии и в списании.
func (c *Core) renewPrice(t Tariff, p Period, s Subscription, has bool, now time.Time) int64 {
	if has {
		return p.Price + renewDevicesCost(c, s, t, p.Days, now)
	}
	return p.Price
}

// ConsentProposal это условия, на которые можно подтвердить приостановленное согласие: по текущей подписке и цене,
// а при ждущей смене по её тарифу и сроку.
type ConsentProposal struct {
	TariffID int64
	Tariff   string
	Days     int
	Amount   int64
	Terms    string
}

// proposal считает условия по текущей подписке абонента. У платного пробного это тариф после него, при ждущей смене
// её тариф и срок: автоплатёж продлевает уже его.
func (c *Core) proposal(tx Tx, userID int64) (ConsentProposal, error) {
	sub, err := tx.SubByUser(userID)
	if err != nil {
		return ConsentProposal{}, err
	}
	tid, days := sub.TariffID, sub.PeriodDays
	switch {
	case sub.NextTariffID != 0:
		tid, days = sub.NextTariffID, sub.NextDays
	case sub.Trial:
		tid, days = sub.AfterTariffID, sub.AfterDays
	}
	t, err := tx.Tariff(tid)
	if err != nil {
		return ConsentProposal{}, err
	}
	p, ok := t.period(days)
	if !ok || p.Price <= 0 {
		return ConsentProposal{}, ErrNoPeriod
	}
	u, err := tx.User(userID)
	if err != nil {
		return ConsentProposal{}, err
	}
	price := c.renewPrice(t, p, sub, true, c.clock.Now())
	return ConsentProposal{TariffID: t.ID, Tariff: t.Name, Days: days, Amount: price, Terms: c.renderTerms(u.Lang, t.Name, price, days)}, nil
}

// ConsentProposal отдаёт условия для подтверждения: их показывают абоненту, а кнопка подтверждения несёт тариф и сумму.
func (c *Core) ConsentProposal(ctx context.Context, userID int64) (ConsentProposal, error) {
	var out ConsentProposal
	err := c.store.Tx(ctx, func(tx Tx) error {
		var err error
		out, err = c.proposal(tx, userID)
		return err
	})
	return out, err
}

// offerTTL это сколько предложение согласия ждёт способ оплаты от кассы после зачисления.
const offerTTL = 24 * time.Hour

// saveMethod подключает автоплатёж по способу оплаты от кассы своей транзакцией, после зачисления: способ пришёл
// вместе с оплатой или позже (вебхук после сверки). Сбой здесь деньги не отменяет: предложение закрывается,
// абонент узнаёт, что автоплатёж не подключился.
func (c *Core) saveMethod(ctx context.Context, gateway string, ev GatewayEvent) {
	var p Payment
	err := c.tx(ctx, func(tx Tx) error {
		var err error
		p, err = findPayment(tx, gateway, ev)
		if err != nil || p.Status != PayPaid || sameExt(p, ev) != nil {
			p = Payment{}
			return nil
		}
		return c.consentFromOffer(tx, p, ev, c.clock.Now())
	})
	if err == nil {
		return
	}
	c.log.Warn("способ оплаты не сохранён", "gateway", gateway, "payment", p.ID, "err", err)
	err = c.tx(ctx, func(tx Tx) error {
		if err := tx.DeleteOffer(p.ID); err != nil {
			return err
		}
		return enqueueNotify(tx, NotifyTask{UserID: p.UserID, Key: "notify.recurring_not_saved"}, c.clock.Now())
	})
	if err != nil {
		c.log.Warn("абонент не узнал, что автоплатёж не подключён", "payment", p.ID, "err", err)
	}
}

// dropOffers закрывает предложения, которые за сутки не дождались способа оплаты: оплаченный платёж остаётся
// деньгами на балансе, абонент узнаёт, что автоплатёж не подключился. Подписка кассы, которая за сутки так и не
// списала первый раз, записывается отозванным согласием: её отменяет у кассы очередь отзыва, а позднее списание
// по её номеру найдёт абонента.
func (c *Core) dropOffers(ctx context.Context) {
	err := c.tx(ctx, func(tx Tx) error {
		now := c.clock.Now()
		old, err := tx.OldOffers(now.Add(-offerTTL))
		if err != nil {
			return err
		}
		for _, o := range old {
			if err := tx.DeleteOffer(o.PaymentID); err != nil {
				return err
			}
			p, err := tx.Payment(o.PaymentID)
			if errors.Is(err, ErrNotFound) {
				continue
			}
			if err != nil {
				return err
			}
			switch {
			case p.Status == PayPaid:
				if err := enqueueNotify(tx, NotifyTask{UserID: o.UserID, Key: "notify.recurring_not_saved"}, now); err != nil {
					return err
				}
			case c.subPayment(p) && p.ExternalID != "" && (p.Status == PayPending || p.Status == PayExpired):
				if err := c.keepSubTx(tx, o, p, true, now); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		c.log.Warn("старые предложения автоплатежа не закрыты", "err", err)
	}
}
