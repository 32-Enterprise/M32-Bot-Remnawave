package bot

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"

	"github.com/32-Enterprise/worker/texts"
)

// DesignButton это кнопка бота для раздела «Оформление»: ключ, текст на языке по умолчанию и запреты.
type DesignButton struct {
	Key, Text      string
	NoHide, NoIcon bool
}

// DesignItem это встроенный пункт главного меню и текст его кнопки.
type DesignItem struct {
	ID, Text string
}

// DesignButtons отдаёт все кнопки из текстов по порядку ключей.
func (b *Bot) DesignButtons() []DesignButton {
	r := &req{}
	var out []DesignButton
	for _, d := range texts.Defs() {
		if strings.HasPrefix(d.Key, "btn.") {
			out = append(out, DesignButton{Key: d.Key, Text: b.t(r, d.Key, nil), NoHide: noHide[d.Key], NoIcon: noIcon[d.Key]})
		}
	}
	slices.SortFunc(out, func(x, y DesignButton) int { return strings.Compare(x.Key, y.Key) })
	return out
}

// DesignItems отдаёт встроенные пункты меню по порядку имён.
func (b *Bot) DesignItems() []DesignItem {
	r := &req{}
	var out []DesignItem
	for _, id := range slices.Sorted(maps.Keys(menuItems)) {
		out = append(out, DesignItem{ID: id, Text: b.t(r, menuItems[id].key, nil)})
	}
	return out
}

// DesignLooks отдаёт оформление кнопок вместе со значками из устаревшей bot.button_emoji: раздел сохраняет его
// в bot.buttons и очищает старую настройку, так значки переезжают без потерь.
func (b *Bot) DesignLooks() string {
	m, err := parseButtons(b.cfg.String("bot.buttons"))
	if err != nil {
		m = map[string]buttonLook{}
	}
	for _, p := range emojiPairs(b.cfg.String("bot.button_emoji")) {
		if l := m[p[0]]; l.Icon == "" && !noIcon[p[0]] {
			l.Icon = p[1]
			m[p[0]] = l
		}
	}
	if len(m) == 0 {
		return ""
	}
	raw, err := json.Marshal(m)
	if err != nil {
		return ""
	}
	return string(raw)
}

// DesignSaved отдаёт сохранённые раскладку и свои пункты меню и говорит, задана ли устаревшая bot.button_emoji.
func (b *Bot) DesignSaved() (menu, custom string, legacy bool) {
	return b.cfg.String("bot.menu"), b.cfg.String("bot.custom"), strings.TrimSpace(b.cfg.String("bot.button_emoji")) != ""
}

// DesignLimits это пределы конструктора меню: рядов, кнопок в ряду, своих пунктов, длины текста кнопки, заголовка
// и текста страницы, ссылки. Те же числа проверяют checkMenu и checkCustom.
type DesignLimits struct {
	MenuRows, MenuInRow, Custom, CustomText, PageTitle, PageBody, CustomURL int
}

// DesignDefaultMenu отдаёт копию меню без раскладки владельца.
func (b *Bot) DesignDefaultMenu() [][]string {
	out := make([][]string, len(defaultMenu))
	for i, row := range defaultMenu {
		out[i] = slices.Clone(row)
	}
	return out
}

// DesignLimits отдаёт пределы конструктора меню.
func (b *Bot) DesignLimits() DesignLimits {
	return DesignLimits{MenuRows: maxMenuRows, MenuInRow: maxMenuInRow, Custom: maxCustom, CustomText: maxCustomText,
		PageTitle: maxPageTitle, PageBody: maxPageBody, CustomURL: maxCustomURL}
}
