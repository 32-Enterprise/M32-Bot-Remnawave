package core_test

import (
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

// boughtEnv это абонент с балансом 10000 и тарифом «Месяц» за 100.
func boughtEnv(t *testing.T) (*env, core.Tariff) {
	t.Helper()
	e := newEnv(t)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	e.topup(t, 10000)
	return e, tr
}

// TestFaultMoneyBuy: сбой хранилища на любом шаге покупки, пополнения и ручной правки не теряет деньги,
// не оставляет полупокупки, а повтор даёт то же, что покупка без сбоя.
func TestFaultMoneyBuy(t *testing.T) {
	sweep(t, []sweepCase{
		{name: "покупка", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e, tr := boughtEnv(t)
			return e.st, func() error { _, err := e.c.Buy(ctxBg, e.user.ID, tr.ID, 30); return err }
		}},
		{name: "продление", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e, tr := boughtEnv(t)
			if _, err := e.c.Buy(ctxBg, e.user.ID, tr.ID, 30); err != nil {
				t.Fatal(err)
			}
			e.process(t)
			return e.st, func() error { _, err := e.c.Buy(ctxBg, e.user.ID, tr.ID, 30); return err }
		}},
		{name: "покупка или корзина", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e, tr := boughtEnv(t)
			return e.st, func() error {
				_, err := e.c.BuyOrRemember(ctxBg, e.user.ID, tr.ID, 30, 100, "buy-key-000000000001")
				return err
			}
		}},
		{name: "ручная правка", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newEnv(t)
			return e.st, func() error {
				_, _, err := e.c.AdminAdjustOnce(ctxBg, core.AsActor(owner), e.user.ID, 500, "тест", "adj-key-000000000001")
				return err
			}
		}},
		{name: "дни от админа", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newEnv(t)
			e.bought(t)
			return e.st, func() error {
				_, _, err := e.c.GrantDaysOnce(ctxBg, core.AsActor(owner), e.user.ID, 7, "grant-key-0000000001")
				return err
			}
		}},
		{name: "пробный", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newEnv(t)
			return e.st, func() error { _, err := e.c.Trial(ctxBg, e.user.ID); return err }
		}},
	})
}

// TestFaultMoneyCredit: сбой при зачислении платежа не зачисляет его наполовину, повтор вебхука зачисляет один раз.
func TestFaultMoneyCredit(t *testing.T) {
	sweep(t, []sweepCase{
		{name: "вебхук кассы", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newPayEnv(t)
			p, inv, err := e.c.CreatePayment(ctxBg, e.user.ID, "fake", 30000)
			if err != nil {
				t.Fatal(err)
			}
			ext := e.st.Payment(p.ID).ExternalID
			return e.st, func() error {
				return e.c.Credit(ctxBg, "fake", core.GatewayEvent{PaymentID: p.ID, ExternalID: ext, ExtAmount: inv.ExtAmount, Status: core.PayPaid})
			}
		}},
		{name: "ручная касса", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newPayEnv(t)
			p, _, err := e.c.CreatePayment(ctxBg, e.user.ID, "manual", 30000)
			if err != nil {
				t.Fatal(err)
			}
			return e.st, func() error { return e.c.ConfirmManual(ctxBg, core.AsActor(owner), p.ID) }
		}},
		{name: "создание платежа", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newPayEnv(t)
			return e.st, func() error { _, _, err := e.c.CreatePayment(ctxBg, e.user.ID, "fake", 30000); return err }
		}},
		{name: "звёзды: возврат", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newStarsEnv(t)
			p, inv, err := e.c.CreatePayment(ctxBg, e.user.ID, "stars", 30000)
			if err != nil {
				t.Fatal(err)
			}
			if err := e.c.Credit(ctxBg, "stars", core.GatewayEvent{PaymentID: p.ID, ExternalID: "charge-9", ExtAmount: inv.ExtAmount, Status: core.PayPaid}); err != nil {
				t.Fatal(err)
			}
			if _, err := e.c.Buy(ctxBg, e.user.ID, e.tariff.ID, 30); err != nil {
				t.Fatal(err)
			}
			return e.st, func() error { return e.c.RefundStars(ctxBg, core.AsActor(owner), p.ID) }
		}},
		{name: "возврат: смена и дни", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e, p, _, _ := planRefund{60000, 20, 0, 50000, 30000, 20000}.build(t)
			return e.st, func() error { return e.c.Credit(ctxBg, "fake", refundEvent(p)) }
		}},
		{name: "возврат: смена дороже остатка", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e, p, _, _ := planRefund{10000, 20, 40000, 30000, 50000, 0}.build(t)
			return e.st, func() error { return e.c.Credit(ctxBg, "fake", refundEvent(p)) }
		}},
		{name: "возврат: подарок дороже остатка", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newPayEnv(t)
			payFake(t, e, 100000)
			p := payFake(t, e, 10000)
			tr := e.tariff(t, "Подарок", core.Period{Days: 30, Price: 110000})
			if _, err := e.c.BuyGift(ctxBg, e.user.ID, tr.ID, 30, periodPrice(tr, 30), giftKey); err != nil {
				t.Fatal(err)
			}
			return e.st, func() error { return e.c.Credit(ctxBg, "fake", refundEvent(p)) }
		}},
		{name: "возврат: заявка без покрытия", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newRefBackEnv(t)
			setCfg(t, e.env, "ref.withdraw_hold_days", "14")
			_, old := e.friendBuysVia(t, "fake")
			e.clock.Add(15 * day)
			e.friendBuysVia(t, "fake")
			mustWithdraw(t, e, e.user.ID, 1500)
			return e.st, func() error { return refundWays[0].refund(e, old) }
		}},
		{name: "звёзды: автоплатёж звёздами", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newStarsEnv(t)
			return e.st, func() error {
				_, err := e.c.ChargeRecurring(ctxBg, e.user.ID, e.tariff.ID, "charge-1", 100, true)
				return err
			}
		}},
	})
}

// TestFaultMoneyGrowth: сбой при подарке и промокоде не списывает и не начисляет наполовину.
func TestFaultMoneyGrowth(t *testing.T) {
	sweep(t, []sweepCase{
		{name: "покупка подарка", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e, tr := boughtEnv(t)
			return e.st, func() error {
				_, err := e.c.BuyGift(ctxBg, e.user.ID, tr.ID, 30, periodPrice(tr, 30), giftKey)
				return err
			}
		}},
		{name: "получение подарка", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e, tr := boughtEnv(t)
			code := giftFor(t, e, tr, 30, giftKey)
			to := newEnvUser(t, e, 2002)
			return e.st, func() error { _, err := e.c.ClaimGift(ctxBg, to, code); return err }
		}},
		{name: "отмена подарка", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e, tr := boughtEnv(t)
			giftFor(t, e, tr, 30, giftKey)
			gifts, err := e.c.MyGifts(ctxBg, e.user.ID)
			if err != nil {
				t.Fatal(err)
			}
			return e.st, func() error { _, err := e.c.CancelGift(ctxBg, e.user.ID, gifts[0].ID); return err }
		}},
		{name: "промокод на деньги", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newEnv(t)
			e.promo(t, core.Promo{Code: "SUMMER", Kind: core.PromoMoney, Value: 10000, MaxUses: 10})
			return e.st, func() error { _, err := e.c.ApplyPromo(ctxBg, e.user.ID, "summer"); return err }
		}},
		{name: "промокод на дни", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newEnv(t)
			e.bought(t)
			e.promo(t, core.Promo{Code: "DAYS07", Kind: core.PromoDays, Value: 7, MaxUses: 10})
			return e.st, func() error { _, err := e.c.ApplyPromo(ctxBg, e.user.ID, "days07"); return err }
		}},
		{name: "приглашённый", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newEnv(t)
			return e.st, func() error { _, err := e.c.RegisterRef(ctxBg, 3003, "petr", "ru", e.user.RefCode); return err }
		}},
	})
}
