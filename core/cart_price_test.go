package core_test

import (
	"context"
	"errors"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// priceNotice отдаёт подстановки уведомлений о новой цене выбора.
func priceNotice(e *env) []map[string]string {
	var out []map[string]string
	for _, n := range e.notes.ToUsers {
		if n.Key == "notify.price_changed" {
			out = append(out, n.Vars)
		}
	}
	return out
}

// Умная корзина покупает не дороже цены, которую абонент видел, когда выбирал: тариф подорожал до пополнения, значит,
// ничего не списывается, деньги на балансе, выбор стёрт, а абонент видит новую цену. Подешевел: покупка по новой цене.
func TestSmartCartKeepsSeenPrice(t *testing.T) {
	for _, tc := range []struct {
		name   string
		price  int64 // цена к моменту пополнения, видел абонент 15000
		pay    int64 // пополнение, на балансе уже 5000
		bought bool
		left   int64
	}{
		{"подорожал, денег хватает и на новую цену", 20000, 20000, false, 25000},
		{"подорожал, пополнили ровно недостачу", 20000, 10000, false, 15000},
		{"подешевел", 12000, 10000, true, 3000},
		{"цена та же", 15000, 10000, true, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newPayEnv(t)
			ctx := context.Background()
			tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 15000})
			e.pay(t, 5000)
			out, err := e.c.BuyOrRemember(ctx, e.user.ID, tr.ID, 30, 15000, "seen-price-000000001")
			if err != nil || out.Short == nil {
				t.Fatalf("выбор не запомнен: %+v %v", out, err)
			}
			tr.Periods = []core.Period{{Days: 30, Price: tc.price}}
			if _, err := e.c.SaveTariff(ctx, core.AsActor(owner), tr); err != nil {
				t.Fatal(err)
			}
			e.pay(t, tc.pay)
			e.process(t)
			_, err = e.c.Sub(ctx, e.user.ID)
			if bought := err == nil; bought != tc.bought || (err != nil && !errors.Is(err, core.ErrNotFound)) {
				t.Fatalf("подписка куплена %v (%v), ждали %v", bought, err, tc.bought)
			}
			if b := e.balance(t); b != tc.left {
				t.Fatalf("баланс %d, ждали %d", b, tc.left)
			}
			if _, kept := e.c.PendingChoice(ctx, e.user.ID); kept {
				t.Fatal("выбор остался и сработает при следующем пополнении")
			}
			got := priceNotice(e.env)
			if tc.bought {
				if len(got) != 0 || notified(e.env, "notify.bought") != 1 {
					t.Fatalf("уведомления: %+v", e.notes.ToUsers)
				}
				return
			}
			if len(got) != 1 || got[0]["amount"] != "20000" || got[0]["was"] != "15000" || got[0]["days"] != "30" || notified(e.env, "notify.bought") != 0 {
				t.Fatalf("уведомления: %+v", e.notes.ToUsers)
			}
		})
	}
}

// Выбор, сделанный до обновления, цены не несёт: он покупается по текущей цене, как раньше.
func TestSmartCartUnknownPrice(t *testing.T) {
	e := newPayEnv(t)
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 20000})
	if err := e.st.Tx(ctx, func(tx core.Tx) error {
		return tx.SetPendingBuy(core.PendingBuy{UserID: e.user.ID, TariffID: tr.ID, Days: 30, CreatedAt: e.clock.Now()})
	}); err != nil {
		t.Fatal(err)
	}
	e.pay(t, 20000)
	if _, err := e.c.Sub(ctx, e.user.ID); err != nil || e.balance(t) != 0 {
		t.Fatalf("выбор без цены не куплен: %v, баланс %d", err, e.balance(t))
	}
}

// Платный пробный из корзины тоже не покупается дороже, чем его видел абонент.
func TestSmartCartKeepsSeenTrialPrice(t *testing.T) {
	for _, tc := range []struct {
		name   string
		price  string
		bought bool
		left   int64
	}{
		{"подорожал", "2000", false, 5000},
		{"подешевел", "500", true, 4500},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newTrialEnv(t, "paid")
			if out, err := e.buyTrial(t, "trial-seen-000000001"); err != nil || out.Short == nil {
				t.Fatalf("выбор не запомнен: %+v %v", out, err)
			}
			if err := e.cfg.Set("trial.price", tc.price); err != nil {
				t.Fatal(err)
			}
			p, _, err := e.c.CreatePayment(context.Background(), e.user.ID, "fake", 5000)
			if err != nil {
				t.Fatal(err)
			}
			e.paid(t, p, "")
			e.process(t)
			if _, err := e.c.Sub(context.Background(), e.user.ID); (err == nil) != tc.bought || e.balance(t) != tc.left {
				t.Fatalf("пробный куплен %v (%v), баланс %d", err == nil, err, e.balance(t))
			}
			if got := priceNotice(e.env); len(got) == 1 == tc.bought || (!tc.bought && (got[0]["amount"] != "2000" || got[0]["was"] != "1000" || got[0]["days"] != "3")) {
				t.Fatalf("уведомления о цене: %+v", got)
			}
		})
	}
}

// Тариф подорожал после выбора, а до оплаты абонент согласился с автоплатежом на новую сумму: он её видел, поэтому
// выбор покупается по ней. Согласие на другой тариф цену выбора не меняет.
func TestSmartCartPriceFromConsent(t *testing.T) {
	for _, tc := range []struct {
		name   string
		other  bool
		bought bool
	}{
		{"согласие на выбранный тариф", false, true},
		{"согласие на другой тариф", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newRecEnv(t)
			ctx := context.Background()
			if out, err := e.c.BuyOrRemember(ctx, e.user.ID, e.plan.ID, 30, price, "consent-price-0000001"); err != nil || out.Short == nil {
				t.Fatalf("выбор не запомнен: %+v %v", out, err)
			}
			e.plan.Periods = []core.Period{{Days: 30, Price: price + 5000}}
			if _, err := e.c.SaveTariff(ctx, core.AsActor(owner), e.plan); err != nil {
				t.Fatal(err)
			}
			req := e.req(true)
			req.Amount = price + 5000
			if tc.other {
				req.TariffID = e.tariff(t, "Другой", core.Period{Days: 30, Price: price + 5000}).ID
			}
			p, _, err := e.c.CreateSavingPayment(ctx, e.user.ID, "fake", price+5000, "", req)
			if err != nil {
				t.Fatal(err)
			}
			e.paid(t, p, "method-1")
			if _, err := e.c.Sub(ctx, e.user.ID); (err == nil) != tc.bought {
				t.Fatalf("подписка куплена %v (%v), ждали %v", err == nil, err, tc.bought)
			}
		})
	}
}
