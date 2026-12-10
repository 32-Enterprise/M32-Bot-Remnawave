package bot

import (
	"context"
	"errors"

	"github.com/32-Enterprise/worker/core"
)

// inputFn обрабатывает текст, которого бот ждал после кнопки.
type inputFn func(ctx context.Context, r *req, w wait, text string) error

// cancelTo это куда ведёт «Отмена» под ошибкой ввода: на экран, с которого бот попросил текст.
var cancelTo = map[waitKind]string{waitPromo: "m", waitAmount: "tp", waitDevName: "dev", waitWdAmount: "ref", waitWdDetails: "ref"}

// inputAgain это ошибки ввода, после которых бот ждёт текст дальше: абонент исправит и пришлёт ещё раз.
var inputAgain = map[string]bool{"E3017": true, "E5001": true, "E5095": true}

// onInput отдаёт текст обработчику ожидания. Неизвестное ожидание показывает меню. Не текст (стикер, фото)
// и неверный ввод ожидание не снимают: бот ждёт до успеха или до «Отмены» (как и любой другой кнопки).
func (b *Bot) onInput(ctx context.Context, r *req, w wait, text string) error {
	fn, ok := b.inputs[w.kind]
	if !ok {
		return b.showMenu(ctx, r)
	}
	if text == "" {
		b.waits.setArg(r.from.ID, w.kind, w.arg, b.now())
		return b.show(ctx, r, Screen{Text: b.t(r, "bot.need_text", nil), Rows: [][]Button{b.cancel(r, w.kind)}})
	}
	err := fn(ctx, r, w, text)
	var ce *core.Error
	if errors.As(err, &ce) && inputAgain[ce.Code] {
		b.waits.setArg(r.from.ID, w.kind, w.arg, b.now())
		r.cancel = cancelTo[w.kind]
	}
	return err
}

// cancel это ряд с «Отменой» ввода: кнопка снимает ожидание и возвращает на экран, откуда пришли.
func (b *Bot) cancel(r *req, kind waitKind) []Button {
	return []Button{b.btn(r, "btn.cancel", cancelTo[kind])}
}

// expect ставит ожидание текста от абонента.
func (b *Bot) expect(r *req, kind waitKind) {
	b.waits.set(r.from.ID, kind, b.now())
}

// expectArg ставит ожидание текста с аргументом, например HWID устройства, которому дают имя.
func (b *Bot) expectArg(r *req, kind waitKind, arg string) {
	b.waits.setArg(r.from.ID, kind, arg, b.now())
}
