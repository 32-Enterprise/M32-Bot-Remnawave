package core_test

import (
	"context"
	"errors"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Покупка сверяет в транзакции цену, которую видел абонент: цена изменилась между экраном и нажатием,
// ничего не списано и выбор не запомнен. Повтор того же нажатия с верной ценой покупает один раз.
func TestBuyExpectedPrice(t *testing.T) {
	cases := []struct {
		name    string
		price   int64
		balance int64
		wantErr error
	}{
		{"цена та же", 100, 1000, nil},
		{"цена выросла", 90, 1000, core.ErrPriceChanged},
		{"цена упала", 110, 1000, core.ErrPriceChanged},
		{"денег мало и цена другая", 90, 50, core.ErrPriceChanged},
		{"цены нет", 0, 1000, core.ErrInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t)
			ctx := context.Background()
			tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
			e.topup(t, tc.balance)
			for range 2 {
				_, err := e.c.BuyOrRemember(ctx, e.user.ID, tr.ID, 30, tc.price, keyA)
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("покупка: %v, ждали %v", err, tc.wantErr)
				}
			}
			want := tc.balance
			if tc.wantErr == nil {
				want -= 100
			}
			if b := e.balance(t); b != want {
				t.Fatalf("баланс %d, ждали %d", b, want)
			}
			if tc.wantErr != nil {
				if _, err := e.st.SubByUser(ctx, e.user.ID); !errors.Is(err, core.ErrNotFound) {
					t.Fatalf("подписка появилась: %v", err)
				}
				e.pay(t, e.user.ID, 1000)
				if _, err := e.st.SubByUser(ctx, e.user.ID); !errors.Is(err, core.ErrNotFound) {
					t.Fatal("выбор с чужой ценой запомнился и купился после пополнения")
				}
			}
		})
	}
}

// Платный пробный тоже сверяет цену, которую видел абонент.
func TestPaidTrialExpectedPrice(t *testing.T) {
	e := newTrialEnv(t, "paid")
	e.topup(t, 5000)
	ctx := context.Background()
	if _, err := e.c.BuyTrial(ctx, e.user.ID, e.plan.ID, 30, trialPrice-1, "trial-key-000000001"); !errors.Is(err, core.ErrPriceChanged) {
		t.Fatalf("другая цена: %v", err)
	}
	if b := e.balance(t); b != 5000 {
		t.Fatalf("списано при другой цене: %d", b)
	}
	for range 2 {
		if _, err := e.c.BuyTrial(ctx, e.user.ID, e.plan.ID, 30, trialPrice, "trial-key-000000001"); err != nil {
			t.Fatal(err)
		}
	}
	if b := e.balance(t); b != 5000-trialPrice {
		t.Fatalf("баланс %d", b)
	}
}

// Подарок сверяет цену так же, как покупка: владелец поднял цену срока, пока абонент смотрел на экран с прежней,
// ничего не списано и подарка нет. Тот же ключ с новой ценой покупает подарок один раз.
func TestBuyGiftPriceChanged(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 19900})
	e.topup(t, 30000)
	q, err := e.c.GiftQuote(ctx, e.user.ID, tr.ID, 30)
	if err != nil {
		t.Fatal(err)
	}
	tr.Periods = []core.Period{{Days: 30, Price: 25000}}
	if _, err := e.c.SaveTariff(ctx, core.AsActor(owner), tr); err != nil {
		t.Fatal(err)
	}
	for _, seen := range []int64{q.Price, 0} {
		want := core.ErrPriceChanged
		if seen == 0 {
			want = core.ErrInvalid
		}
		if _, err := e.c.BuyGift(ctx, e.user.ID, tr.ID, 30, seen, giftKey); !errors.Is(err, want) {
			t.Fatalf("цена %d: ждали %v, получили %v", seen, want, err)
		}
	}
	if gifts, _ := e.c.MyGifts(ctx, e.user.ID); e.balance(t) != 30000 || len(gifts) != 0 {
		t.Fatalf("списано по старой цене: баланс %d, подарков %d", e.balance(t), len(gifts))
	}
	out, err := e.c.BuyGift(ctx, e.user.ID, tr.ID, 30, 25000, giftKey)
	if err != nil || out.Code == "" || e.balance(t) != 5000 {
		t.Fatalf("покупка по новой цене: %+v %v, баланс %d", out, err, e.balance(t))
	}
	if err := moneyOK(t, e.st); err != nil {
		t.Fatal(err)
	}
}
