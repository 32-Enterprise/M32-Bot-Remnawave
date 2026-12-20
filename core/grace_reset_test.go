package core_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Подписка вошла в мягкий доступ, пока панель лежала. Тревоги о необнулённом счётчике трафика нет, пока
// синхронизация не прошла; после неё тревога одна, и только если счётчик так и не обнулился.
func TestGraceResetAlertAfterSync(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name      string
		failReset bool // сброс не проходит и после подъёма панели
		alerts    int
	}{
		{"панель поднялась", false, 0},
		{"сброс так и не прошёл", true, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t)
			graceOn(t, e)
			sub := e.boughtLimited(t)
			e.panel.FailReset = tc.failReset
			e.clock.Add(31 * gDay)
			if _, err := e.c.ExpireDue(ctx); err != nil {
				t.Fatal(err)
			}
			e.panel.SetDown(true)
			for range 10 {
				e.process(t)
				e.clock.Add(31 * time.Minute)
			}
			if n := resetAlerts(e); n != 0 {
				t.Fatalf("тревог, пока панель лежит: %d", n)
			}
			e.panel.SetDown(false)
			for range 3 {
				e.process(t)
				e.clock.Add(31 * time.Minute)
			}
			if pu, _ := e.panel.User("u1001"); !slices.Equal(pu.Squads, []string{"sq-grace"}) {
				t.Fatalf("подписка не синхронизирована: %v", pu.Squads)
			}
			if n := resetAlerts(e); n != tc.alerts {
				t.Fatalf("тревог %d, ждали %d", n, tc.alerts)
			}
			if resets := e.panel.TrafficResets(sub.PanelUUID); (resets == 0) != tc.failReset {
				t.Fatalf("счётчик сброшен %d раз", resets)
			}
			if n := e.st.Pending(core.KindPanelSync); n != 0 {
				t.Fatalf("в очереди осталось %d", n)
			}
		})
	}
}

func resetAlerts(e *env) int {
	n := 0
	for _, a := range e.notes.ToAdmins {
		if a.Key == "admin.traffic_reset_failed" {
			n++
		}
	}
	return n
}
