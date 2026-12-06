package bot

import (
	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/tg"
)

// statusRows это строки таблицы статуса: состояние подписки, до какого числа и сколько осталось. Даты уходят
// датой Telegram, поэтому каждый абонент видит своё время; текст даты остаётся запасным видом.
func (b *Bot) statusRows(r *req, s core.Subscription, hasSub bool) [][]tg.TableCell {
	now := b.now()
	until, value := s.ExpiresAt, "status.value.active"
	switch {
	case !hasSub:
		return [][]tg.TableCell{b.row(r, "row.sub", b.tr(r, "status.value.none", nil))}
	case s.InGrace(now):
		until, value = s.GraceUntil, "status.value.grace"
	case s.Status != core.SubActive || !s.ExpiresAt.After(now):
		value = "status.value.expired"
	case s.Trial:
		value = "status.value.trial"
	}
	rows := [][]tg.TableCell{
		b.row(r, "row.sub", b.tr(r, value, nil)),
		b.row(r, "row.until", tg.NewDateTime(date(until), until.Unix(), "d")),
	}
	if until.After(now) {
		left := b.t(r, "row.days", map[string]string{"days": daysLeft(until, now)})
		rows = append(rows, b.row(r, "row.left", tg.NewDateTime(tg.HTMLToRich(left), until.Unix(), "r")))
	}
	return rows
}

// row это строка таблицы: подпись по ключу и значение. Строка в значении идёт как есть, без разметки: так
// название тарифа с `<` не станет тегом. Текст по ключу передаётся через tr.
func (b *Bot) row(r *req, key string, value tg.RichText) []tg.TableCell {
	return []tg.TableCell{tg.Cell(b.tr(r, key, nil)), tg.Cell(value)}
}

// tr это текст по ключу Rich-текстом: разметка текста становится оформлением.
func (b *Bot) tr(r *req, key string, vars map[string]string) tg.RichText {
	return tg.HTMLToRich(b.t(r, key, vars))
}

// table собирает таблицу статуса без рамок.
func table(rows [][]tg.TableCell) tg.Table {
	t := tg.NewTable(rows)
	t.Striped = true
	return t
}

// on отдаёт кнопку, если раздел включён, и пустую кнопку, если выключен: пустую клавиатура пропускает.
func (b *Bot) on(feature string, bt Button) Button {
	if !b.core.Feature(feature) {
		return Button{}
	}
	return bt
}

// as задаёт кнопке цвет по смыслу.
func (bt Button) as(style string) Button {
	bt.Style = style
	return bt
}

// Цвета кнопок по смыслу: покупка и оплата зелёные, главное действие экрана синее, опасное красное.
const (
	stylePay    = "success"
	styleMain   = "primary"
	styleDanger = "danger"
)
