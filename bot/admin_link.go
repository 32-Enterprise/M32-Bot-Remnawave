package bot

import (
	"context"
	"errors"

	"github.com/32-Enterprise/worker/core"
)

// showAdminLink присылает админу (владельцу или помощнику команды) ссылку ворот админки отдельным сообщением
// с кнопкой копирования: открыть её нужно в том браузере, где он работает с админкой. Абоненту и отключённому
// помощнику /admin как незнакомая команда: меню без тревоги владельцу, о самой админке бот не говорит.
// Права проверяет ядро.
func (b *Bot) showAdminLink(ctx context.Context, r *req) error {
	actor, err := b.core.StaffActor(ctx, r.from.ID)
	if err != nil {
		return b.showMenu(ctx, r)
	}
	g, err := b.core.AdminGateLink(ctx, actor)
	if errors.Is(err, core.ErrForbidden) {
		return b.showMenu(ctx, r)
	}
	if err != nil {
		return err
	}
	key := "admin.gate_link"
	if !g.On {
		key = "admin.gate_open"
	}
	_, err = b.send(ctx, r.chatID, Screen{Text: b.t(r, key, map[string]string{"url": g.URL}),
		Rows: [][]Button{{{Key: "btn.copy", Text: b.t(r, "btn.copy", nil), Copy: g.URL}}}})
	return err
}
