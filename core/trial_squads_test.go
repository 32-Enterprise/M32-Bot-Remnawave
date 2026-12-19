package core_test

import (
	"context"
	"errors"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Сквады пробного не выбраны (так стоит по умолчанию): пробный не предлагается и не выдаётся, ни обычный, ни
// платный, абонент не попадает в панель без серверов, деньги не списываются. Пустые сквады сохраняются: владелец
// заполняет настройки в любом порядке. Сквады выбраны: пробный выдаётся с ними.
func TestTrialNeedsSquads(t *testing.T) {
	ctx := context.Background()
	e := newTrialEnv(t, "both")
	if _, err := e.c.SetSetting(ctx, core.AsActor(owner), "trial.squads", ""); err != nil {
		t.Fatalf("пустые сквады не сохранились: %v", err)
	}
	e.topup(t, trialPrice)
	u, _ := e.st.User(ctx, e.user.ID)
	if e.c.TrialOpen(u, false) {
		t.Fatal("пробный без сквадов предложен")
	}
	if _, err := e.c.Trial(ctx, e.user.ID); !errors.Is(err, core.ErrTrialNoSquad) {
		t.Fatalf("пробный без сквадов: %v", err)
	}
	if _, err := e.buyTrial(t, "trial-squads-00001"); !errors.Is(err, core.ErrTrialNoSquad) {
		t.Fatalf("платный пробный без сквадов: %v", err)
	}
	if err := e.cfg.Set("trial.auto", "true"); err != nil {
		t.Fatal(err)
	}
	if _, started, err := e.c.AutoTrial(ctx, u); err != nil || started {
		t.Fatalf("пробный при входе без сквадов: %v %v", started, err)
	}
	e.process(t)
	if _, err := e.c.Sub(ctx, e.user.ID); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("подписка без сквадов: %v", err)
	}
	if _, ok := e.panel.User("u1001"); ok || e.balance(t) != trialPrice {
		t.Fatalf("абонент в панели %v, баланс %d", ok, e.balance(t))
	}

	if _, err := e.c.SetSetting(ctx, core.AsActor(owner), "trial.squads", "sq-a, sq-b"); err != nil {
		t.Fatal(err)
	}
	if !e.c.TrialOpen(u, false) {
		t.Fatal("со сквадами пробный не предложен")
	}
	if _, err := e.c.Trial(ctx, e.user.ID); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	if pu, ok := e.panel.User("u1001"); !ok || len(pu.Squads) != 2 || pu.Squads[0] != "sq-a" {
		t.Fatalf("в панели: %+v", pu)
	}
}
