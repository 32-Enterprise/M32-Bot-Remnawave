package core_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

const trialPrice = int64(1000)

// newTrialEnv включает платный пробный: 10 ₽ на 3 дня, тариф после него «Месяц» за 250 ₽.
func newTrialEnv(t *testing.T, mode string) *recEnv {
	t.Helper()
	e := newRecEnv(t)
	for k, v := range map[string]string{"trial.mode": mode, "trial.price": "1000", "trial.paid_days": "3", "trial.enabled": "true"} {
		if err := e.cfg.Set(k, v); err != nil {
			t.Fatal(err)
		}
	}
	return e
}

func (e *recEnv) buyTrial(t *testing.T, key string) (core.BuyOutcome, error) {
	t.Helper()
	return e.c.BuyTrial(context.Background(), e.user.ID, e.plan.ID, 30, trialPrice, key)
}

func TestPaidTrialBought(t *testing.T) {
	e := newTrialEnv(t, "paid")
	e.topup(t, trialPrice)
	out, err := e.buyTrial(t, "trial-key-000000001")
	if err != nil || out.Short != nil {
		t.Fatalf("покупка: %+v %v", out, err)
	}
	sub := e.sub(t)
	if !sub.Trial || sub.PeriodDays != 3 || !sub.ExpiresAt.Equal(t0.Add(3*24*time.Hour)) || sub.AfterTariffID != e.plan.ID || sub.AfterDays != 30 {
		t.Fatalf("подписка не та: %+v", sub)
	}
	if e.balance(t) != 0 {
		t.Fatalf("баланс %d: цена пробного не списана", e.balance(t))
	}
	if _, err := e.buyTrial(t, "trial-key-000000002"); !errors.Is(err, core.ErrTrialUsed) {
		t.Fatalf("второй пробный: %v", err)
	}
	if _, err := e.buyTrial(t, "trial-key-000000001"); err != nil || e.balance(t) != 0 {
		t.Fatalf("повтор с тем же ключом: %v, баланс %d", err, e.balance(t))
	}
	if _, err := e.c.Trial(context.Background(), e.user.ID); !errors.Is(err, core.ErrTrialOff) {
		t.Fatalf("бесплатный пробный в режиме paid: %v", err)
	}
}

func TestPaidTrialModes(t *testing.T) {
	ctx := context.Background()
	for mode, want := range map[string]struct{ free, paid bool }{"free": {true, false}, "paid": {false, true}, "both": {true, true}} {
		e := newTrialEnv(t, mode)
		u, _ := e.st.User(ctx, e.user.ID)
		if !e.c.TrialOpen(u, false) {
			t.Errorf("%s: пробный не предложен", mode)
		}
		_, paid := e.c.PaidTrial()
		if paid != want.paid {
			t.Errorf("%s: платный %v", mode, paid)
		}
		_, ferr := e.c.Trial(ctx, e.user.ID)
		if (ferr == nil) != want.free {
			t.Errorf("%s: бесплатный пробный: %v", mode, ferr)
		}
	}
	e := newTrialEnv(t, "free")
	e.topup(t, trialPrice)
	if _, err := e.buyTrial(t, "k-free-mode-00001"); !errors.Is(err, core.ErrTrialOff) {
		t.Fatalf("платный в режиме free: %v", err)
	}
	e = newTrialEnv(t, "paid")
	if err := e.cfg.Set("trial.price", "0"); err != nil {
		t.Fatal(err)
	}
	u, _ := e.st.User(ctx, e.user.ID)
	if e.c.TrialOpen(u, false) {
		t.Fatal("режим paid с нулевой ценой предлагает пробный")
	}
}

func TestPaidTrialHiddenTariffKeepsMoney(t *testing.T) {
	e := newTrialEnv(t, "paid")
	hidden, err := e.c.SaveTariff(context.Background(), core.AsActor(owner), core.Tariff{Name: "Скрытый", Active: false,
		Periods: []core.Period{{Days: 30, Price: price}}, Squads: []string{"a"}})

	if err != nil {
		t.Fatal(err)
	}
	e.topup(t, trialPrice)
	if _, err := e.c.BuyTrial(context.Background(), e.user.ID, hidden.ID, 30, trialPrice, "k-hidden-0000001"); !errors.Is(err, core.ErrTariffHidden) {
		t.Fatalf("скрытый тариф после пробного: %v", err)
	}
	if e.balance(t) != trialPrice {
		t.Fatal("деньги списаны за отказанную покупку")
	}
}

// Спека paid-trial: пробный за 10 ₽ на 3 дня, «Месяц» после, оплата с согласием: пробный и согласие на «Месяц».
func TestPaidTrialWithConsent(t *testing.T) {
	e := newTrialEnv(t, "paid")
	ctx := context.Background()
	out, err := e.buyTrial(t, "trial-key-000000003")
	if err != nil || out.Short == nil || out.Short.Missing != trialPrice {
		t.Fatalf("без денег: %+v %v", out, err)
	}
	p, _, err := e.c.CreateSavingPayment(ctx, e.user.ID, "fake", trialPrice, "",
		core.ConsentRequest{TariffID: e.plan.ID, Days: 30, Agree: true, Amount: price, Trial: true})
	if err != nil {
		t.Fatal(err)
	}
	e.paid(t, p, pmRef)
	sub := e.sub(t)
	if !sub.Trial || sub.PeriodDays != 3 || sub.AfterTariffID != e.plan.ID {
		t.Fatalf("после оплаты нет пробного: %+v", sub)
	}
	cs := e.consent(t)
	if cs.TariffID != e.plan.ID || cs.Days != 30 || cs.Amount != price || cs.Status != core.ConsentActive {
		t.Fatalf("согласие: %+v", cs)
	}
}

func TestAfterTrialAutopay(t *testing.T) {
	e := newTrialEnv(t, "paid")
	ctx := context.Background()
	p, _, err := e.c.CreateSavingPayment(ctx, e.user.ID, "fake", trialPrice, "",
		core.ConsentRequest{TariffID: e.plan.ID, Days: 30, Agree: true, Amount: price, Trial: true})
	if err != nil {
		t.Fatal(err)
	}
	e.paid(t, p, pmRef)
	if _, err := e.buyTrial(t, "trial-key-000000004"); err != nil {
		t.Fatal(err)
	}
	e.beforeEnd(t, 30) // окно списания у пробного на три дня не больше полсрока (36 ч)
	if n := e.charge(t); n != 1 {
		t.Fatalf("списаний %d, ждали 1", n)
	}
	if !e.sub(t).Trial {
		t.Fatal("тариф включился до подтверждения кассы")
	}
	e.confirmCharge(t)
	sub := e.sub(t)
	if sub.Trial || sub.TariffID != e.plan.ID || sub.PeriodDays != 30 || sub.AfterTariffID != 0 {
		t.Fatalf("после автоплатежа: %+v", sub)
	}
	if e.balance(t) != 0 {
		t.Fatalf("баланс %d: деньги автоплатежа должны уйти на тариф", e.balance(t))
	}
}

func TestAfterTrialFromBalance(t *testing.T) {
	e := newTrialEnv(t, "paid")
	e.topup(t, trialPrice+price)
	if _, err := e.buyTrial(t, "trial-key-000000005"); err != nil {
		t.Fatal(err)
	}
	e.clock.Add(3*24*time.Hour + time.Minute)
	if n, err := e.c.ExpireDue(context.Background()); err != nil || n != 0 {
		t.Fatalf("подписка закончилась, хотя денег хватает: %d %v", n, err)
	}
	e.process(t)
	sub := e.sub(t)
	if sub.Trial || sub.TariffID != e.plan.ID || sub.Status != core.SubActive || e.balance(t) != 0 {
		t.Fatalf("после пробного: %+v, баланс %d", sub, e.balance(t))
	}
	if e.sent("notify.after_trial") != 1 {
		t.Fatal("абонент не узнал о смене")
	}
}

func TestAfterTrialNoMoneyEnds(t *testing.T) {
	e := newTrialEnv(t, "paid")
	e.topup(t, trialPrice)
	if _, err := e.buyTrial(t, "trial-key-000000006"); err != nil {
		t.Fatal(err)
	}
	e.clock.Add(3*24*time.Hour + time.Minute)
	if n, err := e.c.ExpireDue(context.Background()); err != nil || n != 1 {
		t.Fatalf("подписка не закончилась: %d %v", n, err)
	}
	e.process(t)
	if e.sub(t).Status != core.SubExpired || e.sent("notify.trial_expired") != 1 || e.sent("notify.after_trial") != 0 {
		t.Fatal("без денег подписка должна закончиться с сообщением о конце пробного")
	}
}

// Скрытый тариф после пробного не продаётся: автоплатёж его не списывает, как не покупает и путь с баланса.
// Согласие остаётся: откроют тариф до конца пробного, спишется как обычно, нет, пробный кончится сообщением.
func TestAfterTrialHiddenTariffAutopayNotCharged(t *testing.T) {
	for _, reopen := range []bool{false, true} {
		name := map[bool]string{false: "скрыт до конца пробного", true: "открыли до конца пробного"}[reopen]
		t.Run(name, func(t *testing.T) {
			e := newTrialEnv(t, "paid")
			ctx := context.Background()
			p, _, err := e.c.CreateSavingPayment(ctx, e.user.ID, "fake", trialPrice, "",
				core.ConsentRequest{TariffID: e.plan.ID, Days: 30, Agree: true, Amount: price, Trial: true})
			if err != nil {
				t.Fatal(err)
			}
			e.paid(t, p, pmRef)
			if _, err := e.buyTrial(t, "trial-key-00000103"); err != nil {
				t.Fatal(err)
			}
			show := func(active bool) {
				t.Helper()
				if _, err := e.c.SaveTariff(ctx, core.AsActor(owner), core.Tariff{ID: e.plan.ID, Name: "Месяц", Active: active,
					Periods: []core.Period{{Days: 30, Price: price}}, Squads: []string{"a", "b"}, Version: tariffVersion(t, e.c, e.plan.ID)}); err != nil {
					t.Fatal(err)
				}
			}
			show(false)
			e.beforeEnd(t, 30)
			e.charge(t)
			if n := len(e.gw.Charges()); n != 0 {
				t.Fatalf("списаний %d: с карты сняли цену скрытого тарифа", n)
			}
			if cs := e.consent(t); cs.Status != core.ConsentActive {
				t.Fatalf("согласие: %+v", cs)
			}
			if e.sent("notify.recurring_paused_price")+e.sent("notify.recurring_paused_tariff") != 0 {
				t.Fatal("просьба подтвердить условия, которые не изменились")
			}
			if reopen {
				show(true)
				e.charge(t)
				if ch := e.gw.Charges(); len(ch) != 1 || ch[0].Amount != price {
					t.Fatalf("после открытия тарифа: %+v", ch)
				}
				e.confirmCharge(t)
				if s := e.sub(t); s.Trial || s.TariffID != e.plan.ID {
					t.Fatalf("тариф не включился: %+v", s)
				}
			} else {
				e.clock.Add(31 * time.Hour)
				if n, err := e.c.ExpireDue(ctx); err != nil || n != 1 {
					t.Fatalf("пробный не закончился: %d %v", n, err)
				}
				e.process(t)
				if e.sent("notify.after_trial_unavailable") != 1 || e.sub(t).Status != core.SubExpired {
					t.Fatalf("сообщение %d, подписка %+v", e.sent("notify.after_trial_unavailable"), e.sub(t))
				}
				e.charge(t)
				if cs := e.consent(t); cs.Status != core.ConsentActive || e.sent("notify.recurring_paused_tariff") != 0 {
					t.Fatalf("после конца пробного согласие %+v, сообщений о смене тарифа %d", cs, e.sent("notify.recurring_paused_tariff"))
				}
			}
			if e.balance(t) != 0 {
				t.Fatalf("баланс %d", e.balance(t))
			}
			if err := moneyOK(t, e.st); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// Платный пробный на день: касса отказала, повтор пришёлся бы после конца, денег на балансе нет. Пробный кончается
// сообщением о конце, а согласие, как у подписки, кончившейся без списания, ждёт новой покупки этого тарифа:
// сообщения о смене тарифа нет, после покупки «Месяца» автоплатёж продлевает её как обычно.
func TestPaidTrialEndedWithoutChargeKeepsConsent(t *testing.T) {
	e := newTrialEnv(t, "paid")
	ctx := context.Background()
	if err := e.cfg.Set("trial.paid_days", "1"); err != nil {
		t.Fatal(err)
	}
	p, _, err := e.c.CreateSavingPayment(ctx, e.user.ID, "fake", trialPrice, "",
		core.ConsentRequest{TariffID: e.plan.ID, Days: 30, Agree: true, Amount: price, Trial: true})
	if err != nil {
		t.Fatal(err)
	}
	e.paid(t, p, pmRef)
	if _, err := e.buyTrial(t, "trial-key-00000105"); err != nil {
		t.Fatal(err)
	}
	e.gw.Decline[pmRef] = true
	e.beforeEnd(t, 12)
	e.charge(t)
	e.clock.Add(12*time.Hour + time.Minute)
	if n, err := e.c.ExpireDue(ctx); err != nil || n != 1 {
		t.Fatalf("пробный не закончился: %d %v", n, err)
	}
	e.process(t)
	e.charge(t)
	if cs := e.consent(t); cs.Status != core.ConsentActive || e.sent("notify.recurring_paused_tariff") != 0 || e.sent("notify.trial_expired") != 1 {
		t.Fatalf("согласие %+v, о смене тарифа %d, о конце пробного %d", cs, e.sent("notify.recurring_paused_tariff"), e.sent("notify.trial_expired"))
	}

	e.gw.Decline[pmRef] = false
	e.topup(t, price)
	if _, err := e.c.Buy(ctx, e.user.ID, e.plan.ID, 30); err != nil {
		t.Fatal(err)
	}
	e.beforeEnd(t, 47)
	if n := e.charge(t); n != 1 {
		t.Fatalf("списаний после покупки %d, ждали 1", n)
	}
}
