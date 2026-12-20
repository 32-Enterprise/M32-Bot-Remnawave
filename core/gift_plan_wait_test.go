package core_test

import (
	"context"
	"errors"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Пока ждёт подаренная смена тарифа, покупка и подарок другого тарифа получают отказ со своим кодом: текст называет
// подарок и день, когда он включится, совета отменить смену в нём нет, отменить её нельзя. Это тоже отказ «смена
// тарифа уже ждёт». Своя ждущая смена по-прежнему отказывает ErrPlanQueued с советом её отменить.
func TestGiftPlanWaitTellsWhen(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	month := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	pro := e.tariff(t, "Про", core.Period{Days: 30, Price: 300})
	maxi := e.tariff(t, "Макс", core.Period{Days: 30, Price: 500})
	e.topup(t, 10000)
	friend := newEnvUser(t, e, 2002)
	e.st.SetUser(core.User{ID: friend, TgID: 2002, Lang: "ru", RefCode: "FRIENDREF", Balance: 1000, CreatedAt: t0})
	sub, err := e.c.Buy(ctx, friend, month.ID, 30)
	if err != nil {
		t.Fatal(err)
	}
	if out, err := e.c.ClaimGift(ctx, friend, giftFor(t, e, pro, 30, giftKey)); err != nil || !out.Queued {
		t.Fatalf("подарок не встал сменой: %+v %v", out, err)
	}
	second := giftFor(t, e, maxi, 30, "gift-key-0000000002")
	for name, do := range map[string]func() error{
		"подарок другого тарифа": func() error { _, err := e.c.ClaimGift(ctx, friend, second); return err },
		"продление":              func() error { _, err := e.c.Buy(ctx, friend, month.ID, 30); return err },
		"другой тариф":           func() error { _, err := e.c.Buy(ctx, friend, maxi.ID, 30); return err },
		"расчёт цены":            func() error { _, err := e.c.Quote(ctx, friend, month.ID, 30); return err },
	} {
		err := do()
		var ce *core.Error
		var tv interface{ TextVars() map[string]string }
		if !errors.As(err, &ce) || ce.Key != "err.gift_plan_wait" || !errors.Is(err, core.ErrPlanQueued) || !errors.As(err, &tv) {
			t.Errorf("%s: отказ %v", name, err)
			continue
		}
		if v := tv.TextVars(); v["tariff"] != "Про" || v["date"] != sub.ExpiresAt.Format("02.01.2006") {
			t.Errorf("%s: подстановки %v", name, v)
		}
	}
	if b := balance(t, e.st, friend); b != 900 {
		t.Fatalf("отказ двинул деньги: баланс %d", b)
	}

	own := newEnvUser(t, e, 2003)
	e.st.SetUser(core.User{ID: own, TgID: 2003, Lang: "ru", RefCode: "OWNREF", Balance: 1000, CreatedAt: t0})
	if _, err := e.c.Buy(ctx, own, month.ID, 30); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.Buy(ctx, own, pro.ID, 30); err != nil {
		t.Fatal(err)
	}
	_, err = e.c.Buy(ctx, own, maxi.ID, 30)
	var ce *core.Error
	if !errors.As(err, &ce) || ce != core.ErrPlanQueued {
		t.Fatalf("своя ждущая смена: %v", err)
	}
}
