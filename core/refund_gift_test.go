package core_test

import (
	"context"
	"testing"
	"time"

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

// Возврат платежа, который баланс не покрыл, срезает столько дней, сколько купил этот платёж: по цене и сроку своей
// покупки, а не подарка друга, забранного позже. Подаренные дни остаются, а подарок, который начал новый срок после
// конца своего, возврат не трогает.
func TestRefundAfterGiftCutsOwnRate(t *testing.T) {
	cases := []struct {
		name     string
		ownDays  int // своя покупка на деньги платежа, который вернут
		giftDays int // подарок друга того же тарифа
		claimDay int // в какой день забран подарок, возврат на следующий
		want     int // срок после возврата, дней от t0
	}{
		{"свой год, подарок на месяц", 365, 30, 10, 30},
		{"свой месяц, подарок на год", 30, 365, 10, 365},
		{"подарок после конца своего срока", 30, 30, 31, 61},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newPayEnv(t)
			ctx := context.Background()
			month := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 30000}, core.Period{Days: 365, Price: 300000})
			p := payFake(t, e, periodPrice(month, tc.ownDays))
			if _, err := e.c.Buy(ctx, e.user.ID, month.ID, tc.ownDays); err != nil {
				t.Fatal(err)
			}
			e.clock.Add(time.Duration(tc.claimDay) * day)
			if _, err := e.c.ExpireDue(ctx); err != nil {
				t.Fatal(err)
			}
			friend := newEnvUser(t, e.env, 2002)
			price := periodPrice(month, tc.giftDays)
			if _, err := e.c.AdminAdjust(ctx, core.AsActor(owner), friend, price, "тест"); err != nil {
				t.Fatal(err)
			}
			gift, err := e.c.BuyGift(ctx, friend, month.ID, tc.giftDays, price, giftKey)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := e.c.ClaimGift(ctx, e.user.ID, gift.Code); err != nil {
				t.Fatal(err)
			}
			e.clock.Add(day)
			if err := e.c.Credit(ctx, "fake", refundEvent(p)); err != nil {
				t.Fatal(err)
			}
			sub, err := e.c.Sub(ctx, e.user.ID)
			if err != nil {
				t.Fatal(err)
			}
			if want := t0.Add(time.Duration(tc.want) * day); !sub.ExpiresAt.Equal(want) {
				t.Fatalf("срок до %v, ждали %v", sub.ExpiresAt, want)
			}
			if e.balance(t) != 0 || e.balanceOf(t, friend) != 0 {
				t.Fatalf("баланс %d, у дарившего %d", e.balance(t), e.balanceOf(t, friend))
			}
			if err := moneyOK(t, e.st); err != nil {
				t.Fatal(err)
			}
		})
	}
}
