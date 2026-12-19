package core_test

import (
	"context"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Возврат платежа закрывает незабранные подарки с новых, пока не покроет остаток. Подарок дороже того, что осталось
// покрыть, закрывается целиком, а что сверх остатка, возвращается на баланс строкой возврата подарка, и абонент
// узнаёт сумму: деньги с других платежей не пропадают.
func TestRefundClosedGiftReturnsOverage(t *testing.T) {
	cases := []struct {
		name    string
		pays    []int64 // платежи по порядку, возвращают последний
		gifts   []int64 // цены подарков по порядку покупки
		balance int64   // баланс после возврата
	}{
		{"один подарок дороже остатка", []int64{100000, 10000}, []int64{110000}, 100000},
		{"второй подарок покрывает остаток частично", []int64{10000, 40000}, []int64{30000, 20000}, 10000},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newPayEnv(t)
			ctx := context.Background()
			var p core.Payment
			for _, amount := range tc.pays {
				p = payFake(t, e, amount)
			}
			for i, price := range tc.gifts {
				tr := e.tariff(t, "Подарок "+itoa(i), core.Period{Days: 30, Price: price})
				if _, err := e.c.BuyGift(ctx, e.user.ID, tr.ID, 30, periodPrice(tr, 30), "gift-key-00000000000"+itoa(i)); err != nil {
					t.Fatal(err)
				}
			}
			if e.balance(t) != 0 {
				t.Fatalf("до возврата баланс %d", e.balance(t))
			}
			if err := e.c.Credit(ctx, "fake", refundEvent(p)); err != nil {
				t.Fatal(err)
			}
			gifts, err := e.c.MyGifts(ctx, e.user.ID)
			if err != nil {
				t.Fatal(err)
			}
			for _, g := range gifts {
				if s := g.Status(e.clock.Now()); s != "refunded" {
					t.Fatalf("подарок за %d: %s", g.Price, s)
				}
			}
			if b := e.balance(t); b != tc.balance {
				t.Fatalf("баланс %d, ждали %d", b, tc.balance)
			}
			if back := ledgerSum(e.st, e.user.ID, core.RefGiftRefund); back != tc.balance {
				t.Fatalf("строкой возврата подарка вернулось %d, ждали %d", back, tc.balance)
			}
			if err := moneyOK(t, e.st); err != nil {
				t.Fatal(err)
			}
			told := 0
			for _, n := range notifyTasks(t, e.env) {
				if n.Key == "notify.gift_closed_rest" && n.Vars["amount"] == itoa(int(tc.balance)) {
					told++
				}
			}
			if told != 1 {
				t.Fatalf("о сумме на балансе сообщений %d: %+v", told, notifyTasks(t, e.env))
			}
		})
	}
}
