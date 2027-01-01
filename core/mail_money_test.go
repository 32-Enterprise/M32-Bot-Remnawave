package core_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// moneyMail это уведомления о деньгах абонента: списание с баланса и возврат на него, начисление, выплата, счёт
// и автоплатёж. Они служебные, как чек: письмом приходят и после отписки.
var moneyMail = []string{
	"notify.after_trial", "notify.after_trial_unavailable", "notify.plan_dropped", "notify.plan_closed",
	"notify.plan_closed_rest", "notify.gift_closed", "notify.gift_closed_rest", "notify.gift_refunded",
	"notify.withdraw_paid", "notify.withdraw_rejected", "notify.ref_bonus", "notify.pay_expired",
	"notify.recurring_on", "notify.recurring_not_saved", "notify.recurring_retry", "notify.recurring_paused_fails",
	"notify.recurring_paused_price", "notify.recurring_paused_tariff", "notify.recurring_off_admin",
	"notify.recurring_resubscribe",
}

// Уведомление о деньгах приходит письмом и отписавшемуся абоненту без Telegram. Напоминания и новости после
// отписки не приходят.
func TestUnsubscribedGetsMoneyMail(t *testing.T) {
	ctx := context.Background()
	check := func(key string, want []string) {
		t.Run(key, func(t *testing.T) {
			e := newEmailEnv(t)
			e.unsubscribe(t)
			before := len(e.mail.Messages())
			if err := e.c.NotifyUser(ctx, e.u.ID, key); err != nil {
				t.Fatal(err)
			}
			e.process(t)
			if got := mailsSince(e.mail, before); !slices.Equal(got, want) {
				t.Fatalf("письма после отписки: %v, ждали %v", got, want)
			}
		})
	}
	for _, key := range moneyMail {
		check(key, []string{key})
	}
	for _, key := range []string{"notify.remind", "notify.expired", "notify.not_connected", "notify.ref_days", "notify.gift_claimed"} {
		check(key, nil)
	}
}

// Платный пробный кончился, тариф после него оплачен с баланса: отписавшийся почтовый абонент получает письмо,
// как чек о покупке.
func TestUnsubscribedGetsAfterTrialMail(t *testing.T) {
	ctx := context.Background()
	e := newEmailEnv(t)
	setCfg(t, e.env, "trial.enabled", "true", "trial.mode", "paid", "trial.price", "1000", "trial.paid_days", "3",
		"trial.email", "true")
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: price})
	e.topup(t, trialPrice+price)
	e.unsubscribe(t)
	if _, err := e.c.BuyTrial(ctx, e.u.ID, tr.ID, 30, trialPrice, "trial-key-mail-000001"); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	before := len(e.mail.Messages())
	e.clock.Add(3*24*time.Hour + time.Minute)
	if _, err := e.c.ExpireDue(ctx); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	if sub, err := e.c.Sub(ctx, e.u.ID); err != nil || sub.Trial || sub.TariffID != tr.ID {
		t.Fatalf("тариф после пробного не включился: %+v %v", sub, err)
	}
	if got := mailsSince(e.mail, before); !slices.Equal(got, []string{"notify.after_trial"}) {
		t.Fatalf("письма после пробного: %v", got)
	}
}

// Бонус за друга, отказ по заявке на вывод и выплата: отписавшийся почтовый абонент узнаёт о каждом письмом.
func TestUnsubscribedGetsWithdrawMail(t *testing.T) {
	ctx := context.Background()
	e := newEmailEnv(t)
	e.unsubscribe(t)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 15000})
	friendBuys(t, e.env, 2001, tr, 15000)
	setCfg(t, e.env, "ref.withdraw", "true", "ref.withdraw_min", "1000", "ref.withdraw_hold_days", "0")
	e.process(t)
	if got := mailsSince(e.mail, 0); !slices.Equal(got, []string{"notify.ref_bonus"}) {
		t.Fatalf("письма после покупки друга: %v", got)
	}
	w, err := e.withdraw(1200, details)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.RejectWithdraw(ctx, core.AsActor(owner), w.ID, "Номер карты неполный"); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	if got := mailsSince(e.mail, 1); !slices.Equal(got, []string{"notify.withdraw_rejected"}) {
		t.Fatalf("письма после отказа: %v", got)
	}
	w, err = e.withdraw(1500, details)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.PayWithdraw(ctx, core.AsActor(owner), w.ID); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	if got := mailsSince(e.mail, 2); !slices.Equal(got, []string{"notify.withdraw_paid"}) {
		t.Fatalf("письма после выплаты: %v", got)
	}
}
