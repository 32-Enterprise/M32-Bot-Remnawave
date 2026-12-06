package bot

import (
	"context"
	"html"
	"slices"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/tg"
)

// Экран меню и действие в режиме Mini App различаются в одном месте: разделы главного меню (menuItems и свои
// страницы) обёрнуты menuScreen, а само меню собирает menu. Всё остальное (оплата, сроки, пополнение,
// автоплатёж, вход на сайт, кнопки владельца) это действия, они работают как в текстовом режиме.

// noticeArg метит кнопку раздела в уведомлении и шаг «Назад» на раздел: так «Продлить» в напоминании открывает
// тарифы и в режиме Mini App, а не экран «Открыть приложение».
const noticeArg = "n"

// appMode говорит, рисует ли бот вместо экранов меню экран «Открыть приложение»: режим app (в превью из черновика),
// раздел Mini App включён и адрес сервиса известен. Иначе бот остаётся текстовым: кнопка web_app не открылась бы.
func (b *Bot) appMode(r *req) bool {
	return b.setting(r, "bot.mode") == core.BotModeApp && b.feature(r, core.FeatureApp) && b.url != ""
}

// miniAppURL это адрес Mini App: его открывают кнопка экрана app и кнопка меню бота.
func (b *Bot) miniAppURL() string { return b.url + "/app/" }

// menuAct говорит, раздел ли главного меню это действие. Поддержка не раздел: в режиме Mini App она остаётся в боте.
func menuAct(act string) bool {
	_, ok := menuItems[act]
	return ok && act != "help"
}

// wrapMenuActs оборачивает разделы меню и свои страницы menuScreen. Зовётся после регистрации всех действий.
func (b *Bot) wrapMenuActs() {
	for act, fn := range b.acts {
		if menuAct(act) || act == "pg" {
			b.acts[act] = b.menuScreen(fn)
		}
	}
}

// menuScreen оборачивает действие раздела меню: в режиме Mini App раздел не открывается, абонент получает экран
// «Открыть приложение». Кнопка с noticeArg работает как раньше.
func (b *Bot) menuScreen(fn action) action {
	return func(ctx context.Context, r *req, d Data) error {
		if b.appMode(r) && !slices.Contains(d.Args, noticeArg) {
			return b.showMenu(ctx, r)
		}
		return fn(ctx, r, d)
	}
}

// appScreen это экран режима Mini App: фото экрана app или баннер, название, статус как в меню, кнопка Mini App
// и поддержка, если раздел включён.
func (b *Bot) appScreen(r *req, sub core.Subscription, hasSub bool) Screen {
	name := b.setting(r, "app.name")
	// Текст кнопки не HTML: экранированное t название вернулось бы в кнопку с &lt; вместо <.
	text := html.UnescapeString(b.t(r, "btn.open_app", map[string]string{"app": name}))
	open := Button{Key: "btn.open_app", Text: text, WebApp: b.miniAppURL()}
	s := Screen{Photo: "app", Blocks: []tg.RichBlock{tg.NewHeading(name, 2), table(b.menuStatus(r, sub, hasSub))},
		Rows: [][]Button{{open.as(styleMain)}}}
	if b.feature(r, core.FeatureSupport) {
		s.Rows = append(s.Rows, []Button{b.btn(r, "btn.support", "help")})
	}
	return s
}
