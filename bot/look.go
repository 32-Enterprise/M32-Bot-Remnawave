package bot

import (
	"encoding/json"
	"html"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/32-Enterprise/worker/settings"
	"github.com/32-Enterprise/worker/texts"
)

// buttonLook это оформление одной кнопки владельцем: обычный эмодзи вместо эмодзи из текста («-» убирает его),
// Premium-эмодзи по id, цвет и «скрыть». Пустое поле: как в тексте и как задал экран.
type buttonLook struct {
	Emoji string `json:"emoji,omitempty"`
	Icon  string `json:"icon,omitempty"`
	Style string `json:"style,omitempty"`
	Hide  bool   `json:"hide,omitempty"`
}

// maxButtonLooks это предел записей в настройке bot.buttons.
const maxButtonLooks = 200

// maxEmojiBytes это предел обычного эмодзи кнопки: два эмодзи с модификаторами помещаются.
const maxEmojiBytes = 16

// noHide это кнопки, которые скрыть нельзя: без них абонент застрянет или не подтвердит действие.
var noHide = map[string]bool{"btn.yes": true, "btn.no": true, "btn.not_me": true, "btn.ban": true, "btn.unban": true,
	"btn.days7": true, "btn.back": true, "btn.menu": true, "btn.cancel": true,
	"btn.open_app": true} // в режиме Mini App без неё абонент не попадёт в приложение

var styles = map[string]bool{"": true, styleMain: true, stylePay: true, styleDanger: true}

func init() { settings.SetCheck("bot.buttons", checkButtons) }

// parseButtons разбирает bot.buttons. Неизвестное поле это ошибка: опечатка в «hide» не должна молча не скрыть.
func parseButtons(raw string) (map[string]buttonLook, error) {
	out := map[string]buttonLook{}
	if strings.TrimSpace(raw) == "" {
		return out, nil
	}
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&out); err != nil {
		return nil, err
	}
	return out, nil
}

// checkButtons проверяет bot.buttons при записи: ключи это кнопки из текстов, цвет из списка, id из цифр,
// эмодзи без букв и разметки, нескрываемые не скрыты, подтверждения без значков.
func checkButtons(v string) *settings.Hint {
	looks, err := parseButtons(v)
	if err != nil {
		return settings.Bad(`формат: {"btn.buy": {"emoji": "🛒", "icon": "5368324170671202286", "style": "success", "hide": false}}`)
	}
	if len(looks) > maxButtonLooks || strings.Count(v, `"btn.`) > maxButtonLooks {
		return settings.Bad("слишком много кнопок в настройке")
	}
	known := map[string]bool{}
	for _, d := range texts.Defs() {
		known[d.Key] = true
	}
	for key, l := range looks {
		switch {
		case !strings.HasPrefix(key, "btn.") || !known[key]:
			return settings.Bad("ключ не кнопка: ключи вида btn.buy берутся из раздела «Тексты»")
		case !styles[l.Style]:
			return settings.Bad("цвет: primary (синий), success (зелёный), danger (красный) или пусто")
		case l.Icon != "" && (len(l.Icon) > 32 || strings.Trim(l.Icon, "0123456789") != ""):
			return settings.Bad("id Premium-эмодзи состоит из цифр")
		case l.Icon != "" && noIcon[key]:
			return settings.Bad("подтверждения и опасные действия идут без значков")
		case l.Hide && noHide[key]:
			return settings.Bad("эту кнопку скрыть нельзя: без неё абонент застрянет или не подтвердит действие")
		case !goodEmoji(l.Emoji):
			return settings.Bad("эмодзи: один-два значка без букв и цифр, «-» убирает эмодзи из текста")
		}
	}
	return nil
}

func goodEmoji(e string) bool {
	if e == "" || e == "-" {
		return true
	}
	if len(e) > maxEmojiBytes || !utf8.ValidString(e) || strings.ContainsAny(e, "<>&\"' \t\n") {
		return false
	}
	for _, r := range e {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

// looks это разобранная bot.buttons с кэшем по значению: разбор раз на изменение настройки, а не на экран.
type looks struct {
	mu  sync.Mutex
	raw string
	m   map[string]buttonLook
}

func (l *looks) get(raw string) map[string]buttonLook {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.m == nil || raw != l.raw {
		m, err := parseButtons(raw)
		if err != nil {
			m = map[string]buttonLook{} // проверка при записи такого не пропустит, но вид не должен падать
		}
		l.raw, l.m = raw, m
	}
	return l.m
}

// dress накладывает оформление владельца на кнопки экрана. Экран о нём не знает: цвет по смыслу задал экран,
// цвет владельца важнее, скрытая кнопка становится пустой и пропадает из клавиатуры.
func (b *Bot) dress(r *req, s Screen) Screen {
	s = b.markActs(r, s)
	m := b.looks.get(b.setting(r, "bot.buttons"))
	old := b.cfg.String("bot.button_emoji")
	rows := make([][]Button, len(s.Rows))
	for i, row := range s.Rows {
		rows[i] = make([]Button, len(row))
		for j, bt := range row {
			rows[i][j] = dressButton(bt, m[bt.Key], old)
		}
	}
	s.Rows = rows
	return s
}

func dressButton(bt Button, l buttonLook, old string) Button {
	if bt.Key == "" {
		return bt
	}
	// Текст кнопки из текстов бота: тексты в HTML, а кнопка в Telegram простой текст. Подстановки (название
	// приложения, кассы, тарифа) t экранирует для HTML, без обратного шага в кнопке было бы &lt; и &amp;.
	bt.Text = html.UnescapeString(bt.Text)
	if l.Hide && !noHide[bt.Key] {
		return Button{}
	}
	if l.Emoji != "" {
		bt.Text = swapEmoji(bt.Text, l.Emoji)
	}
	if l.Style != "" {
		bt.Style = l.Style
	}
	bt.Emoji = l.Icon
	if bt.Emoji == "" {
		bt.Emoji = buttonEmoji(old, bt.Key)
	}
	if noIcon[bt.Key] {
		bt.Emoji = ""
	}
	return bt
}

// swapEmoji меняет эмодзи в начале текста кнопки на e, «-» убирает его. Текст без эмодзи получает e впереди.
func swapEmoji(text, e string) string {
	rest := text
	if first, after, ok := strings.Cut(text, " "); ok && goodEmoji(first) && first != "-" {
		rest = after
	}
	if e == "-" {
		return rest
	}
	return e + " " + rest
}
