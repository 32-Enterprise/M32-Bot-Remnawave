package bot

import (
	"context"

	"github.com/32-Enterprise/worker/tg"
)

// onPage показывает свою страницу владельца: заголовок, текст и кнопку в меню. Страницы уже нет или пункт стал
// ссылкой: абонент нажал старую кнопку, ему меню.
func (b *Bot) onPage(ctx context.Context, r *req, d Data) error {
	id, _ := d.Int(0)
	c, ok := parseCustom(b.cfg.String("bot.custom"))[int(id)]
	if !ok || c.Title == "" {
		return b.showMenu(ctx, r)
	}
	s := Screen{Photo: "page", Blocks: append([]tg.RichBlock{tg.NewHeading(tg.HTMLToRich(c.Title), 2)}, tg.HTMLParagraphs(c.Body)...),
		Rows: [][]Button{b.up(r, "page")}}
	return b.show(ctx, r, s)
}
