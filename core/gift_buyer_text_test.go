package core_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Покупатель жмёт «Показать ссылку» или «Вернуть деньги» у подарка, который уже не ждёт получателя, и узнаёт, что
// стало с подарком и его деньгами. Срок вышел или подарок отменён им самим: цена уже на балансе. Подарок закрыл
// возврат платежа: так и сказано. Деньги ответ не двигает.
func TestGiftButtonsAfterRefundBuyerText(t *testing.T) {
	ctx := context.Background()
	t.Run("срок вышел, деньги вернулись", func(t *testing.T) {
		e := newEnv(t)
		id := buyTestGift(t, e)
		e.clock.Add(31 * 24 * time.Hour)
		if _, err := e.c.RefundDueGifts(ctx); err != nil {
			t.Fatal(err)
		}
		buyerSees(t, e, id, "err.gift_back")
	})
	t.Run("покупатель отменил сам", func(t *testing.T) {
		e := newEnv(t)
		id := buyTestGift(t, e)
		if _, err := e.c.CancelGift(ctx, e.user.ID, id); err != nil {
			t.Fatal(err)
		}
		buyerSees(t, e, id, "err.gift_back")
	})
	t.Run("платёж за подарок вернули", func(t *testing.T) {
		e := newPayEnv(t)
		p := payFake(t, e, 25000)
		tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
		out, err := e.c.BuyGift(ctx, e.user.ID, tr.ID, 30, periodPrice(tr, 30), giftKey)
		if err != nil {
			t.Fatal(err)
		}
		if err := e.c.Credit(ctx, "fake", refundEvent(p)); err != nil {
			t.Fatal(err)
		}
		buyerSees(t, e.env, out.Gift.ID, "err.gift_closed")
	})
}

// buyTestGift покупает с баланса подарок «Месяц» на 30 дней за 250 ₽ и отдаёт его номер.
func buyTestGift(t *testing.T, e *env) int64 {
	t.Helper()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
	e.topup(t, 25000)
	out, err := e.c.BuyGift(context.Background(), e.user.ID, tr.ID, 30, periodPrice(tr, 30), giftKey)
	if err != nil {
		t.Fatal(err)
	}
	return out.Gift.ID
}

// buyerSees проверяет, что обе кнопки подарка отвечают покупателю ошибкой с текстом key и баланс не меняют.
func buyerSees(t *testing.T, e *env, giftID int64, key string) {
	t.Helper()
	ctx := context.Background()
	before := e.balance(t)
	_, _, showErr := e.c.GiftCode(ctx, e.user.ID, giftID)
	_, backErr := e.c.CancelGift(ctx, e.user.ID, giftID)
	for name, err := range map[string]error{"показать ссылку": showErr, "вернуть деньги": backErr} {
		var ce *core.Error
		if !errors.As(err, &ce) || ce.Key != key {
			t.Errorf("%s: %v, ждали текст %s", name, err, key)
		}
	}
	if b := e.balance(t); b != before {
		t.Errorf("баланс %d, был %d", b, before)
	}
}
