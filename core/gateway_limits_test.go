package core_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Минимум кассы больше её максимума не сохраняется ни одним путём: ни по одной настройке, ни вместе, ни после «Да»,
// если второй предел успел поменяться. Ответ говорит, что не так.
func TestGatewayMinAboveMaxRejected(t *testing.T) {
	ctx := context.Background()
	limits := func(e *cfgEnv) [2]int64 { return [2]int64{e.cfg.Int("fake.min"), e.cfg.Int("fake.max")} }
	rejected := func(t *testing.T, err error) {
		t.Helper()
		var d interface{ Detail() string }
		if !errors.Is(err, core.ErrBadSetting) || !errors.As(err, &d) || !strings.Contains(d.Detail(), "ни одной суммы") {
			t.Fatalf("ждали отказ с пояснением, получили %v", err)
		}
	}
	for _, tc := range []struct{ name, key, value string }{
		{"минимум выше максимума", "fake.min", "100000"},
		{"максимум ниже минимума", "fake.max", "10000"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newCfgEnv(t)
			for k, v := range map[string]string{"fake.min": "20000", "fake.max": "50000"} {
				if err := e.cfg.Set(k, v); err != nil {
					t.Fatal(err)
				}
			}
			tasks := len(e.st.Tasks())
			_, err := e.c.SetSetting(ctx, core.AsActor(owner), tc.key, tc.value)
			rejected(t, err)
			if len(e.st.Tasks()) != tasks || limits(e) != [2]int64{20000, 50000} {
				t.Fatalf("после отказа: пределы %v, задач +%d", limits(e), len(e.st.Tasks())-tasks)
			}
		})
	}

	t.Run("оба предела вместе", func(t *testing.T) {
		e := newCfgEnv(t)
		bad := map[string]string{"fake.min": "100000", "fake.max": "50000"}
		if p, err := e.c.CheckSettings(ctx, core.AsActor(owner), bad); err != nil || len(p) != 2 || p[0].Code != core.ErrBadSetting.Code {
			t.Fatalf("проверка черновика: %+v %v", p, err)
		}
		_, err := e.c.SetSettings(ctx, core.AsActor(owner), bad)
		rejected(t, err)
	})

	t.Run("две заявки по очереди", func(t *testing.T) {
		e := newCfgEnv(t)
		if res, err := e.c.SetSetting(ctx, core.AsActor(owner), "fake.min", "100000"); err != nil || !res.Pending {
			t.Fatalf("минимум без максимума: %+v %v", res, err)
		}
		confirmLast(t, e, true)
		if limits(e) != [2]int64{100000, 0} {
			t.Fatalf("после первого «Да»: %v", limits(e))
		}
		// Вторая заявка создана, пока минимума ещё не было: её проверяет «Да».
		e = newCfgEnv(t)
		res, err := e.c.SetSetting(ctx, core.AsActor(owner), "fake.max", "50000")
		if err != nil || !res.Pending {
			t.Fatalf("максимум без минимума: %+v %v", res, err)
		}
		if err := e.cfg.Set("fake.min", "100000"); err != nil {
			t.Fatal(err)
		}
		rejected(t, e.c.AnswerConfirm(ctx, res.ConfirmID, owner, true))
		if limits(e) != [2]int64{100000, 0} {
			t.Fatalf("после «Да» на устаревшую заявку: %v", limits(e))
		}
	})
}

// Пределы, которые касса может выполнить, сохраняются: равные, один без второго, сброс и ноль «без предела».
func TestGatewayLimitsAllowed(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name, min, max, key, value string
		want                       [2]int64
	}{
		{"равны", "0", "50000", "fake.min", "50000", [2]int64{50000, 50000}},
		{"минимум при максимуме 0", "0", "0", "fake.min", "100000", [2]int64{100000, 0}},
		{"максимум снят", "20000", "50000", "fake.max", "0", [2]int64{20000, 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newCfgEnv(t)
			for k, v := range map[string]string{"fake.min": tc.min, "fake.max": tc.max} {
				if err := e.cfg.Set(k, v); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := e.c.SetSetting(ctx, core.AsActor(owner), tc.key, tc.value); err != nil {
				t.Fatal(err)
			}
			confirmLast(t, e, true)
			if got := [2]int64{e.cfg.Int("fake.min"), e.cfg.Int("fake.max")}; got != tc.want {
				t.Fatalf("пределы %v, ждали %v", got, tc.want)
			}
		})
	}
	e := newCfgEnv(t)
	for k, v := range map[string]string{"fake.min": "20000", "fake.max": "50000"} {
		if err := e.cfg.Set(k, v); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := e.c.ResetSetting(ctx, core.AsActor(owner), "fake.max"); err != nil {
		t.Fatalf("сброс максимума: %v", err)
	}
}
