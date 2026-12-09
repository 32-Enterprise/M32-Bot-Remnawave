package bot

import (
	"time"

	"github.com/32-Enterprise/worker/texts"
)

// day пишет дату словами, как в письме человеку: «31 января», а в другом году «5 января 2027 года» (texts.Day).
// Названия месяцев испорчены правкой: дата цифрами, как раньше.
func (b *Bot) day(r *req, t time.Time) string {
	if s, ok := texts.Day(b.render(r), t, b.now().Year()); ok {
		return s
	}
	return date(t)
}

// datesFmt переписывает даты уведомления словами (texts.DateVars). Значение не дата: остаётся как есть.
func (b *Bot) datesFmt(r *req, vars map[string]string) map[string]string {
	return texts.DatesInWords(vars, b.render(r), b.now().Year())
}

// render отдаёт тексты на языке абонента для помощников из texts.
func (b *Bot) render(r *req) func(key string, vars map[string]string) string {
	return func(key string, vars map[string]string) string { return b.t(r, key, vars) }
}
