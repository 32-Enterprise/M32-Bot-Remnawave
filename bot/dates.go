package bot

import (
	"strconv"
	"strings"
	"time"
)

// dateVars это подстановки уведомлений, в которых ядро передаёт дату видом 02.01.2006: бот пишет её словами.
var dateVars = map[string]bool{"until": true, "from": true, "date": true}

// day пишет дату словами, как в письме человеку: «31 января», а в другом году «5 января 2027». Названия месяцев
// и порядок слов берутся из текстов. Названия испорчены правкой (не 12 через «|»): дата цифрами, как раньше.
func (b *Bot) day(r *req, t time.Time) string {
	months := strings.Split(b.t(r, "date.months", nil), "|")
	if len(months) != 12 {
		return date(t)
	}
	vars := map[string]string{"day": strconv.Itoa(t.Day()), "month": strings.TrimSpace(months[t.Month()-1]),
		"year": strconv.Itoa(t.Year())}
	if t.Year() == b.now().Year() {
		return b.t(r, "date.day", vars)
	}
	return b.t(r, "date.day_year", vars)
}

// datesFmt переписывает даты уведомления словами. Значение не дата: остаётся как есть.
func (b *Bot) datesFmt(r *req, vars map[string]string) map[string]string {
	out := make(map[string]string, len(vars))
	for k, v := range vars {
		if dateVars[k] {
			if t, err := time.Parse("02.01.2006", v); err == nil {
				v = b.day(r, t)
			}
		}
		out[k] = v
	}
	return out
}
