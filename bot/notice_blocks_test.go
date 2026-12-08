package bot

import (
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
