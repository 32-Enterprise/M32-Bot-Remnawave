package core_test

import (
	"context"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Возврат пришёл раньше оплаты: платёж запоминается возвращённым, поздняя оплата не зачисляется,
// а админы один раз получают просьбу проверить платёж. Возврат после настоящей оплаты такой тревоги не даёт.
func TestRefundBeforePaid(t *testing.T) {
	cases := []struct {
		name      string
		paidFirst bool
		wantAlert int
	}{
		{"возврат раньше оплаты", false, 1},
		{"возврат после оплаты", true, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newPayEnv(t)
			ctx := context.Background()
			p, _, err := e.c.CreatePayment(ctx, e.user.ID, "fake", 30000)
			if err != nil {
				t.Fatal(err)
			}
			paid := core.GatewayEvent{ExternalID: p.ExternalID, ExtAmount: 30000, Status: core.PayPaid}
			refund := core.GatewayEvent{ExternalID: p.ExternalID, ExtAmount: 30000, Status: core.PayRefunded}
			steps := []core.GatewayEvent{refund, paid, paid}
			if tc.paidFirst {
				steps = []core.GatewayEvent{paid, refund, paid, paid}
			}
			for _, ev := range steps {
				if err := e.c.Credit(ctx, "fake", ev); err != nil {
					t.Fatalf("%s: %v", ev.Status, err)
				}
			}
			e.process(t)
			if got := e.st.Payment(p.ID).Status; got != core.PayRefunded {
				t.Fatalf("статус %s, ждали refunded", got)
			}
			if b := e.balance(t); b != 0 {
				t.Fatalf("после возврата на балансе %d", b)
			}
			n := 0
			for _, a := range e.notes.ToAdmins {
				if a.Key == "admin.paid_after_refund" {
					n++
				}
			}
			if n != tc.wantAlert {
				t.Fatalf("тревог об оплате после возврата %d, ждали %d", n, tc.wantAlert)
			}
		})
	}
}
