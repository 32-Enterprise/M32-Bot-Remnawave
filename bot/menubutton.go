package bot

import (
	"context"
	"html"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// MenuButtonEvery это как часто бот сверяет кнопку меню с настройками: смена видна абонентам за 10-15 секунд.
const MenuButtonEvery = 10 * time.Second

// menuButton это кнопка меню бота: Mini App с подписью или список команд (пустые поля).
type menuButton struct{ text, url string }

// wantMenuButton считает, какой должна быть кнопка меню: Mini App, если её включил владелец или бот в режиме app,
// а раздел Mini App включён; иначе список команд. Подпись из текста btn.app на языке по умолчанию.
func (b *Bot) wantMenuButton() menuButton {
	on := b.cfg.Bool("app.miniapp") || b.core.AppMode()
	if !on || !b.core.Feature(core.FeatureApp) || !b.webAppOK() {
		return menuButton{}
	}
	r := &req{lang: b.lang("")}
	return menuButton{text: html.UnescapeString(b.t(r, "btn.app", nil)), url: b.miniAppURL()}
}

// menuButtonState это последняя поставленная кнопка, поколение menuGen, для которого она поставлена, и была ли
// ошибка на прошлой попытке. cmdFailing: была ли ошибка на прошлой сверке списка команд.
type menuButtonState struct {
	set        bool
	last       menuButton
	gen        int64
	failing    bool
	cmdFailing bool
}

// ResetMenuButton просит поставить кнопку меню и список команд заново на ближайшей сверке. Зовётся после смены
// токена: Telegram хранит их у бота, у нового бота их нет, а настройки не менялись.
func (b *Bot) ResetMenuButton() { b.menuGen.Add(1) }

// syncMenuButton ставит кнопку меню, только если она отличается от поставленной. Ошибка Telegram: кнопка
// не считается поставленной и ставится на следующем тике, в журнал пишется только первая ошибка подряд.
func (b *Bot) syncMenuButton(ctx context.Context, st *menuButtonState) {
	want := b.wantMenuButton()
	if g := b.menuGen.Load(); g != st.gen {
		st.set, st.gen = false, g
	}
	if st.set && st.last == want {
		return
	}
	if err := b.api.SetChatMenuButton(ctx, 0, want.text, want.url); err != nil {
		if !st.failing && ctx.Err() == nil {
			b.log.Warn("кнопка меню бота не поставлена, повтор на следующей сверке", "err", err)
		}
		st.failing = true
		return
	}
	st.set, st.last, st.failing = true, want, false
}

// keepCommands сверяет список команд. В журнал пишется только первая ошибка подряд.
func (b *Bot) keepCommands(ctx context.Context, st *menuButtonState) {
	if err := b.syncCommands(ctx, false); err != nil {
		if !st.cmdFailing && ctx.Err() == nil {
			b.log.Warn("список команд бота не поставлен, повтор на следующей сверке", "err", err)
		}
		st.cmdFailing = true
		return
	}
	st.cmdFailing = false
}

// KeepMenuButton сверяет список команд и кнопку меню бота сразу и затем раз в every, пока не закончится ctx: смена
// текстов cmd.*, языка по умолчанию, app.miniapp, bot.mode, раздела Mini App или текста btn.app применяется без
// перезапуска.
func (b *Bot) KeepMenuButton(ctx context.Context, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	var st menuButtonState
	for {
		b.keepCommands(ctx, &st)
		b.syncMenuButton(ctx, &st)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
