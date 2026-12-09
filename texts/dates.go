package texts

import (
	"strconv"
	"strings"
	"time"
)

// DateVars это подстановки уведомлений, в которых ядро передаёт дату видом 02.01.2006: бот и письма пишут её словами.
var DateVars = map[string]bool{"until": true, "from": true, "date": true}

// Day пишет дату словами, как в письме человеку: «31 января», а в другом году, чем thisYear, «5 января 2027 года».
// Названия месяцев и порядок слов берутся из текстов date.months, date.day и date.day_year через render.
// Названия испорчены правкой (не 12 через «|»): ok ложно, дату пишут цифрами.
func Day(render func(key string, vars map[string]string) string, t time.Time, thisYear int) (string, bool) {
	months := strings.Split(render("date.months", nil), "|")
	if len(months) != 12 {
		return "", false
	}
	vars := map[string]string{"day": strconv.Itoa(t.Day()), "month": strings.TrimSpace(months[t.Month()-1]),
		"year": strconv.Itoa(t.Year())}
	if t.Year() == thisYear {
		return render("date.day", vars), true
	}
	return render("date.day_year", vars), true
}

// DatesInWords переписывает даты подстановок словами (DateVars). Значение не дата или месяцы испорчены: остаётся как есть.
func DatesInWords(vars map[string]string, render func(key string, vars map[string]string) string, thisYear int) map[string]string {
	out := make(map[string]string, len(vars))
	for k, v := range vars {
		if DateVars[k] {
			if t, err := time.Parse("02.01.2006", v); err == nil {
				if words, ok := Day(render, t, thisYear); ok {
					v = words
				}
			}
		}
		out[k] = v
	}
	return out
}
