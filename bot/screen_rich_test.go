package bot

import (
	"testing"

	"github.com/32-Enterprise/worker/tg"
)

// Экран без блоков становится абзацами текста, блоки экрана важнее текста, а пустой экран всё равно уходит:
// Telegram не принимает Rich-сообщение без блоков.
func TestScreenRich(t *testing.T) {
	cases := []struct {
		name string
		s    Screen
		want string
	}{
		{"текст абзацами", Screen{Text: "<b>Баланс</b>\n\nстрока"}, "<b>Баланс</b>\n\nстрока"},
		{"блоки важнее текста", Screen{Text: "старое", Blocks: []tg.RichBlock{tg.NewHeading("Новое", 2)}}, "## Новое"},
		{"пустой экран", Screen{}, " "},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := dumpRich(tc.s.rich()); got != tc.want {
				t.Fatalf("%q, ждали %q", got, tc.want)
			}
		})
	}
}

// Цвет кнопки уходит в клавиатуру.
func TestButtonStyle(t *testing.T) {
	kb := Screen{Rows: [][]Button{{{Text: "Купить", Data: "buy", Style: "success"}}}}.markup()
	if kb.InlineKeyboard[0][0].Style != "success" {
		t.Fatalf("цвет не ушёл: %+v", kb.InlineKeyboard[0][0])
	}
}
