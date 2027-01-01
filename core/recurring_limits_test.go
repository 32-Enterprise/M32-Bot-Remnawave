package core_test

import (
	"context"
	"errors"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// plategaLimit это пределы подписки Platega: интервал «день» до 31, сумма целыми рублями.
func plategaLimit(days int, amount int64) bool { return days >= 1 && days <= 31 && amount%100 == 0 }

func names(list []core.GatewayInfo) []string {
	var out []string
	for _, g := range list {
		out = append(out, g.Name)
	}
	return out
}

// Касса-подписка с пределами видна в списке касс с автоплатежом и оформляет подписку, только если срок и сумма
// в её пределах. Иначе прямой запрос получает ErrNotRecurring и платёж не создаётся, а обычная оплата той же кассой
// доступна. Платёж подписки помечается Recurring.
func TestSubscriptionLimits(t *testing.T) {
	cases := []struct {
		name   string
		days   int
		price  int64
		listed bool
	}{
		{"месячный тариф 299 ₽", 30, 29900, true},
		{"31 день", 31, 29900, true},
		{"тариф на 90 дней", 90, 29900, false},
		{"сумма с копейками", 30, 29950, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newSubEnv(t)
			e.sg.Limit = plategaLimit
			ctx := context.Background()
			tr := e.tariff(t, "Тариф", core.Period{Days: tc.days, Price: tc.price})
			if got := names(e.c.RecurringGateways(tc.days, tc.price)); (len(got) == 1) != tc.listed {
				t.Fatalf("список касс с автоплатежом %v, ждали касса видна: %v", got, tc.listed)
			}
			if err := e.c.RememberBuy(ctx, e.user.ID, tr.ID, tc.days, tc.price); err != nil {
				t.Fatal(err)
			}
			if got := names(e.c.AutopayGateways(ctx, e.user.ID)); (len(got) == 1) != tc.listed {
				t.Fatalf("кассы для выбора абонента %v, ждали касса видна: %v", got, tc.listed)
			}
			before := len(e.st.AllPayments())
			req := core.ConsentRequest{TariffID: tr.ID, Days: tc.days, Agree: true, Amount: tc.price}
			p, inv, err := e.c.CreateSavingPayment(ctx, e.user.ID, "fake", tc.price, "", req)
			if !tc.listed {
				if !errors.Is(err, core.ErrNotRecurring) || len(e.st.AllPayments()) != before || len(e.sg.Created()) != 0 {
					t.Fatalf("подписка вне пределов: %v, платежей %d", err, len(e.st.AllPayments())-before)
				}
				if _, _, err := e.c.CreatePayment(ctx, e.user.ID, "fake", tc.price); err != nil {
					t.Fatalf("обычная оплата той же кассой: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			saved := e.st.Payment(p.ID)
			if got := e.sg.Created(); len(got) != 1 || got[0] != tc.days || inv.URL == "" {
				t.Fatalf("подписка у кассы %v, ссылка %q", got, inv.URL)
			}
			if !saved.Recurring || saved.Amount != tc.price || saved.ExternalID == "" {
				t.Fatalf("платёж подписки: recurring %v, сумма %d, номер %q", saved.Recurring, saved.Amount, saved.ExternalID)
			}
		})
	}
}

// Признак Recurring только у платежа подписки кассы: обычный счёт и счёт с сохранением способа его не несут.
func TestRecurringMarksOnlySubscription(t *testing.T) {
	e := newRecEnv(t)
	ctx := context.Background()
	plain, _, err := e.c.CreatePayment(ctx, e.user.ID, "fake", price)
	if err != nil {
		t.Fatal(err)
	}
	saving, _, err := e.c.CreateSavingPayment(ctx, e.user.ID, "fake", price, "", e.req(true))
	if err != nil {
		t.Fatal(err)
	}
	if e.st.Payment(plain.ID).Recurring || e.st.Payment(saving.ID).Recurring {
		t.Fatal("признак подписки у обычного платежа")
	}
}

// Без запомненного выбора видны все кассы с автоплатежом: пределы спрашивать не о чем. Выбор без условий
// (срок на 1 день) тоже не скрывает кассы, отказ абонент увидит в условиях.
func TestAutopayGatewaysWithoutChoice(t *testing.T) {
	e := newSubEnv(t)
	e.sg.Limit = plategaLimit
	ctx := context.Background()
	if got := names(e.c.AutopayGateways(ctx, e.user.ID)); len(got) != 1 {
		t.Fatalf("без выбора: %v", got)
	}
	short := e.tariff(t, "День", core.Period{Days: 1, Price: 5000})
	if err := e.c.RememberBuy(ctx, e.user.ID, short.ID, 1, 5000); err != nil {
		t.Fatal(err)
	}
	if got := names(e.c.AutopayGateways(ctx, e.user.ID)); len(got) != 1 {
		t.Fatalf("выбор без условий: %v", got)
	}
	if err := e.cfg.Set("recurring.enabled", "false"); err != nil {
		t.Fatal(err)
	}
	if got := e.c.AutopayGateways(ctx, e.user.ID); len(got) != 0 {
		t.Fatalf("автоплатёж выключен, а кассы есть: %v", names(got))
	}
}

// Платный пробный дешевле продления: касса-подписка одной суммой его не оформит, и в списке касс с автоплатежом
// для выбора пробного её нет. Касса, которая сохраняет способ оплаты, для пробного видна.
func TestAutopayGatewaysPaidTrial(t *testing.T) {
	ctx := context.Background()
	trialChosen := func(t *testing.T, e *recEnv) {
		t.Helper()
		for k, v := range map[string]string{"trial.mode": "paid", "trial.price": "1000", "trial.paid_days": "3", "trial.enabled": "true"} {
			if err := e.cfg.Set(k, v); err != nil {
				t.Fatal(err)
			}
		}
		if out, err := e.buyTrial(t, "trial-key-000000001"); err != nil || out.Short == nil {
			t.Fatalf("пробный без денег: %+v %v", out, err)
		}
	}
	sub := newSubEnv(t)
	trialChosen(t, sub.recEnv)
	if got := names(sub.c.AutopayGateways(ctx, sub.user.ID)); len(got) != 0 {
		t.Fatalf("касса-подписка в списке для платного пробного: %v", got)
	}
	rec := newRecEnv(t)
	trialChosen(t, rec)
	if got := names(rec.c.AutopayGateways(ctx, rec.user.ID)); len(got) != 1 {
		t.Fatalf("касса с сохранением способа для платного пробного: %v", got)
	}
}

// Пока идёт тариф, другой тариф покупается ждущей сменой и включится только после текущего, а подписка кассы
// списывает раз в срок от первого списания. Для такого выбора кассы-подписки не видны, прямой запрос подписки
// получает ErrSubscribeLater без платежа и без запроса в кассу. Подписка на текущий тариф оформляется.
func TestSubscriptionOtherTariffWhileRunning(t *testing.T) {
	e := newSubEnv(t)
	ctx := context.Background()
	e.topup(t, price)
	if _, err := e.c.Buy(ctx, e.user.ID, e.plan.ID, 30); err != nil {
		t.Fatal(err)
	}
	other := e.tariff(t, "Другой", core.Period{Days: 30, Price: 30000})
	if err := e.c.RememberBuy(ctx, e.user.ID, other.ID, 30, 30000); err != nil {
		t.Fatal(err)
	}
	if got := names(e.c.AutopayGateways(ctx, e.user.ID)); len(got) != 0 {
		t.Fatalf("касса-подписка для другого тарифа, пока идёт текущий: %v", got)
	}
	_, amount, err := e.c.ConsentTerms(ctx, e.user.ID, other.ID, 30)
	if err != nil {
		t.Fatal(err)
	}
	before := len(e.st.AllPayments())
	req := core.ConsentRequest{TariffID: other.ID, Days: 30, Agree: true, Amount: amount}
	if _, _, err := e.c.CreateSavingPayment(ctx, e.user.ID, "fake", amount, "", req); !errors.Is(err, core.ErrSubscribeLater) ||
		len(e.st.AllPayments()) != before || len(e.sg.Created()) != 0 {
		t.Fatalf("подписка на другой тариф: %v, платежей %d", err, len(e.st.AllPayments())-before)
	}
	if err := e.c.RememberBuy(ctx, e.user.ID, e.plan.ID, 30, price); err != nil {
		t.Fatal(err)
	}
	if got := names(e.c.AutopayGateways(ctx, e.user.ID)); len(got) != 1 {
		t.Fatalf("касса-подписка для текущего тарифа: %v", got)
	}
}
