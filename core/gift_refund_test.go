package core_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

func TestRefundDueGifts(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
	e.topup(t, 30000)
	code := giftFor(t, e, tr, 30, giftKey)
	if n, err := e.c.RefundDueGifts(ctx); n != 0 || err != nil {
		t.Fatalf("до срока: %d %v", n, err)
	}
	e.clock.Add(29 * 24 * time.Hour)
	if n, _ := e.c.RefundDueGifts(ctx); n != 0 || e.balance(t) != 5000 {
		t.Fatalf("за день до срока вернулось %d, баланс %d", n, e.balance(t))
	}
	e.clock.Add(25 * time.Hour) // прошло 30 дней и час
	e.st.DropTasks()
	n, err := e.c.RefundDueGifts(ctx)
	if n != 1 || err != nil || e.balance(t) != 30000 {
		t.Fatalf("после срока: вернулось %d (%v), баланс %d", n, err, e.balance(t))
	}
	hist, _ := e.c.History(ctx, e.user.ID, 10)
	if hist[0].Amount != 25000 || hist[0].Reason != core.ReasonRefund || hist[0].RefType != "gift_refund" {
		t.Fatalf("строка возврата: %+v", hist[0])
	}
	e.process(t)
	var told bool
	for _, n := range e.notes.ToUsers {
		told = told || n.UserID == e.user.ID && n.Key == "notify.gift_refunded" && n.Vars["amount"] == "25000"
	}
	if !told {
		t.Errorf("покупатель не узнал о возврате: %+v", e.notes.ToUsers)
	}
	// Повторный прогон ничего не возвращает, ссылка мертва.
	if n, _ := e.c.RefundDueGifts(ctx); n != 0 || e.balance(t) != 30000 {
		t.Fatalf("второй прогон: %d, баланс %d", n, e.balance(t))
	}
	if _, err := e.c.ClaimGift(ctx, newEnvUser(t, e, 2002), code); !errors.Is(err, core.ErrGiftGone) {
		t.Fatalf("возвращённый подарок получен: %v", err)
	}
	gifts, _ := e.c.MyGifts(ctx, e.user.ID)
	if gifts[0].Status(e.clock.Now()) != "refunded" {
		t.Errorf("статус: %s", gifts[0].Status(e.clock.Now()))
	}
}

func TestRefundSkipsClaimedGift(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
	e.topup(t, 30000)
	code := giftFor(t, e, tr, 30, giftKey)
	if _, err := e.c.ClaimGift(ctx, newEnvUser(t, e, 2002), code); err != nil {
		t.Fatal(err)
	}
	e.clock.Add(40 * 24 * time.Hour)
	if n, _ := e.c.RefundDueGifts(ctx); n != 0 || e.balance(t) != 5000 {
		t.Fatalf("полученный подарок вернулся деньгами: %d, баланс %d", n, e.balance(t))
	}
}

// Бонус пригласившему за незабранный подарок не платится ни при покупке, ни при возврате.
func TestRefundGiftNoReferralBonus(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 15000})
	buyer, _ := e.c.RegisterRef(ctx, 2002, "petr", "ru", e.user.RefCode)
	e.pay(t, buyer.ID, 30000)
	if _, err := e.c.BuyGift(ctx, buyer.ID, tr.ID, 30, periodPrice(tr, 30), giftKey); err != nil {
		t.Fatal(err)
	}
	e.clock.Add(31 * 24 * time.Hour)
	if n, _ := e.c.RefundDueGifts(ctx); n != 1 {
		t.Fatalf("вернулось %d", n)
	}
	if b := balance(t, e.st, e.user.ID); b != 0 {
		t.Fatalf("бонус за незабранный подарок: %d", b)
	}
	if b := balance(t, e.st, buyer.ID); b != 30000 {
		t.Fatalf("покупатель получил %d вместо полной суммы", b)
	}
}
