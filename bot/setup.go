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

// commandsState это отпечаток последних поставленных списков, поколение menuGen, для которого они поставлены, и
// языки, у которых в Telegram есть свой список (пустой код: общий).
type commandsState struct {
	mark  string
	gen   int64
	codes []string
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
// (force: всегда). Язык, которого больше нет в текстах или который стал языком по умолчанию, теряет свой список:
// его абоненты видят общий. Ошибка Telegram: списки не считаются поставленными, сверка повторится, снятие тоже.
func (b *Bot) syncCommands(ctx context.Context, force bool) error {
	want, mark := b.wantCommands()
	gen := b.menuGen.Load()
	b.cmdMu.Lock()
	defer b.cmdMu.Unlock()
	if !force && b.cmds.mark == mark && b.cmds.gen == gen {
		return nil
	}
	b.cmds.mark = ""
	keep := map[string]bool{}
	for _, l := range want {
		if err := b.api.SetMyCommands(ctx, l.cmds, l.code); err != nil {
			return err
		}
		keep[l.code] = true
	}
	var codes []string
	for _, l := range want {
		codes = append(codes, l.code)
	}
	for i, code := range b.cmds.codes {
		if keep[code] {
			continue
		}
		if err := b.api.DeleteMyCommands(ctx, code); err != nil {
			b.cmds.codes = append(codes, b.cmds.codes[i:]...)
			return err
		}
	}
	b.cmds = commandsState{mark: mark, gen: gen, codes: codes}
	return nil
}
