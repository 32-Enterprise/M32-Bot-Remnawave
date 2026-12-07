package core_test

import (
	"errors"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Срок «до даты включительно» кончается в конце этого дня по поясу сервера (summary.tz), а не браузера админа.
func TestDayEnd(t *testing.T) {
	e := newEnv(t)
	if err := e.cfg.Set("summary.tz", "Europe/Moscow"); err != nil {
		t.Fatal(err)
	}
	end, err := e.c.DayEnd("2026-12-10")
	if err != nil {
		t.Fatal(err)
	}
	if want := time.Date(2026, 12, 10, 20, 59, 59, 0, time.UTC); !end.Equal(want) {
		t.Fatalf("конец дня %v, ждали %v", end.UTC(), want)
	}
	if got := e.c.DayOf(end); got != "2026-12-10" {
		t.Fatalf("день срока %q", got)
	}
	if got := e.c.DayOf(time.Time{}); got != "" {
		t.Fatalf("без срока день %q", got)
	}
	for _, bad := range []string{"", "10.12.2026", "2026-13-01", "2026-12-10T00:00"} {
		if _, err := e.c.DayEnd(bad); !errors.Is(err, core.ErrInvalid) {
			t.Errorf("%q: ждали ErrInvalid, получили %v", bad, err)
		}
	}
}
