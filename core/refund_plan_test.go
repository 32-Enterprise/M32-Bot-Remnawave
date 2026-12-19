package core_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

// payFake зачисляет абоненту e.user платёж кассы fake на amount копеек и отдаёт его.
func payFake(t *testing.T, e *payEnv, amount int64) core.Payment {
	t.Helper()
	ctx := context.Background()
	p, _, err := e.c.CreatePayment(ctx, e.user.ID, "fake", amount)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.c.Credit(ctx, "fake", core.GatewayEvent{ExternalID: p.ExternalID, ExtAmount: p.ExtAmount, Status: core.PayPaid}); err != nil {
		t.Fatal(err)
	}
	return p
}

// refundEvent это возврат платежа p от кассы fake.
func refundEvent(p core.Payment) core.GatewayEvent {
	return core.GatewayEvent{ExternalID: p.ExternalID, ExtAmount: p.ExtAmount, Status: core.PayRefunded}
}

// ledgerSum это сумма строк истории абонента вида kind.
func ledgerSum(st coretest.Inspect, userID int64, kind core.RefType) int64 {
	var sum int64
	for _, l := range st.AllLedger() {
		if l.UserID == userID && l.RefType == kind {
			sum += l.Amount
		}
	}
	return sum
}

// planRefund это абонент со ждущей сменой тарифа, оплаченной платежом, который потом вернут.
type planRefund struct {
	curPrice  int64 // цена 30 дней текущего тарифа; 0: подписка перенесена из панели
	left      int   // сколько дней текущей подписки осталось, когда покупают смену
	extra     int64 // свои деньги на балансе сверх цены текущего тарифа
	pay       int64 // платёж, который потом вернут
	planPrice int64 // цена смены на 30 дней
	spent     int64 // ушло с баланса после покупки смены
}

// build собирает абонента: текущая подписка, платёж, ждущая смена. Отдаёт платёж, текущий тариф (0 у перенесённой
// подписки) и подписку до смены.
func (pr planRefund) build(t *testing.T) (*payEnv, core.Payment, int64, core.Subscription) {
	t.Helper()
	e := newPayEnv(t)
	ctx := context.Background()
	var curID int64
	if pr.curPrice == 0 {
		sub := core.Subscription{UserID: e.user.ID, Status: core.SubActive, Imported: true,
			ExpiresAt: t0.Add(time.Duration(pr.left) * day), CreatedAt: t0, UpdatedAt: t0}
		if err := e.st.Tx(ctx, func(tx core.Tx) error { _, err := tx.SaveSub(sub); return err }); err != nil {
			t.Fatal(err)
		}
	} else {
		cur := e.tariff(t, "Месяц", core.Period{Days: 30, Price: pr.curPrice})
		curID = cur.ID
		e.topup(t, pr.curPrice)
		if _, err := e.c.Buy(ctx, e.user.ID, cur.ID, 30); err != nil {
			t.Fatal(err)
		}
		e.clock.Add(time.Duration(30-pr.left) * day)
	}
	if pr.extra > 0 {
		e.topup(t, pr.extra)
	}
	before, err := e.c.Sub(ctx, e.user.ID)
	if err != nil {
		t.Fatal(err)
	}
	plan := e.tariff(t, "Год", core.Period{Days: 30, Price: pr.planPrice})
	p := payFake(t, e, pr.pay)
	if sub, err := e.c.Buy(ctx, e.user.ID, plan.ID, 30); err != nil || sub.NextTariffID != plan.ID {
		t.Fatalf("смена не встала ждущей: %+v %v", sub, err)
	}
	if pr.spent > 0 {
		if _, err := e.c.AdminAdjust(ctx, core.AsActor(owner), e.user.ID, -pr.spent, "ушло на другое"); err != nil {
			t.Fatal(err)
		}
	}
	return e, p, curID, before
}

// Возврат платежа, которым оплачена ждущая смена тарифа: смена отменяется, её цена покрывает остаток, который
// не покрыл баланс, а что сверх остатка, возвращается на баланс строкой отмены смены. Срок текущей подписки
// срезается только на то, что смена не покрыла. Отменять после возврата нечего, в день окончания смена не включается.
func TestRefundCancelsQueuedPlan(t *testing.T) {
	cases := []struct {
		name    string
		pr      planRefund
		balance int64 // баланс после возврата
		cut     int   // на сколько дней срезан срок текущей подписки
		back    int64 // сколько вернулось на баланс строкой отмены смены
		note    string
	}{
		{"перенесённая из панели", planRefund{0, 10, 0, 50000, 50000, 0}, 0, 0, 0, "notify.plan_closed"},
		{"платная, осталось 2 дня", planRefund{30000, 2, 0, 50000, 50000, 0}, 0, 0, 0, "notify.plan_closed"},
		{"платная, осталось 20 дней", planRefund{10000, 20, 0, 30000, 30000, 0}, 0, 0, 0, "notify.plan_closed"},
		{"смена меньше остатка: дни срезаются", planRefund{60000, 20, 0, 50000, 30000, 20000}, 0, 10, 0, "notify.plan_closed"},
		{"смена больше остатка: разница на баланс", planRefund{10000, 20, 40000, 30000, 50000, 0}, 40000, 0, 40000, "notify.plan_closed_rest"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e, p, curID, before := tc.pr.build(t)
			ctx := context.Background()
			if err := e.c.Credit(ctx, "fake", refundEvent(p)); err != nil {
				t.Fatal(err)
			}
			sub, _ := e.c.Sub(ctx, e.user.ID)
			if sub.NextTariffID != 0 || sub.NextPrice != 0 || sub.NextBuyID != 0 {
				t.Fatalf("смена осталась после возврата: %+v", sub)
			}
			if want := before.ExpiresAt.Add(-time.Duration(tc.cut) * day); !sub.ExpiresAt.Equal(want) {
				t.Fatalf("срок до %v, ждали %v", sub.ExpiresAt, want)
			}
			if b := e.balance(t); b != tc.balance {
				t.Fatalf("баланс %d, ждали %d", b, tc.balance)
			}
			if back := ledgerSum(e.st, e.user.ID, core.RefPlanCancel); back != tc.back {
				t.Fatalf("строкой отмены смены вернулось %d, ждали %d", back, tc.back)
			}
			if err := moneyOK(t, e.st); err != nil {
				t.Fatal(err)
			}
			found := false
			for _, n := range notifyTasks(t, e.env) {
				found = found || n.Key == tc.note && (tc.back == 0 || n.Vars["amount"] == itoa(int(tc.back)))
			}
			if !found {
				t.Fatalf("абонент не узнал об отмене смены (%s): %+v", tc.note, notifyTasks(t, e.env))
			}

			if err := e.c.CancelPlan(ctx, e.user.ID); !errors.Is(err, core.ErrNotFound) {
				t.Fatalf("отмена смены после возврата: %v", err)
			}
			e.clock.Add(sub.ExpiresAt.Sub(e.clock.Now()) + time.Minute)
			if _, err := e.c.ExpireDue(ctx); err != nil {
				t.Fatal(err)
			}
			after, _ := e.c.Sub(ctx, e.user.ID)
			if after.TariffID != curID || after.Status != core.SubExpired || after.NextTariffID != 0 {
				t.Fatalf("в день окончания: %+v", after)
			}
			if b := e.balance(t); b != tc.balance {
				t.Fatalf("баланс после дня окончания %d, ждали %d", b, tc.balance)
			}
			if err := moneyOK(t, e.st); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// Подаренная смена тарифа не деньги абонента: возврат его платежа её не отменяет, а остаток срезается днями.
func TestRefundKeepsGiftPlan(t *testing.T) {
	e := newPayEnv(t)
	ctx := context.Background()
	month := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 10000})
	pro := e.tariff(t, "Про", core.Period{Days: 30, Price: 30000})
	e.topup(t, 10000)
	if _, err := e.c.Buy(ctx, e.user.ID, month.ID, 30); err != nil {
		t.Fatal(err)
	}
	friend := newEnvUser(t, e.env, 2002)
	if _, err := e.c.AdminAdjust(ctx, core.AsActor(owner), friend, 30000, "тест"); err != nil {
		t.Fatal(err)
	}
	gift, err := e.c.BuyGift(ctx, friend, pro.ID, 30, periodPrice(pro, 30), giftKey)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.ClaimGift(ctx, e.user.ID, gift.Code); err != nil {
		t.Fatal(err)
	}
	p := payFake(t, e, 10000)
	if _, err := e.c.AdminAdjust(ctx, core.AsActor(owner), e.user.ID, -10000, "ушло на другое"); err != nil {
		t.Fatal(err)
	}
	if err := e.c.Credit(ctx, "fake", refundEvent(p)); err != nil {
		t.Fatal(err)
	}
	sub, _ := e.c.Sub(ctx, e.user.ID)
	if sub.NextTariffID != pro.ID || !sub.NextGift || !sub.ExpiresAt.Equal(e.clock.Now()) {
		t.Fatalf("после возврата: %+v", sub)
	}
	if e.balance(t) != 0 || e.balanceOf(t, friend) != 0 || ledgerSum(e.st, e.user.ID, core.RefPlanCancel) != 0 {
		t.Fatalf("баланс %d, у дарившего %d", e.balance(t), e.balanceOf(t, friend))
	}
	if err := moneyOK(t, e.st); err != nil {
		t.Fatal(err)
	}
}
