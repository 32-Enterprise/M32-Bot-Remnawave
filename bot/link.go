package bot

import (
	"context"

	"github.com/32-Enterprise/worker/core"
)

// showLink отвечает на ссылку привязки t.me/<бот>?start=link_<nonce> из кабинета: к какой почте привяжется
// этот Telegram, и кнопки «Да, это я» и «Нет». Устаревшую и чужую ссылку ядро отклоняет, абонент видит код ошибки.
func (b *Bot) showLink(ctx context.Context, r *req, nonce string) error {
	p, err := b.core.LinkTgOpen(ctx, nonce, r.from.ID)
	if err != nil {
		return err
	}
	r.msgID = 0 // ссылка открывается командой: ответ идёт новым сообщением
	return b.show(ctx, r, Screen{
		Text: b.t(r, "bot.link", map[string]string{"email": p.Email}),
		Rows: [][]Button{{b.btn(r, "btn.link_yes", data("lk", p.ID, "yes")), b.btn(r, "btn.link_no", data("lk", p.ID, "no"))}},
	})
}

// onLink принимает «Да, это я» или «Нет» и показывает итог на месте кнопок. После привязки пустой аккаунт бота
// мог влиться в почтовый: дальше экраны идут от него.
func (b *Bot) onLink(ctx context.Context, r *req, d Data) error {
	id, ok := d.Int(0)
	if !ok || len(d.Args) != 2 {
		return core.ErrInvalid
	}
	switch d.Args[1] {
	case "yes":
		u, err := b.core.LinkTgConfirm(ctx, id, r.from.ID, r.from.Username)
		if err != nil {
			return err
		}
		r.user, r.lang = u, u.Lang
		return b.show(ctx, r, Screen{Text: b.t(r, "bot.link_ok", nil), Rows: [][]Button{b.up(r, "done")}})
	case "no":
		if err := b.core.LinkTgCancel(ctx, id, r.from.ID); err != nil {
			return err
		}
		return b.show(ctx, r, Screen{Text: b.t(r, "bot.link_no", nil), Rows: [][]Button{b.up(r, "done")}})
	}
	return core.ErrInvalid
}
