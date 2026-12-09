package core_test

import (
	"context"
	"testing"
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
