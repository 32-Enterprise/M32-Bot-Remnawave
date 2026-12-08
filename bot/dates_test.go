package bot

import (
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Дата словами: в этом году без года, в другом с годом. Испорченные названия месяцев дают дату цифрами.
func TestDayWords(t *testing.T) {
	e := newEnv(t)
	ru := &req{lang: "ru", user: core.User{TgID: userTg}}
	en := &req{lang: "en", user: core.User{TgID: userTg}}
	cases := []struct {
		name string
		r    *req
		at   time.Time
		want string
	}{
		{"этот год", ru, time.Date(2026, 3, 8, 0, 0, 0, 0, time.UTC), "8 марта"},
		{"другой год", ru, time.Date(2027, 1, 5, 0, 0, 0, 0, time.UTC), "5 января 2027 года"},
		{"английский", en, time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC), "December 31"},
		{"английский с годом", en, time.Date(2025, 5, 1, 0, 0, 0, 0, time.UTC), "May 1, 2025"},
	}
	for _, tc := range cases {
		if got := e.b.day(tc.r, tc.at); got != tc.want {
			t.Errorf("%s: %q, ждали %q", tc.name, got, tc.want)
		}
	}
	if err := e.tx.Set("date.months", "ru", "январь"); err != nil {
		t.Fatal(err)
	}
	if got := e.b.day(ru, time.Date(2026, 3, 8, 0, 0, 0, 0, time.UTC)); got != date(time.Date(2026, 3, 8, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("месяцы испорчены: %q, ждали дату цифрами", got)
	}
}

// В уведомлении словами пишутся только даты: сумма или число дней с похожим видом не трогаются.
func TestDatesFmt(t *testing.T) {
	e := newEnv(t)
	r := &req{lang: "ru", user: core.User{TgID: userTg}}
	got := e.b.datesFmt(r, map[string]string{"until": "31.01.2026", "from": "не дата", "days": "01.02.2026"})
	if got["until"] != "31 января" || got["from"] != "не дата" || got["days"] != "01.02.2026" {
		t.Fatalf("%v", got)
	}
}
