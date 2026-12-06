package bot

import (
	"context"

	"github.com/32-Enterprise/worker/tg"
)

// Setup ставит список команд на каждом языке бота. Зовётся при старте процесса. Кнопку меню ставит KeepMenuButton.
func (b *Bot) Setup(ctx context.Context) error {
	for _, lang := range b.tx.Langs() {
		r := &req{lang: lang}
		cmds := []tg.BotCommand{
			{Command: "start", Description: b.t(r, "cmd.start", nil)},
			{Command: "buy", Description: b.t(r, "cmd.buy", nil)},
			{Command: "sub", Description: b.t(r, "cmd.sub", nil)},
			{Command: "balance", Description: b.t(r, "cmd.balance", nil)},
			{Command: "help", Description: b.t(r, "cmd.help", nil)},
			{Command: "paysupport", Description: b.t(r, "cmd.paysupport", nil)},
		}
		code := lang
		if lang == b.lang("") {
			code = "" // язык по умолчанию ставится для всех, у кого нет своего
		}
		if err := b.api.SetMyCommands(ctx, cmds, code); err != nil {
			return err
		}
	}
	return nil
}
