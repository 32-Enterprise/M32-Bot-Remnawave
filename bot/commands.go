package bot

import (
	"context"
	"strconv"
	"strings"
)

// maxStartArg это предел параметра /start: Telegram пускает до 64 символов.
const maxStartArg = 64

// onCommand разбирает команду абонента.
func (b *Bot) onCommand(ctx context.Context, r *req, cmd, arg string) error {
	switch cmd {
	case "start":
		return b.onStart(ctx, r, arg)
	case "buy", "sub", "balance": // как кнопка раздела: в режиме Mini App экран «Открыть приложение»
		act := map[string]string{"buy": "buy", "sub": "sub", "balance": "bal"}[cmd]
		return b.acts[act](ctx, r, Data{Act: act})
	case "help":
		return b.showHelp(ctx, r)
	case "paysupport":
		return b.showPaySupport(ctx, r)
	case "admin":
		return b.showAdminLink(ctx, r)
	}
	return b.showMenu(ctx, r)
}

// onStart это вход в бота, в том числе по ссылке. Реферальный код и код кампании уже учтены при входе.
func (b *Bot) onStart(ctx context.Context, r *req, arg string) error {
	kind, val := startArg(arg)
	// Первый вход и каждый вход, пока абонент не согласился с текущей версией условий. Ссылка с рефералом или
	// кампанией уже учтена при входе, ссылка с промокодом или подарком запоминается и срабатывает после согласия.
	if (kind == "" || kind == "ref" || kind == "c" || kind == "promo" || kind == "g") && b.core.LegalNeeded(r.user) {
		if kind == "promo" || kind == "g" {
			b.rememberAfterLegal(r.from.ID, startLink{kind: kind, code: val})
		}
		return b.showLegal(ctx, r)
	}
	switch kind {
	case "promo":
		if err := b.applyPromo(ctx, r, val); err != nil {
			return b.fail(ctx, r, err)
		}
		return nil
	case "paid":
		id, _ := strconv.ParseInt(val, 10, 64)
		return b.showPaid(ctx, r, id)
	case "web":
		return b.showWebLogin(ctx, r, val)
	case "link":
		return b.showLink(ctx, r, val)
	case "g":
		return b.claimGift(ctx, r, val)
	}
	return b.startMenu(ctx, r)
}

// startArg разбирает параметр /start: ref_<код>, promo_<код>, g_<код подарка>, c_<код кампании>, paid_<число>,
// web_<nonce> или link_<nonce>.
// Это чужой ввод: всё, что не подходит под эти виды, игнорируется.
func startArg(arg string) (kind, val string) {
	if arg == "" || len(arg) > maxStartArg {
		return "", ""
	}
	kind, val, ok := strings.Cut(arg, "_")
	if (kind == "web" || kind == "link") && ok && word(val, 1, 60, true) { // nonce входа и привязки длиннее обычных кодов
		return kind, val
	}
	if !ok || !word(val, 1, 32, true) {
		return "", ""
	}
	switch kind {
	case "ref", "promo", "g", "c":
		return kind, val
	case "paid":
		if n, err := strconv.ParseInt(val, 10, 64); err == nil && n > 0 {
			return kind, val
		}
	}
	return "", ""
}

// refFromStart достаёт реферальный код из текста «/start ref_…». Пусто, если его нет.
func refFromStart(text string) string {
	cmd, arg, ok := command(text)
	if !ok || cmd != "start" {
		return ""
	}
	if kind, val := startArg(arg); kind == "ref" {
		return val
	}
	return ""
}

// campaignFromStart достаёт код кампании из текста «/start c_…». Пусто, если его нет.
func campaignFromStart(text string) string {
	cmd, arg, ok := command(text)
	if !ok || cmd != "start" {
		return ""
	}
	if kind, val := startArg(arg); kind == "c" {
		return val
	}
	return ""
}
