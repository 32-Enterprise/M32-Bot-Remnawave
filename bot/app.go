package bot

import (
	"context"
	"slices"
	"strings"

	"github.com/32-Enterprise/worker/core"
)

// Экран меню и действие в режиме Mini App различаются в одном месте: разделы главного меню (menuItems и свои
// страницы) обёрнуты menuScreen, а само меню собирает menu. Всё остальное (оплата, сроки, пополнение,
// автоплатёж, вход на сайт, кнопки владельца) это действия, они работают как в текстовом режиме.

// noticeArg метит кнопку раздела в уведомлении и шаг «Назад» на раздел: так «Продлить» в напоминании открывает
// тарифы и в режиме Mini App, а не экран «Открыть приложение».
const noticeArg = "n"

// appMode говорит, рисует ли бот вместо экранов меню экран «Открыть приложение»: режим app (в превью из черновика),
// раздел Mini App включён и адрес сервиса на https. Иначе бот остаётся текстовым: кнопка web_app не открылась бы.
func (b *Bot) appMode(r *req) bool {
	return b.setting(r, "bot.mode") == core.BotModeApp && b.feature(r, core.FeatureApp) && b.webAppOK()
}

// webAppOK говорит, можно ли ставить кнопки web_app: Telegram принимает их только с адресом на https и отклоняет
// всё сообщение или кнопку меню целиком, если адрес на http.
func (b *Bot) webAppOK() bool { return strings.HasPrefix(b.url, "https://") }

// miniAppURL это адрес Mini App: его открывают кнопка экрана app и кнопка меню бота.
func (b *Bot) miniAppURL() string { return b.url + "/app/" }

// menuAct говорит, раздел ли главного меню это действие. Поддержка и язык не разделы: в режиме Mini App они
// остаются в боте.
func menuAct(act string) bool {
	_, ok := menuItems[act]
	return ok && act != "help" && act != "lang"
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

// markActs метит в режиме Mini App кнопки разделов меню на экране noticeArg. Экран меню в этом режиме не рисуется,
// значит, любой экран бота открыт действием: уведомлением, оплатой, кнопкой раздела из уведомления. Его кнопки
// продолжают действие («Подключить» после оплаты, «Продлить» в подписке) и должны открывать раздел, а не экран
// «Открыть приложение». Старые сообщения текстового меню остаются без метки и ведут на экран app.
func (b *Bot) markActs(r *req, s Screen) Screen {
	if !b.appMode(r) {
		return s
	}
	rows := make([][]Button, len(s.Rows))
	for i, row := range s.Rows {
		rows[i] = make([]Button, len(row))
		for j, bt := range row {
			rows[i][j] = markAct(bt)
		}
	}
	s.Rows = rows
	return s
}

// markAct добавляет noticeArg к данным кнопки раздела меню, если метки ещё нет и данные не выйдут за пределы Telegram.
func markAct(bt Button) Button {
	if bt.Data == "" {
		return bt
	}
	d, err := parseData(bt.Data)
	if err != nil || !(menuAct(d.Act) || d.Act == "pg") || slices.Contains(d.Args, noticeArg) ||
		len(d.Args) >= 4 || len(bt.Data)+len(noticeArg)+1 > maxData {
		return bt
	}
	bt.Data += ":" + noticeArg
	return bt
}

// appName это название сервиса для абонента: своё из app.name, иначе имя бота, иначе нейтральное слово (core.AppNameOf).
func (b *Bot) appName(r *req) string { return b.core.AppNameOf(b.setting(r, "app.name"), r.lang) }

// appScreen это экран режима Mini App: фото экрана app или баннер, приветствие с названием сервиса и строкой
// о подписке, кнопка Mini App с названием, под ней поддержка и язык, если их разделы включены.
// Поддержка ведёт прямо на контакт из настроек, если вопросы не уходят в группу, иначе на экран поддержки бота.
func (b *Bot) appScreen(ctx context.Context, r *req, sub core.Subscription, hasSub bool) (Screen, error) {
	name := b.appName(r)
	// Текст кнопки возвращает из HTML dress: экранированное t название не попадёт в кнопку с &lt; вместо <.
	text := b.t(r, "btn.open_app", map[string]string{"app": name})
	open := Button{Key: "btn.open_app", Text: text, WebApp: b.miniAppURL()}
	s := Screen{Photo: "app", Text: b.appText(r, sub, hasSub), Rows: [][]Button{{open.as(styleMain)}}}
	var row []Button
	if b.feature(r, core.FeatureSupport) {
		help, err := b.helpButton(ctx, r)
		if err != nil {
			return Screen{}, err
		}
		row = append(row, help)
	}
	if lang, ok := b.menuItem(r, "lang", hasSub, nil); ok {
		row = append(row, lang)
	}
	if len(row) > 0 {
		s.Rows = append(s.Rows, row)
	}
	return s, nil
}
