package core_test

import (
	"context"
	"errors"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// userEntries это все действия абонента: каждое идёт через asUser.
func userEntries(c *core.Core, userID, tariffID int64) map[string]func(ctx context.Context) error {
	k := "0123456789abcdef-user"
	return map[string]func(ctx context.Context) error{
		"BuyOrRemember":  func(ctx context.Context) error { return errOf(c.BuyOrRemember(ctx, userID, tariffID, 30, 100, k)) },
		"BuyTrafficOnce": func(ctx context.Context) error { return err2(c.BuyTrafficOnce(ctx, userID, 10, 15000, k)) },
		"BuyDeviceOnce":  func(ctx context.Context) error { return err2(c.BuyDeviceOnce(ctx, userID, 100, k)) },
		"CancelPlanOnce": func(ctx context.Context) error { return errOf(c.CancelPlanOnce(ctx, userID, k)) },
		"BuyGift":        func(ctx context.Context) error { return errOf(c.BuyGift(ctx, userID, tariffID, 30, 100, k)) },
		"BuyTrial":       func(ctx context.Context) error { return errOf(c.BuyTrial(ctx, userID, tariffID, 30, 100, k)) },
		"Trial":          func(ctx context.Context) error { return errOf(c.Trial(ctx, userID)) },
		"ApplyPromo":     func(ctx context.Context) error { return errOf(c.ApplyPromo(ctx, userID, "SPRING26")) },
		"ClaimGift":      func(ctx context.Context) error { return errOf(c.ClaimGift(ctx, userID, "abcdefabcdefabcdefabcdefab")) },
		"CreatePayment":  func(ctx context.Context) error { return err2(c.CreatePayment(ctx, userID, "manual", 30000)) },
		"ConfirmConsent": func(ctx context.Context) error { return errOf(c.ConfirmConsent(ctx, userID, tariffID, 100)) },
		"RememberBuy":    func(ctx context.Context) error { return c.RememberBuy(ctx, userID, tariffID, 30, 100) },
		"SetAutoRenew":   func(ctx context.Context) error { return c.SetAutoRenew(ctx, userID, true) },
		"DeleteDevice":   func(ctx context.Context) error { return c.DeleteDevice(ctx, userID, "hw-1") },
		"ResetDevices":   func(ctx context.Context) error { return c.ResetDevices(ctx, userID) },
		"RevokeLink":     func(ctx context.Context) error { return errOf(c.RevokeLink(ctx, userID)) },
		"RenameDevice":   func(ctx context.Context) error { return c.RenameDevice(ctx, userID, "hw-1", "телефон") },
	}
}

// Во время техработ каждое действие абонента получает ErrMaintenance и ничего не меняет; несуществующий абонент
// получает ErrNotFound. Проверку делает asUser на входе каждого действия.
func TestUserEntriesGuarded(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	if err := e.cfg.Set("gifts.enabled", "true"); err != nil {
		t.Fatal(err)
	}
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	e.topup(t, 10000)
	if err := e.cfg.Set("maintenance.on", "true"); err != nil {
		t.Fatal(err)
	}
	before := e.st.Fingerprint()
	for name, call := range userEntries(e.c, e.user.ID, tr.ID) {
		if err := call(ctx); !errors.Is(err, core.ErrMaintenance) {
			t.Errorf("%s во время техработ: %v", name, err)
		}
	}
	if after := e.st.Fingerprint(); after != before {
		t.Fatalf("действие во время техработ поменяло состояние:\n%s", firstDiff(before, after))
	}
	if err := e.cfg.Set("maintenance.on", "false"); err != nil {
		t.Fatal(err)
	}
	for name, call := range userEntries(e.c, 987654, tr.ID) {
		if err := call(ctx); !errors.Is(err, core.ErrNotFound) {
			t.Errorf("%s несуществующего абонента: %v", name, err)
		}
	}
}
