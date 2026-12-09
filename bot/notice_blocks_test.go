package bot

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/32-Enterprise/worker/tg"
)

// Уведомление письмом: первая строка, целиком жирная, заголовком, последний абзац, целиком курсивный, мелкой
// подписью внизу, остальное абзацами. Без такой разметки (правка владельца) всё абзацами.
func TestNoticeBlocks(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want []tg.RichBlock
	}{
		{"заголовок, текст и подпись", "<b>Подписка закончится через 3 дня</b>\nVPN работает до 12 декабря.\n\n<i>подписка до 12 декабря</i>",
			[]tg.RichBlock{tg.NewHeading("Подписка закончится через 3 дня", noticeHeading), tg.Paragraph("VPN работает до 12 декабря."), tg.Footer("подписка до 12 декабря")}},
		{"без подписи", "<b>Баланс пополнен</b>\nСпасибо за оплату.",
			[]tg.RichBlock{tg.NewHeading("Баланс пополнен", noticeHeading), tg.Paragraph("Спасибо за оплату.")}},
		{"без разметки", "Просто текст\n\nвторой абзац",
			[]tg.RichBlock{tg.Paragraph("Просто текст"), tg.Paragraph("второй абзац")}},
		{"курсив внутри абзаца не подпись", "<b>Итог</b>\nТекст\n\nсумма <i>с учётом</i> скидки",
			[]tg.RichBlock{tg.NewHeading("Итог", noticeHeading), tg.Paragraph("Текст"), tg.Paragraph([]tg.RichText{"сумма ", tg.Italic("с учётом"), " скидки"})}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := noticeBlocks(c.in); !reflect.DeepEqual(got, c.want) {
				t.Fatalf("\nполучили %#v\nждали    %#v", got, c.want)
			}
		})
	}
}

// Уведомление с правкой владельца разбирается без паники при любом тексте: заголовок только первым блоком и один,
// подпись только последним и одна, каждый блок собирается в JSON для Telegram.
func FuzzNoticeBlocks(f *testing.F) {
	for _, s := range []string{"", "<b>Итог</b>\nТекст\n\n<i>до 12 декабря</i>", "<b></b>", "<i>только подпись</i>", "\n\n<i>x</i>",
		"<b>a<b>b</b></b>", "<b>Заголовок</b>\r\n\r\n<i>подпись</i>", "<i>a</i>\n\n<i>b</i>", "<b>x"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, text string) {
		blocks := noticeBlocks(text)
		for i, b := range blocks {
			if _, err := json.Marshal(b); err != nil {
				t.Fatalf("блок %d не собирается: %v", i, err)
			}
			if h, ok := b.(tg.Heading); ok && (i != 0 || h.Size != noticeHeading) {
				t.Fatalf("заголовок на месте %d размера %d", i, h.Size)
			}
			if tb, ok := b.(tg.TextBlock); ok && tb.Type == "footer" && i != len(blocks)-1 {
				t.Fatalf("подпись на месте %d из %d", i, len(blocks))
			}
		}
	})
}
