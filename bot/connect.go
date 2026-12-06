package bot

import (
	"context"

	"github.com/32-Enterprise/worker/apps"
)

// showConnect показывает подключение: одно-два приложения, где скачать и кнопку «Добавить подписку».
// Своя схема приложения (happ://) текстом не показывается: Telegram не открывает её кнопкой,
// поэтому кнопка ведёт на /dl, а сервер переводит браузер в приложение.
func (b *Bot) showConnect(ctx context.Context, r *req) error { return b.showConnectAfter(ctx, r, "") }

// showConnectAfter показывает подключение с первой строкой head: что только что случилось, например «пробный
// включён». Так итог и следующий шаг идут одним сообщением, а не двумя.
func (b *Bot) showConnectAfter(ctx context.Context, r *req, head string) error {
	sub, hasSub, err := b.sub(ctx, r)
	if err != nil {
		return err
	}
	if !hasSub {
		return b.showSub(ctx, r) // там предложат пробный период или покупку
	}
	if head != "" {
		head += "\n\n"
	}
	if sub.SubURL == "" {
		return b.show(ctx, r, Screen{Photo: "connect", Text: head + b.t(r, "sub.pending", nil), Rows: [][]Button{{b.btn(r, "btn.refresh", "con")}, b.up(r, "connect")}})
	}
	s := Screen{Photo: "connect", Text: head + b.t(r, "connect.title", nil)}
	tok := apps.Token(b.dlKey, r.user.ID, sub.SubURL, b.now())
	for _, a := range apps.List(b.cfg.String("connect.apps")) {
		var stores []Button
		for _, p := range apps.Platforms {
			if url, ok := a.Stores[p]; ok {
				stores = append(stores, Button{Key: "btn.store", Text: b.t(r, "btn.store", map[string]string{"app": a.Name,
					"platform": b.t(r, "platform."+string(p), nil)}), URL: url})
			}
		}
		s.Rows = append(s.Rows, stores,
			[]Button{Button{Key: "btn.add", Text: b.t(r, "btn.add", map[string]string{"app": a.Name}), URL: b.url + "/dl/" + a.ID + "/" + tok}.as(stylePay)})
	}
	s.Rows = append(s.Rows, []Button{{Key: "btn.copy", Text: b.t(r, "btn.copy", nil), Copy: sub.SubURL}}, b.up(r, "connect"))
	return b.show(ctx, r, s)
}
