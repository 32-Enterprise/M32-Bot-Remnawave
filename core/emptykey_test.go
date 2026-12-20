package core_test

import (
	"context"
	"errors"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Пустой ключ повтора не проходит нигде, где ключ держит повтор: снаружи ErrInvalid до всякого действия,
// внутри ядра ErrInternal и откат. Деньги, подписка и журнал не меняются.
func TestEmptyKeyRefused(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	e.topup(t, 10000)
	if _, err := e.c.Buy(ctx, e.user.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	before := e.st.Fingerprint()
	admin := core.AsActor(owner)
	for name, call := range map[string]func() error{
		"BuyOrRemember":   func() error { return errOf(e.c.BuyOrRemember(ctx, e.user.ID, tr.ID, 30, 100, "")) },
		"BuyTrafficOnce":  func() error { return err2(e.c.BuyTrafficOnce(ctx, e.user.ID, 10, 15000, "")) },
		"BuyDeviceOnce":   func() error { return err2(e.c.BuyDeviceOnce(ctx, e.user.ID, 100, "")) },
		"CancelPlanOnce":  func() error { return errOf(e.c.CancelPlanOnce(ctx, e.user.ID, "")) },
		"BuyGift":         func() error { return errOf(e.c.BuyGift(ctx, e.user.ID, tr.ID, 30, periodPrice(tr, 30), "")) },
		"BuyTrial":        func() error { return errOf(e.c.BuyTrial(ctx, e.user.ID, tr.ID, 30, 100, "")) },
		"AdminAdjustOnce": func() error { return err2(e.c.AdminAdjustOnce(ctx, admin, e.user.ID, 500, "тест", "")) },
		"GrantDaysOnce":   func() error { return err2(e.c.GrantDaysOnce(ctx, admin, e.user.ID, 5, "")) },
	} {
		if err := call(); !errors.Is(err, core.ErrInvalid) {
			t.Errorf("%s с пустым ключом: ждали ErrInvalid, получили %v", name, err)
		}
	}
	if after := e.st.Fingerprint(); after != before {
		t.Fatalf("пустой ключ поменял состояние:\n%s", firstDiff(before, after))
	}
	err := e.st.Tx(ctx, func(tx core.Tx) error { return core.Seen(tx, e.user.ID, "buy", "") })
	if !errors.Is(err, core.ErrInternal) {
		t.Fatalf("seen с пустым ключом: %v", err)
	}
	err = e.st.Tx(ctx, func(tx core.Tx) error { return core.Claim(tx, e.user.ID, "buy", "", e.clock.Now()) })
	if !errors.Is(err, core.ErrInternal) {
		t.Fatalf("claim с пустым ключом: %v", err)
	}
}
