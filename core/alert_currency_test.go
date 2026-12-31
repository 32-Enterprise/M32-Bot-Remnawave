package core_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/pay/gatewaytest"
)

// curFake это касса со счётом в своей валюте, как Stripe в долларах или звёзды Telegram: на любой счёт она
// выставляет ext единиц валюты cur.
type curFake struct {
	gatewaytest.Fake
	cur string
	ext int64
}

func (f *curFake) Create(_ context.Context, p core.Payment) (core.Invoice, error) {
	return core.Invoice{ExternalID: fmt.Sprintf("fake-%d", p.ID), URL: "https://pay.test/fake", ExtAmount: f.ext, ExtCurrency: f.cur}, nil
}

// Суммы кассы в тревогах о неверной сумме и о частичном возврате. Рубли идут копейками, их бот пишет рублями,
// как amount. Центы Stripe и звёзды рублями писать нельзя: они идут готовой строкой с кодом валюты.
func TestAlertSumsInGatewayCurrency(t *testing.T) {
	for _, tc := range []struct {
		cur             string
		ext, got, back  int64
		want, gotS, out string
	}{
		{"RUB", 30000, 29900, 10000, "30000", "29900", "10000"},
		{"USD", 300, 299, 100, "3 USD", "2,99 USD", "1 USD"},
		{"XTR", 300, 299, 100, "300 XTR", "299 XTR", "100 XTR"},
	} {
		t.Run(tc.cur, func(t *testing.T) {
			e := newEnv(t)
			if err := e.cfg.Set("fake.enabled", "true"); err != nil {
				t.Fatal(err)
			}
			e.c = core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner,
				Gateways: []core.Gateway{&curFake{Fake: gatewaytest.Fake{Secret: "s"}, cur: tc.cur, ext: tc.ext}}})
			ctx := context.Background()
			p, _, err := e.c.CreatePayment(ctx, e.user.ID, "fake", 30000)
			if err != nil {
				t.Fatal(err)
			}
			ev := core.GatewayEvent{ExternalID: p.ExternalID, ExtAmount: tc.got, Status: core.PayPaid}
			if err := e.c.Credit(ctx, "fake", ev); !errors.Is(err, core.ErrAmountMismatch) {
				t.Fatalf("ждали ErrAmountMismatch, получили %v", err)
			}
			ev.ExtAmount = tc.ext
			if err := e.c.Credit(ctx, "fake", ev); err != nil {
				t.Fatal(err)
			}
			back := core.GatewayEvent{ExternalID: p.ExternalID, Refunded: tc.back, Status: core.PayRefunded}
			if err := e.c.Credit(ctx, "fake", back); err != nil {
				t.Fatal(err)
			}
			var mismatch, partial map[string]string
			for _, a := range adminTasks(t, e) {
				switch a.Key {
				case "admin.amount_mismatch":
					mismatch = a.Vars
				case "admin.partial_refund":
					partial = a.Vars
				}
			}
			if mismatch["want"] != tc.want || mismatch["got"] != tc.gotS {
				t.Errorf("неверная сумма: want %q got %q, ждали %q и %q", mismatch["want"], mismatch["got"], tc.want, tc.gotS)
			}
			if partial["amount"] != tc.out {
				t.Errorf("частичный возврат: amount %q, ждали %q", partial["amount"], tc.out)
			}
		})
	}
}

// Касса не подтвердила сумму оплаты (сумма -1): тревога говорит об этом и называет ожидаемую сумму, полученной нет.
func TestAlertAmountUnconfirmed(t *testing.T) {
	e := newPayEnv(t)
	ctx := context.Background()
	p, _, err := e.c.CreatePayment(ctx, e.user.ID, "fake", 30000)
	if err != nil {
		t.Fatal(err)
	}
	ev := core.GatewayEvent{ExternalID: p.ExternalID, ExtAmount: -1, Status: core.PayPaid}
	if err := e.c.Credit(ctx, "fake", ev); !errors.Is(err, core.ErrAmountMismatch) {
		t.Fatalf("ждали ErrAmountMismatch, получили %v", err)
	}
	var got []core.AdminTask
	for _, a := range adminTasks(t, e.env) {
		if strings.HasPrefix(a.Key, "admin.amount_") {
			got = append(got, a)
		}
	}
	if len(got) != 1 || got[0].Key != "admin.amount_unconfirmed" || got[0].Vars["want"] != "30000" || got[0].Vars["got"] != "" {
		t.Fatalf("тревога о сумме: %+v", got)
	}
}

// Касса, которая сообщает валюту оплаты, зачисляется, только если это валюта счёта (регистр кода не важен):
// суммы в разных валютах не сравнить. В тревоге о сумме пришедшая сумма идёт в валюте оплаты.
func TestCreditInvoiceCurrency(t *testing.T) {
	e := newEnv(t)
	if err := e.cfg.Set("fake.enabled", "true"); err != nil {
		t.Fatal(err)
	}
	e.c = core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner,
		Gateways: []core.Gateway{&curFake{Fake: gatewaytest.Fake{Secret: "s"}, cur: "USD", ext: 316}}})
	ctx := context.Background()
	p, _, err := e.c.CreatePayment(ctx, e.user.ID, "fake", 30000)
	if err != nil {
		t.Fatal(err)
	}
	ev := core.GatewayEvent{ExternalID: p.ExternalID, ExtAmount: 316, ExtCurrency: "EUR", Status: core.PayPaid}
	if err := e.c.Credit(ctx, "fake", ev); !errors.Is(err, core.ErrAmountMismatch) {
		t.Fatalf("оплата в другой валюте: ждали ErrAmountMismatch, получили %v", err)
	}
	got := ""
	for _, a := range adminTasks(t, e) {
		if a.Key == "admin.amount_mismatch" {
			got = a.Vars["got"]
		}
	}
	if got != "3,16 EUR" || e.balance(t) != 0 {
		t.Fatalf("оплата в другой валюте: в тревоге %q, баланс %d", got, e.balance(t))
	}
	ev.ExtCurrency = "usd"
	if err := e.c.Credit(ctx, "fake", ev); err != nil || e.balance(t) != 30000 {
		t.Fatalf("оплата в валюте счёта: %v, баланс %d", err, e.balance(t))
	}
}
