package bot

import (
	"context"
	"errors"
	"html"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/settings"
	"github.com/32-Enterprise/worker/tg"
)

func init() {
	// Тему «Безопасность» выключить нельзя: о входах и смене ключей владелец узнаёт всегда.
	settings.SetCheck("notify.security", func(v string) *settings.Hint {
		if v != "true" {
			return settings.Bad("тему безопасности выключить нельзя")
		}
		return nil
	})
}

var _ core.Notifier = (*Bot)(nil)

// moneyVars это подстановки, в которых ядро передаёт копейки: бот пишет их рублями. want и got это ожидаемая и
// пришедшая сумма в тревоге о неверной сумме, was прежняя цена. Сумму не в рублях ядро шлёт готовой строкой с кодом
// валюты, её бот не трогает.
var moneyVars = map[string]bool{"amount": true, "missing": true, "revenue": true, "was": true, "want": true, "got": true}

// userButton это кнопка следующего шага под уведомлением абоненту: куда ведёт и какой текст. Уведомление без
// кнопки тест пропускает, только если оно в списке noticeNoButton с причиной.
var userButton = map[string][2]string{
	"notify.remind":                  {"btn.extend", "buy"},
	"notify.expired":                 {"btn.extend", "buy"},
	"notify.expired_grace":           {"btn.extend", "buy"},
	"notify.grace_started":           {"btn.extend", "buy"},
	"notify.grace_remind":            {"btn.extend", "buy"},
	"notify.recurring_failed":        {"btn.extend", "buy"},
	"notify.autorenew_off":           {"btn.extend", "buy"},
	"notify.bought":                  {"btn.connect", "con"},
	"notify.not_connected":           {"btn.connect", "con"},
	"notify.topup":                   {"btn.balance", "bal"},
	"notify.refunded":                {"btn.balance", "bal"},
	"notify.pay_review":              {"btn.balance", "bal"},
	"notify.autorenew_ok":            {"btn.sub", "sub"},
	"notify.traffic_limited":         {"btn.sub", "sub"},
	"notify.autorenew_fail":          {"btn.topup", "tp"},
	"notify.pay_expired":             {"btn.topup", "tp"},
	"notify.ref_bonus":               {"btn.ref", "ref"},
	"notify.withdraw_paid":           {"btn.ref", "ref"},
	"notify.withdraw_rejected":       {"btn.ref", "ref"},
	"notify.ref_days":                {"btn.sub", "sub"},
	"notify.recurring_on":            {"btn.autopay", "rec"},
	"notify.recurring_ok":            {"btn.sub", "sub"},
	"notify.recurring_retry":         {"btn.topup", "tp"},
	"notify.recurring_paused_fails":  {"btn.extend", "buy"},
	"notify.recurring_paused_price":  {"btn.autopay_confirm", "rec"},
	"notify.recurring_paused_tariff": {"btn.autopay_confirm", "rec"},
	"notify.after_trial":             {"btn.sub", "sub"},
	"notify.after_trial_unavailable": {"btn.choose_tariff", "buy"},
	"notify.plan_dropped":            {"btn.balance", "bal"},
	"notify.gift_refunded":           {"btn.balance", "bal"},
	"notify.gift_closed_rest":        {"btn.balance", "bal"},
	"notify.gift_plan_dropped":       {"btn.buy", "buy"},
	"notify.price_changed":           {"btn.buy", "buy"},
	"notify.plan_closed_rest":        {"btn.balance", "bal"},
	"notify.bought_queued":           {"btn.sub", "sub"},
	"notify.plan_started":            {"btn.sub", "sub"},
	"notify.recurring_not_saved":     {"btn.topup", "tp"},
	"notify.recurring_off_admin":     {"btn.sub", "sub"},
	"notify.recurring_off_gateway":   {"btn.sub", "sub"},
	"notify.recurring_past_due":      {"btn.extend", "buy"},
	"notify.recurring_sub_covered":   {"btn.balance", "bal"},
	"notify.recurring_sub_stray":     {"btn.balance", "bal"},
	"notify.stars_sub_twice":         {"btn.balance", "bal"},
	"notify.stars_no_devices":        {"btn.sub", "sub"},
	"notify.trial_ending":            {"btn.buy", "buy"},
	"notify.trial_expired":           {"btn.buy", "buy"},
	"notify.trial_traffic":           {"btn.buy", "buy"},
}

// noticeHelp это уведомления, под которыми рядом с кнопкой шага стоит «Поддержка»: абонент мог застрять на настройке.
var noticeHelp = map[string]bool{"notify.not_connected": true}

// User шлёт уведомление абоненту новым сообщением, экран не трогает. Чат задачи (Telegram, который был у аккаунта
// при его смене) важнее нынешнего Telegram абонента. Абонент заблокировал бота или чата с ботом у него нет (не
// нажимал «Старт»): отметка «недоступен», задача считается выполненной, чтобы очередь не повторяла её впустую.
// Отметку снимает его следующее сообщение боту. Недоступен прежний чат: задача выполнена без отметки.
func (b *Bot) User(ctx context.Context, n core.NotifyTask) error {
	ctx = tg.NoWait(ctx)
	u, err := b.core.User(ctx, n.UserID)
	if err != nil {
		return err
	}
	chat := u.TgID
	if n.TgID != 0 {
		chat = n.TgID
	}
	if chat == 0 {
		return nil // абонент без Telegram получает письмо, бот ему не пишет
	}
	r := &req{user: u, lang: u.Lang}
	key := n.Key
	if key == "notify.expired" && n.Vars["after_grace"] == "1" {
		key = "notify.expired_grace"
	}
	// Уведомление это письмо: суть заголовком, что сделать абзацами, дата мелкой подписью внизу (noticeBlocks).
	s := Screen{Blocks: noticeBlocks(b.t(r, key, b.datesFmt(r, moneyFmt(n.Vars))))}
	if btn, ok := userButton[key]; ok {
		row := []Button{b.noticeButton(r, btn[0], btn[1])}
		if noticeHelp[key] {
			help, err := b.helpButton(ctx, r)
			if err != nil {
				return err
			}
			row = append(row, help)
		}
		s.Rows = [][]Button{row}
	}
	_, err = b.send(ctx, chat, s)
	var te *tg.Error
	if errors.As(err, &te) && (te.IsBlocked() || te.IsNoChat()) {
		if chat != u.TgID {
			return nil
		}
		return b.core.MarkUnreachable(ctx, u.ID)
	}
	return queueErr(err)
}

// queueErr отдаёт очереди ответ 429 как *core.RetryAfter: задача ждёт срок, который назвал Telegram. Методы
// очереди (User, Admin, Owner, Confirm) шлют в контексте tg.NoWait, и проход не ждёт этот срок внутри запроса.
func queueErr(err error) error {
	var te *tg.Error
	if errors.As(err, &te) && te.Code == 429 {
		return &core.RetryAfter{Seconds: te.RetryAfter}
	}
	return err
}

// appRoute это экран Mini App для действия кнопки уведомления. В режиме app кнопка открывает его сразу, абонент
// не проходит через экран бота. Действия без своего экрана в Mini App (автоплатёж) здесь не перечислены.
var appRoute = map[string]string{
	"buy": "/buy",
	"con": "/connect",
	"sub": "/sub",
	"tp":  "/topup",
	"bal": "/history",
	"ref": "/ref",
}

// noticeButton это кнопка следующего шага под уведомлением, цветом по смыслу. В режиме app раздел с экраном в Mini App
// открывается кнопкой web_app на этот экран; остальное это действие бота, раздел меню с noticeArg, чтобы открылся
// сам раздел, а не экран «Открыть приложение». Раздел выключен (баланс, рефералы): уведомление без кнопки.
func (b *Bot) noticeButton(r *req, key, act string) Button {
	if !b.sectionOn(r, act) {
		return Button{}
	}
	style := styleMain
	if payAct[act] {
		style = stylePay
	}
	if route, ok := appRoute[act]; ok && b.appMode(r) {
		return Button{Key: key, Text: b.t(r, key, nil), WebApp: b.miniAppURL() + "#" + route}.as(style)
	}
	if menuAct(act) {
		act = data(act, noticeArg)
	}
	return b.btn(r, key, act).as(style)
}

// payAct это действия, которые ведут к оплате: кнопка следующего шага у них зелёная, у остальных синяя.
var payAct = map[string]bool{"buy": true, "tp": true}

// moneyFmt переписывает копейки в рубли в подстановках.
func moneyFmt(vars map[string]string) map[string]string {
	out := make(map[string]string, len(vars))
	for k, v := range vars {
		if moneyVars[k] {
			if kop, ok := parseInt(v); ok {
				v = money(kop)
			}
		}
		out[k] = v
	}
	return out
}

// mention это ссылка на абонента: по ней админ открывает его профиль в Telegram.
func mention(u core.User) string {
	if u.TgID == 0 { // абонент без Telegram: ссылки на профиль нет, он подписан почтовым именем, как в панели
		return html.EscapeString(core.MailName(u.ID))
	}
	name := u.Username
	if name == "" {
		name = "id" + itoa(u.TgID)
	} else {
		name = "@" + name
	}
	return `<a href="tg://user?id=` + itoa(u.TgID) + `">` + html.EscapeString(name) + `</a>`
}
