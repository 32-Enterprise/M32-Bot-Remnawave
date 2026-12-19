package core_test

import (
	"context"
	"crypto/sha256"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

const giftKey = "gift-key-0000000001"

func TestBuyGiftEnoughMoney(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
	e.topup(t, 30000)

	out, err := e.c.BuyGift(ctx, e.user.ID, tr.ID, 30, periodPrice(tr, 30), giftKey)
	if err != nil {
		t.Fatal(err)
	}
	if e.balance(t) != 5000 {
		t.Fatalf("баланс %d, ждали 5000", e.balance(t))
	}
	if len(out.Code) != 26 || out.Short != nil || out.Replayed {
		t.Fatalf("итог покупки: %+v", out)
	}
	gifts, err := e.c.MyGifts(ctx, e.user.ID)
	if err != nil || len(gifts) != 1 {
		t.Fatalf("подарки: %+v %v", gifts, err)
	}
	g := gifts[0]
	sum := sha256.Sum256([]byte(out.Code))
	if g.Price != 25000 || g.Days != 30 || g.TariffID != tr.ID || string(g.CodeHash) != string(sum[:]) ||
		!g.ExpiresAt.Equal(t0.Add(30*24*time.Hour)) || g.Status(t0) != "open" {
		t.Fatalf("подарок записан не так: %+v", g)
	}
	// Код в базе нигде не лежит, кроме хэша: ни в записи, ни в истории денег.
	hist, _ := e.c.History(ctx, e.user.ID, 10)
	if len(hist) < 1 || hist[0].Amount != -25000 || hist[0].Reason != core.ReasonBuy || hist[0].RefType != "gift" || hist[0].RefID != g.ID ||
		strings.Contains(hist[0].Comment, out.Code) {
		t.Fatalf("история денег: %+v", hist)
	}
	if _, err := e.c.Sub(ctx, e.user.ID); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("купленный подарок что-то выдал покупателю: %v", err)
	}
}

func TestBuyGiftNotEnoughMoney(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
	e.topup(t, 10000)

	out, err := e.c.BuyGift(ctx, e.user.ID, tr.ID, 30, periodPrice(tr, 30), giftKey)
	if err != nil {
		t.Fatal(err)
	}
	if out.Short == nil || out.Short.Missing != 15000 || out.Short.Price != 25000 || out.Short.Balance != 10000 || out.Code != "" {
		t.Fatalf("недостача: %+v", out)
	}
	if e.balance(t) != 10000 {
		t.Fatalf("баланс изменился: %d", e.balance(t))
	}
	if gifts, _ := e.c.MyGifts(ctx, e.user.ID); len(gifts) != 0 {
		t.Fatalf("подарок записан без денег: %+v", gifts)
	}
	// Пополнили на разницу: тот же ключ покупает.
	e.topup(t, 15000)
	out, err = e.c.BuyGift(ctx, e.user.ID, tr.ID, 30, periodPrice(tr, 30), giftKey)
	if err != nil || out.Code == "" || out.Short != nil || e.balance(t) != 0 {
		t.Fatalf("после пополнения: %+v %v, баланс %d", out, err, e.balance(t))
	}
}

func TestBuyGiftDoubleClick(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
	e.topup(t, 100000)

	first, err := e.c.BuyGift(ctx, e.user.ID, tr.ID, 30, periodPrice(tr, 30), giftKey)
	if err != nil || first.Code == "" {
		t.Fatal(first, err)
	}
	again, err := e.c.BuyGift(ctx, e.user.ID, tr.ID, 30, periodPrice(tr, 30), giftKey)
	if err != nil || !again.Replayed || again.Code != first.Code || again.Gift.ID == 0 {
		t.Fatalf("повтор с тем же ключом: %+v %v", again, err)
	}
	if e.balance(t) != 75000 {
		t.Fatalf("списано дважды: баланс %d", e.balance(t))
	}
	if gifts, _ := e.c.MyGifts(ctx, e.user.ID); len(gifts) != 1 {
		t.Fatalf("подарков %d, ждали 1", len(gifts))
	}
	// Другое нажатие с другим ключом это другой подарок.
	second, err := e.c.BuyGift(ctx, e.user.ID, tr.ID, 30, periodPrice(tr, 30), "gift-key-0000000002")
	if err != nil || second.Code == "" || second.Code == first.Code || e.balance(t) != 50000 {
		t.Fatalf("второй подарок: %+v %v баланс %d", second, err, e.balance(t))
	}
}

func TestBuyGiftRejects(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
	hidden := e.tariff(t, "Старый", core.Period{Days: 30, Price: 100})
	hidden.Active = false
	if _, err := e.c.SaveTariff(ctx, core.AsActor(owner), hidden); err != nil {
		t.Fatal(err)
	}
	e.topup(t, 100000)
	cases := []struct {
		name   string
		tariff int64
		days   int
		key    string
		want   error
	}{
		{"нет такого срока", tr.ID, 31, giftKey, core.ErrNoPeriod},
		{"скрытый тариф", hidden.ID, 30, giftKey, core.ErrTariffHidden},
		{"нет тарифа", 999, 30, giftKey, core.ErrNotFound},
		{"плохой ключ", tr.ID, 30, "короткий", core.ErrInvalid},
	}
	for _, tc := range cases {
		if _, err := e.c.BuyGift(ctx, e.user.ID, tc.tariff, tc.days, 25000, tc.key); !errors.Is(err, tc.want) {
			t.Errorf("%s: ждали %v, получили %v", tc.name, tc.want, err)
		}
	}
	if e.balance(t) != 100000 {
		t.Errorf("отказы списали деньги: %d", e.balance(t))
	}
	if err := e.cfg.Set("gifts.enabled", "false"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.BuyGift(ctx, e.user.ID, tr.ID, 30, periodPrice(tr, 30), giftKey); !errors.Is(err, core.ErrGiftOff) {
		t.Errorf("подарки выключены: %v", err)
	}
}

func TestBuyGiftBanned(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	e.topup(t, 1000)
	if err := e.c.Ban(ctx, core.AsActor(owner), e.user.ID, "тест"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.BuyGift(ctx, e.user.ID, tr.ID, 30, periodPrice(tr, 30), giftKey); !errors.Is(err, core.ErrBanned) {
		t.Fatalf("забаненный купил подарок: %v", err)
	}
}

func TestGiftTTLSetting(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	e.topup(t, 1000)
	if err := e.cfg.Set("gifts.ttl_days", "0"); err == nil {
		t.Error("срок 0 дней прошёл проверку")
	}
	if err := e.cfg.Set("gifts.ttl_days", "7"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.BuyGift(ctx, e.user.ID, tr.ID, 30, periodPrice(tr, 30), giftKey); err != nil {
		t.Fatal(err)
	}
	gifts, _ := e.c.MyGifts(ctx, e.user.ID)
	if len(gifts) != 1 || !gifts[0].ExpiresAt.Equal(t0.Add(7*24*time.Hour)) {
		t.Fatalf("срок подарка: %+v", gifts)
	}
}
