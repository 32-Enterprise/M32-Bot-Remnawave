package bot

import (
	"context"
	"strings"

	"github.com/32-Enterprise/worker/tg"
)

// langCommands это список команд для одного языка Telegram. Пустой code: язык по умолчанию для всех, у кого нет
// своего.
type langCommands struct {
	code string
	cmds []tg.BotCommand
}

// commandsState это отпечаток последних поставленных списков и поколение menuGen, для которого они поставлены.
type commandsState struct {
	mark string
	gen  int64
}

// wantCommands считает списки команд на каждом языке бота из текстов cmd.* и их отпечаток: по нему сверка
// видит правку описания, новый язык или смену языка по умолчанию.
func (b *Bot) wantCommands() ([]langCommands, string) {
	var out []langCommands
	var mark strings.Builder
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
		out = append(out, langCommands{code: code, cmds: cmds})
		mark.WriteString(code + "\x00")
		for _, c := range cmds {
			mark.WriteString(c.Command + "\x01" + c.Description + "\x02")
		}
	}
	return out, mark.String()
}

// Setup ставит список команд на каждом языке бота сразу, даже без изменений. Зовётся при старте процесса и после
// смены токена. Дальше списки сверяет KeepMenuButton.
func (b *Bot) Setup(ctx context.Context) error { return b.syncCommands(ctx, true) }

// syncCommands ставит списки команд, только если их отпечаток или поколение menuGen отличаются от поставленных
// (force: всегда). Ошибка Telegram: списки не считаются поставленными и ставятся на следующей сверке.
func (b *Bot) syncCommands(ctx context.Context, force bool) error {
	want, mark := b.wantCommands()
	gen := b.menuGen.Load()
	b.cmdMu.Lock()
	defer b.cmdMu.Unlock()
	if !force && b.cmds.mark == mark && b.cmds.gen == gen {
		return nil
	}
	b.cmds = commandsState{}
	for _, l := range want {
		if err := b.api.SetMyCommands(ctx, l.cmds, l.code); err != nil {
			return err
		}
	}
	b.cmds = commandsState{mark: mark, gen: gen}
	return nil
}
