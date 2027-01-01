package core_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Абонент видит лимиты пробного из настроек. trial.traffic_hidden прячет лимит трафика: абоненту «без лимита»,
// а в панели остаётся trial.traffic_gb, чтобы пробный не выкачивали.
func TestTrialShown(t *testing.T) {
	cases := []struct {
		name    string
		hidden  string
		traffic int64 // что видит абонент
	}{
		{"лимит виден", "false", 30 << 30},
		{"лимит скрыт", "true", 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newEnv(t)
			for k, v := range map[string]string{"trial.traffic_gb": "30", "trial.devices": "2", "trial.traffic_hidden": c.hidden} {
				if err := e.cfg.Set(k, v); err != nil {
					t.Fatal(err)
				}
			}
			if traffic, devices := e.c.TrialShown(); traffic != c.traffic || devices != 2 {
				t.Fatalf("абонент видит %d байт и %d устройств, ждали %d и 2", traffic, devices, c.traffic)
			}
			if _, err := e.c.Trial(context.Background(), e.user.ID); err != nil {
				t.Fatal(err)
			}
			e.process(t)
			if pu, _ := e.panel.User("u1001"); pu.TrafficBytes != 30<<30 {
				t.Fatalf("лимит в панели %d, ждали 30 ГБ", pu.TrafficBytes)
			}
		})
	}
}

// Лимиты пробного и мягкого доступа уходят в панель, а панель не заводит абонента с отрицательным лимитом. Правка
// с отрицательным числом отклоняется понятной ошибкой и не сохраняется, 0 у пробного это «без лимита».
func TestTrialLimitsRejectNegative(t *testing.T) {
	ctx := context.Background()
	for _, key := range []string{"trial.devices", "trial.traffic_gb", "grace.traffic_gb"} {
		t.Run(key, func(t *testing.T) {
			e := newEnv(t)
			before := e.cfg.Int(key)
			_, err := e.c.SetSetting(ctx, core.AsActor(owner), key, "-1")
			var d interface{ Detail() string }
			if !errors.Is(err, core.ErrBadSetting) || !errors.As(err, &d) || !strings.Contains(d.Detail(), "от ") {
				t.Fatalf("отрицательное число: %v", err)
			}
			if e.cfg.Int(key) != before {
				t.Fatalf("значение изменилось: %d, было %d", e.cfg.Int(key), before)
			}
		})
	}
	e := newEnv(t)
	if _, err := e.c.SetSettings(ctx, core.AsActor(owner), map[string]string{"trial.devices": "0", "trial.traffic_gb": "0"}); err != nil {
		t.Fatalf("без лимита: %v", err)
	}
}
