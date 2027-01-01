package bot

import "github.com/32-Enterprise/worker/core"

// parents это карта «экран → действие экрана, с которого на него пришли». По ней кнопка «← Назад» ведёт на шаг
// назад по пути, а не в меню. Родитель меню (m) даёт кнопку «← Меню». Экран, которого здесь нет, кнопку «Назад»
// не получит: up на нём падает, а тест сверяет каждый вызов up с картой.
var parents = map[string]string{
	"sub":            "m",
	"connect":        "m",
	"devices":        "sub",
	"auto":           "sub",
	"recurring":      "auto",
	"addons_traffic": "sub",
	"addons_need":    "sub",
	"tariffs":        "m",
	"periods":        "buy",
	"confirm":        "bt",
	"stars_sub":      "bt",
	"bought":         "m",
	"balance":        "m",
	"ref":            "m",
	"withdraw_done":  "ref",
	"langs":          "m",
	"support":        "m",
	"paysupport":     "m",
	"topup":          "bal",
	"own_amount":     "tp",
	"gateways":       "tp",
	"invoice":        "m", // счёт уже выставлен: шаг назад выставил бы второй, поэтому сразу меню
	"consent":        "tp",
	"paid":           "m",
	"trial_channel":  "m",
	"trial_choose":   "m",
	"trial_tariffs":  "m", // при одном платном пробном «trial» снова открыл бы этот же экран
	"trial_periods":  "ptt",
	"trial_confirm":  "ptp",
	"gift_tariffs":   "m",
	"gift_periods":   "gf",
	"gift_confirm":   "gt",
	"gift_mine":      "gf",
	"gift_claimed":   "m",
	"page":           "m",
	"done":           "m", // итог без пути дальше: привязка, вход на сайт
}

// up это ряд с кнопкой шага назад с экрана screen. args это аргументы экрана-родителя, например тариф.
// Раздел родителя выключен (кассы под покупку при выключенном балансе): шаг назад ведёт в меню.
func (b *Bot) up(r *req, screen string, args ...any) []Button {
	act, ok := parents[screen]
	if !ok {
		panic("bot: у экрана нет родителя в parents: " + screen)
	}
	if act == "m" || !b.sectionOn(r, act) {
		return []Button{b.btn(r, "btn.menu", "m")}
	}
	if menuAct(act) && b.appMode(r) {
		args = append(args, noticeArg) // в режиме Mini App сюда пришли действием: шаг назад ведёт в раздел
	}
	return []Button{b.btn(r, "btn.back", data(act, args...))}
}

// sectionOn говорит, что раздел действия act включён. Действие выключенного раздела отвечает «раздел недоступен»
// (E1007), поэтому кнопки на него не ставятся. tp здесь это пополнение без суммы, оно в разделе баланса.
func (b *Bot) sectionOn(r *req, act string) bool {
	f := menuItems[act].feature
	if act == "tp" {
		f = core.FeatureBalance
	}
	return f == "" || b.feature(r, f)
}
