package bot

import (
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Перед кнопками «Да» и «Нет» владелец получает рассылку так, как её увидят абоненты: текст и кнопку-ссылку.
func TestConfirmSendsPreviewFirst(t *testing.T) {
	e := newEnv(t)
	text := `Плановые работы, <a href="https://example.com/renew">обновите подписку</a>`
	err := e.b.Confirm(t.Context(), core.ConfirmTask{AdminTgID: owner, ConfirmID: 7, Kind: "broadcast_start",
		Vars:    map[string]string{"by": "50", "ip": "1.1.1.1", "details": "{}"},
		Preview: &core.Preview{Text: text, ButtonText: "Продлить", ButtonURL: "https://example.com/pay"}})
	if err != nil {
		t.Fatal(err)
	}
	calls := e.api.take()
	if len(calls) != 2 {
		t.Fatalf("ждали рассылку и заявку, пришло %d сообщений:\n%s", len(calls), render(calls))
	}
	first := calls[0]
	if first.chat != owner || first.text != text || first.markup == nil ||
		first.markup.InlineKeyboard[0][0].Text != "Продлить" || first.markup.InlineKeyboard[0][0].URL != "https://example.com/pay" {
		t.Fatalf("рассылка не такая, как у абонентов:\n%s", render(calls[:1]))
	}
	if !strings.Contains(render(calls[1:]), "cf:7:y") {
		t.Fatalf("после рассылки нет кнопок подтверждения:\n%s", render(calls[1:]))
	}
}
