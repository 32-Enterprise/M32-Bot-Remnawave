package core_test

import (
	"context"
	"errors"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Скрытие первой настройки и отметку проверки бота ставит только первая настройка: общий путь настроек (одна
// настройка, сброс, несколько сразу) отказывает ErrSetupElsewhere и ничего не пишет.
func TestSetupSettingsElsewhere(t *testing.T) {
	ctx := context.Background()
	as := core.AsActor(owner)
	cases := []struct {
		name string
		call func(c *core.Core) error
	}{
		{"скрыть", func(c *core.Core) error { return errOf(c.SetSetting(ctx, as, "setup.done", "true")) }},
		{"отметить проверку", func(c *core.Core) error { return errOf(c.SetSetting(ctx, as, "setup.checked_at", "1767268800")) }},
		{"сбросить отметку", func(c *core.Core) error { return errOf(c.ResetSetting(ctx, as, "setup.checked_at")) }},
		{"вместе с другой настройкой", func(c *core.Core) error {
			return errOf(c.SetSettings(ctx, as, map[string]string{"setup.done": "true", "trial.days": "5"}))
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t)
			if err := tc.call(e.c); !errors.Is(err, core.ErrSetupElsewhere) {
				t.Fatalf("ждали ErrSetupElsewhere, получили %v", err)
			}
			for _, key := range []string{"setup.done", "setup.checked_at", "trial.days"} {
				if v, ok := e.st.StoredSetting(key); ok {
					t.Errorf("%s записана: %q", key, v)
				}
			}
			if e.cfg.Bool("setup.done") || e.cfg.Int("setup.checked_at") != 0 || e.cfg.Int("trial.days") != 3 {
				t.Error("отказ поменял настройки в памяти")
			}
		})
	}
}
