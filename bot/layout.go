package bot

import (
	"encoding/json"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/settings"
)

// Пределы раскладки меню и своих пунктов.
const (
	maxMenuRows   = 12
	maxMenuInRow  = 3
	maxCustom     = 10
	maxCustomText = 40
	maxPageTitle  = 64
	maxPageBody   = 3000
	maxCustomURL  = 512
)

// customPrefix отличает свой пункт в раскладке: c:1 это пункт с id 1 из bot.custom.
const customPrefix = "c:"

// menuItems это встроенные пункты меню: ключ текста кнопки и раздел, без которого пункт не показывается.
// Имя пункта совпадает с действием кнопки. Пункт app не действие, а кнопка web_app на Mini App.
var menuItems = map[string]struct{ key, feature string }{
	"trial": {"btn.trial", ""},
	"sub":   {"btn.sub", ""},
	"con":   {"btn.connect", ""},
	"buy":   {"btn.buy", ""},
	"bal":   {"btn.balance", core.FeatureBalance},
	"ref":   {"btn.ref", core.FeatureReferrals},
	"promo": {"btn.promo", core.FeaturePromo},
	"help":  {"btn.support", core.FeatureSupport},
	"gf":    {"btn.gift", core.FeatureGifts},
	"lang":  {"btn.lang", core.FeatureLang},
	"app":   {"btn.app", core.FeatureApp},
}

// defaultMenu это меню без раскладки владельца.
var defaultMenu = [][]string{{"trial"}, {"sub", "con"}, {"buy", "bal"}, {"ref", "promo"}, {"help", "gf"}, {"lang"}}

// customItem это свой пункт меню: ссылка или текстовая страница.
type customItem struct {
	ID    int    `json:"id"`
	Text  string `json:"text"`
	Emoji string `json:"emoji,omitempty"`
	Style string `json:"style,omitempty"`
	URL   string `json:"url,omitempty"`
	Title string `json:"title,omitempty"`
	Body  string `json:"body,omitempty"`
}

func init() {
	settings.SetCheck("bot.menu", checkMenu)
	settings.SetCheck("bot.custom", checkCustom)
}

func strictJSON(raw string, v any) error {
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

// parseMenu разбирает раскладку. Пусто или ошибка: меню как было.
func parseMenu(raw string) [][]string {
	var rows [][]string
	if strings.TrimSpace(raw) == "" || strictJSON(raw, &rows) != nil {
		return defaultMenu
	}
	return rows
}

// checkMenu проверяет раскладку при записи: ряды по 1-3 известных пункта, есть «Купить» и «Моя подписка», без повторов.
func checkMenu(v string) *settings.Hint {
	if strings.TrimSpace(v) == "" {
		return nil
	}
	var rows [][]string
	if strictJSON(v, &rows) != nil {
		return settings.Bad(`формат: [["sub","buy"],["con"],["c:1"]], пусто: меню как было`)
	}
	if len(rows) > maxMenuRows {
		return settings.Bad("рядов не больше 12")
	}
	seen := map[string]bool{}
	for _, row := range rows {
		if len(row) == 0 || len(row) > maxMenuInRow {
			return settings.Bad("в ряду от 1 до 3 кнопок")
		}
		for _, it := range row {
			if !knownItem(it) {
				return settings.Bad("пункт не найден: встроенные sub, con, buy, bal, ref, promo, help, gf, lang, trial, app, свои c:1 … c:10")
			}
			if seen[it] {
				return settings.Bad("пункт повторяется: каждый пункт в меню один раз")
			}
			seen[it] = true
		}
	}
	if !seen["buy"] || !seen["sub"] {
		return settings.Bad("в меню нужны «Купить» (buy) и «Моя подписка» (sub): без них абонент не купит и не подключится")
	}
	return nil
}

func knownItem(it string) bool {
	if _, ok := menuItems[it]; ok {
		return true
	}
	id, ok := customID(it)
	return ok && id >= 1 && id <= maxCustom
}

// customID достаёт id своего пункта из c:N.
func customID(it string) (int, bool) {
	s, ok := strings.CutPrefix(it, customPrefix)
	if !ok || s == "" || len(s) > 2 || strings.Trim(s, "0123456789") != "" {
		return 0, false
	}
	n, err := strconv.Atoi(s)
	return n, err == nil
}

// parseCustom разбирает свои пункты по id. Ошибка: своих пунктов нет.
func parseCustom(raw string) map[int]customItem {
	var items []customItem
	out := map[int]customItem{}
	if strings.TrimSpace(raw) == "" || strictJSON(raw, &items) != nil {
		return out
	}
	for _, it := range items {
		out[it.ID] = it
	}
	return out
}

// checkCustom проверяет свои пункты при записи: id 1-10 без повторов, текст кнопки, ровно одно из ссылки и страницы.
func checkCustom(v string) *settings.Hint {
	if strings.TrimSpace(v) == "" {
		return nil
	}
	var items []customItem
	if strictJSON(v, &items) != nil {
		return settings.Bad(`формат: [{"id":1,"text":"Канал","url":"https://t.me/..."},{"id":2,"text":"Правила","title":"Правила","body":"текст"}]`)
	}
	if len(items) > maxCustom {
		return settings.Bad("своих пунктов не больше 10")
	}
	seen := map[int]bool{}
	for _, it := range items {
		if h := checkCustomItem(it); h != nil {
			return h
		}
		if seen[it.ID] {
			return settings.Bad("id повторяется: у каждого пункта свой")
		}
		seen[it.ID] = true
	}
	return nil
}

func checkCustomItem(it customItem) *settings.Hint {
	page := it.Title != "" || it.Body != ""
	switch {
	case it.ID < 1 || it.ID > maxCustom:
		return settings.Bad("id от 1 до 10")
	case strings.TrimSpace(it.Text) == "" || utf8.RuneCountInString(it.Text) > maxCustomText:
		return settings.Bad("текст кнопки от 1 до 40 символов")
	case !goodEmoji(it.Emoji) || it.Emoji == "-":
		return settings.Bad("эмодзи: один-два значка без букв и цифр")
	case !styles[it.Style]:
		return settings.Bad("цвет: primary (синий), success (зелёный), danger (красный) или пусто")
	case (it.URL != "") == page:
		return settings.Bad("у пункта ровно одно: ссылка или страница (заголовок и текст)")
	case it.URL != "" && !goodURL(it.URL):
		return settings.Bad("ссылка только https:// или t.me/, без пробелов")
	case page && (strings.TrimSpace(it.Title) == "" || utf8.RuneCountInString(it.Title) > maxPageTitle):
		return settings.Bad("заголовок страницы от 1 до 64 символов")
	case page && (strings.TrimSpace(it.Body) == "" || utf8.RuneCountInString(it.Body) > maxPageBody):
		return settings.Bad("текст страницы от 1 до 3000 символов")
	}
	return nil
}

func goodURL(u string) bool {
	if len(u) > maxCustomURL || strings.ContainsAny(u, " \t\n\r<>\"") {
		return false
	}
	rest, ok := strings.CutPrefix(fullURL(u), "https://")
	return ok && rest != "" && rest[0] != '/'
}

// fullURL дописывает https:// к ссылке вида t.me/...: Telegram принимает в кнопке только полный адрес.
func fullURL(u string) string {
	if strings.HasPrefix(u, "t.me/") {
		return "https://" + u
	}
	return u
}

// menuRows собирает кнопки меню по раскладке: неположенный пункт пропадает, пустой ряд пропадает в разметке.
func (b *Bot) menuRows(r *req, hasSub bool) [][]Button {
	custom := parseCustom(b.setting(r, "bot.custom"))
	var out [][]Button
	for _, row := range parseMenu(b.setting(r, "bot.menu")) {
		var bs []Button
		for _, it := range row {
			if bt, ok := b.menuItem(r, it, hasSub, custom); ok {
				bs = append(bs, bt)
			}
		}
		if len(bs) > 0 {
			out = append(out, bs)
		}
	}
	return out
}

func (b *Bot) menuItem(r *req, it string, hasSub bool, custom map[int]customItem) (Button, bool) {
	if id, ok := customID(it); ok {
		c, ok := custom[id]
		if !ok {
			return Button{}, false
		}
		bt := Button{Text: c.Text, Style: c.Style}
		if c.Emoji != "" {
			bt.Text = c.Emoji + " " + c.Text
		}
		if c.URL != "" {
			bt.URL = fullURL(c.URL)
		} else {
			bt.Data = data("pg", id)
		}
		return bt, true
	}
	m, ok := menuItems[it]
	switch {
	case !ok, m.feature != "" && !b.feature(r, m.feature):
		return Button{}, false
	case it == "trial" && (!b.trialOpen(r, hasSub) || !b.feature(r, core.FeatureTrial) && !b.paidTrialOn()):
		return Button{}, false
	case it == "lang" && len(b.tx.Langs()) < 2:
		return Button{}, false
	case it == "app" && (!b.webAppOK() || b.appMode(r)): // в режиме Mini App меню нет, а без https кнопку не примет Telegram
		return Button{}, false
	}
	bt := b.btn(r, m.key, it)
	switch it {
	case "app":
		bt.Data, bt.WebApp = "", b.miniAppURL()
	case "trial", "buy":
		bt = bt.as(stylePay)
	case "sub":
		bt = bt.as(styleMain)
	}
	return bt, true
}

// paidTrialOn говорит, продаётся ли платный пробный: он показывается и при выключенном бесплатном.
func (b *Bot) paidTrialOn() bool {
	_, paid := b.core.PaidTrial()
	return paid
}
