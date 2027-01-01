package core_test

import (
	"context"
	"errors"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// starsPaid зачисляет абоненту платёж Stars на amount копеек.
func starsPaid(t *testing.T, e *starsEnv, amount int64) core.Payment {
	t.Helper()
	ctx := context.Background()
	p, inv, err := e.c.CreatePayment(ctx, e.user.ID, "stars", amount)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.c.Credit(ctx, "stars", core.GatewayEvent{PaymentID: p.ID, ExternalID: "charge-" + itoa(int(p.ID)), ExtAmount: inv.ExtAmount, Status: core.PayPaid}); err != nil {
		t.Fatal(err)
	}
	return p
}

// Возврат Stars, когда денег на балансе не хватает: пробная подписка не срезается, незабранные подарки закрываются
// с новых, пока не покроют остаток, лишние подарки остаются открытыми.
func TestRefundStarsRest(t *testing.T) {
	ctx := context.Background()
	t.Run("пробная подписка без среза", func(t *testing.T) {
		e := newStarsEnv(t)
		sub, err := e.c.Trial(ctx, e.user.ID)
		if err != nil {
			t.Fatal(err)
		}
		p := starsPaid(t, e, 30000)
		if _, err := e.c.AdminAdjust(ctx, core.AsActor(owner), e.user.ID, -25000, "ушло на другое"); err != nil {
			t.Fatal(err)
		}
		if err := e.c.RefundStars(ctx, core.AsActor(owner), p.ID); err != nil {
			t.Fatal(err)
		}
		if got, _ := e.c.Sub(ctx, e.user.ID); !got.ExpiresAt.Equal(sub.ExpiresAt) {
			t.Fatalf("пробная срезана: %v, было %v", got.ExpiresAt, sub.ExpiresAt)
		}
		if b := e.balance(t); b != 0 {
			t.Fatalf("баланс %d", b)
		}
	})
	t.Run("подарки закрываются с новых до остатка", func(t *testing.T) {
		e := newStarsEnv(t)
		tr := e.env.tariff(t, "Неделя", core.Period{Days: 30, Price: 10000})
		p := starsPaid(t, e, 30000)
		e.topup(t, 10000)
		for i := range 4 {
			if _, err := e.c.BuyGift(ctx, e.user.ID, tr.ID, 30, periodPrice(tr, 30), "gift-key-00000000000"+itoa(i)); err != nil {
				t.Fatal(err)
			}
		}
		if err := e.c.RefundStars(ctx, core.AsActor(owner), p.ID); err != nil {
			t.Fatal(err)
		}
		gifts, err := e.c.MyGifts(ctx, e.user.ID)
		if err != nil {
			t.Fatal(err)
		}
		open := 0
		for _, g := range gifts {
			if g.Status(e.clock.Now()) == "open" {
				open++
			}
		}
		if open != 1 || e.balance(t) != 0 {
			t.Fatalf("открытых подарков %d (ждали 1), баланс %d", open, e.balance(t))
		}
		if err := moneyOK(t, e.st); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("касса звёзд выключена", func(t *testing.T) {
		e := newStarsEnv(t)
		p := starsPaid(t, e, 30000)
		c := core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner})
		if err := c.RefundStars(ctx, core.AsActor(owner), p.ID); !errors.Is(err, core.ErrNoGateway) {
			t.Fatalf("ждали ErrNoGateway, получили %v", err)
		}
		if e.balance(t) != 30000 || len(e.asked) != 0 {
			t.Fatal("возврат без кассы что-то сделал")
		}
	})
}

// Вебхук, который не относится к платежу, ничего не двигает: чужая касса, нет номеров, не тот номер при возврате,
// незнакомый статус. Платёж из бота зачисляется только своему абоненту.
func TestCreditForeignEvents(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name    string
		gateway string
		ev      func(p core.Payment) core.GatewayEvent
		want    error
	}{
		{"платёж другой кассы", "manual", func(p core.Payment) core.GatewayEvent {
			return core.GatewayEvent{PaymentID: p.ID, ExternalID: p.ExternalID, ExtAmount: 30000, Status: core.PayPaid}
		}, core.ErrNotFound},
		{"без номеров", "fake", func(core.Payment) core.GatewayEvent {
			return core.GatewayEvent{ExtAmount: 30000, Status: core.PayPaid}
		}, core.ErrNotFound},
		{"возврат с чужим номером", "fake", func(p core.Payment) core.GatewayEvent {
			return core.GatewayEvent{PaymentID: p.ID, ExternalID: "fake-other", Status: core.PayRefunded}
		}, core.ErrInvalid},
		{"незнакомый статус", "fake", func(p core.Payment) core.GatewayEvent {
			return core.GatewayEvent{PaymentID: p.ID, ExternalID: p.ExternalID, ExtAmount: 30000, Status: core.PayPending}
		}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newPayEnv(t)
			p, _, err := e.c.CreatePayment(ctx, e.user.ID, "fake", 30000)
			if err != nil {
				t.Fatal(err)
			}
			p = e.st.Payment(p.ID)
			before := e.st.Fingerprint()
			if err := e.c.Credit(ctx, tc.gateway, tc.ev(p)); !errors.Is(err, tc.want) || (tc.want == nil && err != nil) {
				t.Fatalf("ждали %v, получили %v", tc.want, err)
			}
			if e.st.Fingerprint() != before {
				t.Fatal("вебхук не к платежу что-то изменил")
			}
		})
	}
	t.Run("свой и чужой платёж из бота", func(t *testing.T) {
		e := newStarsEnv(t)
		other := newEnvUser(t, e.env, 2002)
		p, inv, err := e.c.CreatePayment(ctx, e.user.ID, "stars", 30000)
		if err != nil {
			t.Fatal(err)
		}
		ev := core.GatewayEvent{PaymentID: p.ID, ExternalID: "charge-1", ExtAmount: inv.ExtAmount, Status: core.PayPaid}
		if err := e.c.CreditOwn(ctx, other, "stars", ev); !errors.Is(err, core.ErrNotFound) {
			t.Fatalf("чужой платёж: %v", err)
		}
		if err := e.c.CreditOwn(ctx, e.user.ID, "stars", ev); err != nil {
			t.Fatal(err)
		}
		if e.balance(t) != 30000 || e.env.balanceOf(t, other) != 0 {
			t.Fatalf("баланс %d, у другого %d", e.balance(t), e.env.balanceOf(t, other))
		}
	})
}

// Создание платежа: сумма вне пределов кассы отклоняется с пределами, касса без автоплатежа не оформляет согласие,
// номер счёта и источник платежа читаются, у неизвестного платежа пусто.
func TestCreatePaymentEdges(t *testing.T) {
	ctx := context.Background()
	e := newPayEnv(t)
	if err := e.cfg.Set("fake.max", "50000"); err != nil {
		t.Fatal(err)
	}
	_, _, err := e.c.CreatePayment(ctx, e.user.ID, "fake", 60000)
	var lim *core.LimitError
	if !errors.As(err, &lim) || !errors.Is(err, core.ErrAmountLimits) || lim.Max != 50000 || err.Error() != core.ErrAmountLimits.Error() {
		t.Fatalf("сумма больше предела: %v", err)
	}
	if err := e.cfg.Set("recurring.enabled", "true"); err != nil {
		t.Fatal(err)
	}
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
	req := core.ConsentRequest{TariffID: tr.ID, Days: 30, Agree: true, Amount: 25000}
	c := core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner,
		Gateways: []core.Gateway{e.fake}, Methods: e.cfg})
	if _, _, err := c.CreateSavingPayment(ctx, e.user.ID, "fake", 25000, "", req); !errors.Is(err, core.ErrNotRecurring) {
		t.Fatalf("согласие через кассу без автоплатежа: %v", err)
	}
	p, _, err := e.c.CreatePaymentFrom(ctx, e.user.ID, "fake", 30000, "cabinet")
	if err != nil {
		t.Fatal(err)
	}
	if got := e.c.PaymentExternalID(ctx, p.ID); got == "" || got != e.st.Payment(p.ID).ExternalID {
		t.Fatalf("номер счёта %q", got)
	}
	if got := e.c.PaymentSource(ctx, p.ID); got != "cabinet" {
		t.Fatalf("источник %q", got)
	}
	if e.c.PaymentExternalID(ctx, 9999) != "" || e.c.PaymentSource(ctx, 9999) != "" {
		t.Fatal("у неизвестного платежа не пусто")
	}
}
