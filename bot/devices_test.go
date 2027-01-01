package bot

import (
	"context"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Экран «Устройства» у пробного и платного пробного показывает лимит пробного, как экран подписки.
func TestDevicesTrialLimit(t *testing.T) {
	for _, mode := range []string{"free", "paid"} {
		t.Run(mode, func(t *testing.T) {
			ctx := context.Background()
			e := newEnv(t)
			e.set(t, "trial.devices", "2")
			u := e.start(t)
			if mode == "free" {
				if _, err := e.c.Trial(ctx, u.ID); err != nil {
					t.Fatal(err)
				}
			} else {
				e.set(t, "trial.mode", "paid", "trial.price", "1000", "trial.paid_days", "3")
				tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
				e.topup(t, u.ID, 1000)
				if _, err := e.c.BuyTrial(ctx, u.ID, tr.ID, 30, 1000, "trial-key-000000001"); err != nil {
					t.Fatal(err)
				}
			}
			e.sync(t)
			sub, _ := e.c.Sub(ctx, u.ID)
			e.panel.AddFullDevice(sub.PanelUUID, core.PanelDevice{HWID: "h1", Platform: "iOS", Model: "iPhone"})
			e.press(t, userTg, 5, "dev")
			if mode == "free" {
				golden(t, "devices_trial", e.api.take())
				return
			}
			if got := render(e.api.take()); !strings.Contains(got, "Устройства: 1 из 2") {
				t.Fatalf("платный пробный: %s", got)
			}
		})
	}
}
