package bot

import (
	"strconv"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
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
		{"текст абзацами", Screen{Text: "Баланс <b>5</b>\n\nстрока"}, "Баланс <b>5</b>\n\nстрока"},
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

// Таблица статуса по состоянию подписки: что написано и есть ли строка «Осталось».
func TestStatusRows(t *testing.T) {
	e := newEnv(t)
	r := &req{lang: "ru"}
	now := e.clock.Now()
	day := 24 * time.Hour
	cases := []struct {
		name   string
		sub    core.Subscription
		hasSub bool
		want   string
	}{
		{"нет подписки", core.Subscription{}, false, "| Подписка | нет |"},
		{"активна", core.Subscription{Status: core.SubActive, ExpiresAt: now.Add(5 * day)}, true,
			"| Подписка | ✅ активна |\n| Действует до | {дата " + unix(now.Add(5*day)) + " 06.01.2026} |\n| Осталось | {дата " + unix(now.Add(5*day)) + " 5 дней} |"},
		{"пробная", core.Subscription{Status: core.SubActive, Trial: true, ExpiresAt: now.Add(day)}, true,
			"| Подписка | 🆓 пробная |\n| Действует до | {дата " + unix(now.Add(day)) + " 02.01.2026} |\n| Осталось | {дата " + unix(now.Add(day)) + " 1 день} |"},
		{"закончилась", core.Subscription{Status: core.SubActive, ExpiresAt: now.Add(-day)}, true,
			"| Подписка | ⛔ закончилась |\n| Действует до | {дата " + unix(now.Add(-day)) + " 31.12.2025} |"},
		{"мягкий доступ", core.Subscription{Status: core.SubActive, ExpiresAt: now.Add(-day), GraceUntil: now.Add(2 * day)}, true,
			"| Подписка | ⏳ ограниченный доступ |\n| Действует до | {дата " + unix(now.Add(2*day)) + " 03.01.2026} |\n| Осталось | {дата " + unix(now.Add(2*day)) + " 2 дня} |"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := dumpBlock(tg.NewTable(e.b.statusRows(r, tc.sub, tc.hasSub)), ""); got != tc.want {
				t.Fatalf("\n%s\nждали\n%s", got, tc.want)
			}
		})
	}
}

func unix(t time.Time) string { return strconv.FormatInt(t.Unix(), 10) }

// Жирная первая строка становится заголовком, остальное абзацами; жирное внутри строки заголовком не становится.
func TestTextBlocks(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"заголовок и абзац", "<b>Пополнение</b>\n\nВыберите сумму:", "## Пополнение\n\nВыберите сумму:"},
		{"заголовок и строка сразу", "<b>Тариф</b>\nТрафик: 5 ГБ", "## Тариф\n\nТрафик: 5 ГБ"},
		{"только заголовок", "<b>Выберите тариф</b>", "## Выберите тариф"},
		{"жирное в строке", "Цена: <b>100 ₽</b>", "Цена: <b>100 ₽</b>"},
		{"два жирных", "<b>а</b> и <b>б</b>", "<b>а</b> и <b>б</b>"},
		{"пустой жирный", "<b></b>\nтекст", "<b></b>\nтекст"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := dumpRich(tg.InputRichMessage{Blocks: textBlocks(tc.in)}); got != tc.want {
				t.Fatalf("%q, ждали %q", got, tc.want)
			}
		})
	}
	got := dumpRich(tg.InputRichMessage{Blocks: afterHeading(textBlocks("<b>T</b>\n\nx"), tg.NewDivider())})
	if got != "## T\n\n---\n\nx" {
		t.Fatalf("afterHeading: %q", got)
	}
}
