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

	if _, err := e.c.SetSetting(ctx, core.AsActor(owner), "trial.squads", trialSquad+", "+otherSquad); err != nil {
		t.Fatal(err)
	}
	if !e.c.TrialOpen(u, false) {
		t.Fatal("со сквадами пробный не предложен")
	}
	if _, err := e.c.Trial(ctx, e.user.ID); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	if pu, ok := e.panel.User("u1001"); !ok || len(pu.Squads) != 2 || pu.Squads[0] != trialSquad || pu.Squads[1] != otherSquad {
		t.Fatalf("в панели: %+v", pu)
	}
}

// Сквады пробного и мягкого доступа сохраняются только списком UUID: с именем сквада панель не заводит абонента,
// и пробный остался бы без ссылки. Отказ не меняет прежнее значение.
func TestSquadSettingsMustBeUUID(t *testing.T) {
	ctx := context.Background()
	for _, key := range []string{"trial.squads", "grace.squads"} {
		t.Run(key, func(t *testing.T) {
			e := newEnv(t)
			if _, err := e.c.SetSetting(ctx, core.AsActor(owner), key, trialSquad+", "+otherSquad); err != nil {
				t.Fatalf("два UUID через запятую: %v", err)
			}
			for _, bad := range []string{"Germany", trialSquad + ";" + otherSquad, trialSquad + " " + otherSquad} {
				if _, err := e.c.SetSetting(ctx, core.AsActor(owner), key, bad); !errors.Is(err, core.ErrBadSetting) {
					t.Errorf("%q: %v, ждали ErrBadSetting", bad, err)
				}
				if _, err := e.c.SetSettings(ctx, core.AsActor(owner), map[string]string{key: bad}); err == nil {
					t.Errorf("%q сохранилось вместе с другими", bad)
				}
			}
			if got := e.cfg.String(key); got != trialSquad+", "+otherSquad {
				t.Errorf("значение изменилось: %q", got)
			}
		})
	}
}
