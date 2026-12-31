package bot

import (
	"context"
	"errors"
	"html"
	"strings"

	"github.com/32-Enterprise/worker/core"
)

// Шаги после ошибки. Кроме кнопок из nextButtons бывают:
//   - nextOK: делать ничего не нужно, на нажатие хватает всплывающего окна;
//   - nextMenu: кнопка устарела или объекта уже нет, абонент видит меню с подсказкой сверху;
//   - nextRetry: то же нажатие ещё раз (только для нажатия кнопки, на текст повтора нет).
const (
	nextOK    = "ok"
	nextMenu  = "menu"
	nextRetry = "retry"
)

// nextButtons это кнопки шага: ключ текста и данные кнопки.
var nextButtons = map[string][2]string{
	"buy":     {"btn.buy", "buy"},
	"topup":   {"btn.topup", "tp"},
	"sub":     {"btn.sub", "sub"},
	"support": {"btn.support", "help"},
	"autopay": {"btn.autopay", "rec"},
}

// errNext это единственное место, где выбирается следующий шаг по коду ошибки ядра. Тест требует строку
// для каждого кода, который видит абонент. Кода нет в таблице: шаг nextInternal.
var errNext = map[string]string{
	"E1001": nextMenu, "E1002": nextMenu, "E1003": nextMenu, "E1004": nextOK, "E1005": nextOK, "E1007": nextMenu,
	"E1006": nextInternal, "E1008": nextRetry,
	"E2001": "topup",
	"E3001": "buy", "E3002": "buy", "E3003": "sub", "E3004": "buy", "E3005": "buy", "E3006": "support",
	"E3007": nextRetry, "E3008": nextRetry, "E3009": "buy", "E3010": "buy", "E3011": nextMenu, "E3012": "sub",
	"E3013": nextOK, "E3014": nextOK, "E3015": nextMenu, "E3016": nextOK, "E3017": nextOK, "E3018": "buy",
	"E3070": nextOK, "E3071": nextOK, "E3072": nextOK, "E3073": "topup", "E3074": "autopay", "E3075": nextOK, "E3076": "buy", "E3077": "autopay",
	"E4001": "topup", "E4002": nextRetry, "E4003": nextOK, "E4004": "topup",
	"E5001": nextOK, "E5002": nextOK, "E5003": nextOK, "E5004": nextOK, "E5005": nextOK, "E5006": "buy", "E5007": nextOK,
	"E5070": nextMenu, "E5071": "sub", "E5072": nextOK, "E5073": nextOK, "E5074": nextOK, "E5075": nextOK, "E5076": nextOK,
	"E5077": nextOK, "E5078": nextOK,
	"E5090": nextMenu, "E5091": nextOK, "E5092": nextOK, "E5093": nextOK, "E5094": nextMenu, "E5095": nextOK,
	"E5096": nextOK,
	"E6002": nextOK, "E6008": nextOK, "E6040": nextOK, "E6041": nextOK, "E6042": nextOK,
	"E6050": nextOK, "E6051": nextOK, "E6052": nextOK, "E6053": nextOK, "E6054": "support", "E6055": nextOK,
	"E6056": nextOK, "E6057": "support", "E6058": nextOK, "E6059": "support",
}

// nextInternal это шаг общей ошибки: повторить, а если не выходит, написать в поддержку.
const nextInternal = nextRetry + " support"

// fail показывает абоненту ошибку: текст, ниже код, кнопки следующего шага и меню. Ошибка не из ядра
// показывается как общая E1006, подробности уходят в журнал. Админу в группе ошибка приходит окном.
func (b *Bot) fail(ctx context.Context, r *req, err error) error {
	if errors.Is(err, core.ErrLegalRequired) && !r.staff {
		return b.showLegal(ctx, r)
	}
	var ce *core.Error
	if !errors.As(err, &ce) {
		b.log.Warn("ошибка в обработчике", "user", r.user.ID, "err", err)
		ce = core.ErrInternal
	}
	text, code := b.t(r, ce.Key, b.errVars(r, err)), b.t(r, "bot.err_code", map[string]string{"code": ce.Code})
	next, ok := errNext[ce.Code]
	if !ok {
		next = nextInternal
	}
	if r.staff || next == nextOK && r.cbID != "" {
		id := r.cbID
		r.cbID = ""
		// Всплывающее окно без разметки: подстановки в нём видны как есть, без замены знаков на сущности HTML.
		return b.api.AnswerCallbackQuery(ctx, id, html.UnescapeString(text+"\n"+code), true)
	}
	line := text + "\n\n<i>" + code + "</i>"
	if next == nextMenu {
		if err := b.menuNotice(ctx, r, line); err != nil {
			return err
		}
		return b.answer(ctx, r, "")
	}
	var row []Button
	for _, n := range strings.Fields(next) {
		switch {
		case n == nextRetry && r.press != "":
			row = append(row, b.btn(r, "btn.retry", r.press))
		case nextButtons[n][0] != "":
			row = append(row, b.btn(r, nextButtons[n][0], nextButtons[n][1]))
		}
	}
	s := Screen{Text: line}
	if len(row) > 0 {
		s.Rows = append(s.Rows, row)
	}
	if r.cancel != "" {
		s.Rows = append(s.Rows, []Button{b.btn(r, "btn.cancel", r.cancel)})
	} else {
		s.Rows = append(s.Rows, []Button{b.btn(r, "btn.menu", "m")})
	}
	if err := b.show(ctx, r, s); err != nil {
		return err
	}
	return b.answer(ctx, r, "")
}

// errVars это подстановки текста ошибки ядра (тариф, дата): даты словами, как в уведомлениях. У ошибки без них nil.
func (b *Bot) errVars(r *req, err error) map[string]string {
	var tv interface{ TextVars() map[string]string }
	if !errors.As(err, &tv) {
		return nil
	}
	return b.datesFmt(r, tv.TextVars())
}

// menuNotice показывает главное меню с подсказкой сверху: кнопка устарела, объекта уже нет.
// Меню собрать не вышло (база не ответила): подсказка с одной кнопкой меню, чтобы не было тупика.
func (b *Bot) menuNotice(ctx context.Context, r *req, notice string) error {
	s, err := b.menu(ctx, r)
	if err != nil {
		b.log.Warn("меню после ошибки", "user", r.user.ID, "err", err)
		return b.show(ctx, r, Screen{Text: notice, Rows: [][]Button{{b.btn(r, "btn.menu", "m")}}})
	}
	s.prepend(notice)
	return b.show(ctx, r, s)
}
