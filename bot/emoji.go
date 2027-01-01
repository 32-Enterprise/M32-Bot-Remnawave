package bot

import (
	"context"
	"errors"
	"strings"
	"sync"

	"github.com/32-Enterprise/worker/settings"
	"github.com/32-Enterprise/worker/texts"
	"github.com/32-Enterprise/worker/tg"
)

// noIcon это кнопки, которым значок не ставится никогда: подтверждения, вход, бан и дни от админа. Опасное
// действие должно читаться по тексту, а отказ Telegram от значка не должен задерживать подтверждение входа.
var noIcon = map[string]bool{"btn.yes": true, "btn.no": true, "btn.not_me": true, "btn.ban": true, "btn.unban": true, "btn.days7": true}

// maxEmojiPairs это предел пар в настройке bot.button_emoji.
const maxEmojiPairs = 60

func init() { settings.SetCheck("bot.button_emoji", checkButtonEmoji) }

// emojiPairs разбирает «btn.buy=123, btn.trial=456» в пары ключ, id. Запятая и перевод строки равнозначны.
// Что не разобралось, пропускается: проверка при записи настройки такого не пропустит.
func emojiPairs(raw string) [][2]string {
	var out [][2]string
	for _, item := range strings.FieldsFunc(raw, func(r rune) bool { return r == ',' || r == '\n' }) {
		key, id, ok := strings.Cut(item, "=")
		if key, id = strings.TrimSpace(key), strings.TrimSpace(id); ok && key != "" && id != "" {
			out = append(out, [2]string{key, id})
		}
	}
	return out
}

// buttonEmoji отдаёт id значка кнопки с ключом текста key. Нет в настройке: пусто.
func buttonEmoji(raw, key string) string {
	if raw == "" {
		return ""
	}
	if noIcon[key] {
		return ""
	}
	for _, p := range emojiPairs(raw) {
		if p[0] == key {
			return p[1]
		}
	}
	return ""
}

// checkButtonEmoji проверяет настройку: ключи это тексты кнопок (btn.*), id это число из цифр, повторов нет.
// Опечатка не молчит: значок просто не появился бы, а админ не понял бы почему.
func checkButtonEmoji(v string) *settings.Hint {
	if strings.TrimSpace(v) == "" {
		return nil
	}
	bad := settings.Bad("формат: ключ кнопки и id через равно, пары через запятую, пример btn.buy=5368324170671202286")
	items := strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == '\n' })
	pairs := emojiPairs(v)
	if len(items) != len(pairs) || len(pairs) > maxEmojiPairs {
		return bad
	}
	known := map[string]bool{}
	for _, d := range texts.Defs() {
		known[d.Key] = true
	}
	seen := map[string]bool{}
	for _, p := range pairs {
		if noIcon[p[0]] {
			return settings.Bad("подтверждения и опасные действия идут без значков")
		}
		if !strings.HasPrefix(p[0], "btn.") || !known[p[0]] {
			return settings.Bad("ключ не кнопка: ключи вида btn.buy берутся из раздела «Тексты»")
		}
		if seen[p[0]] {
			return settings.Bad("кнопка повторяется: у каждой кнопки один значок")
		}
		seen[p[0]] = true
		if len(p[1]) > 32 || strings.Trim(p[1], "0123456789") != "" {
			return bad
		}
	}
	return nil
}

// iconGuard это единое место запасного пути для значков: любая отправка и правка с клавиатурой, которую
// Telegram отклонил ответом 400, повторяется без значков. Отказ запоминается до смены настройки, только если без
// значков Telegram запрос принял, поэтому следующие экраны уходят сразу без значков одним запросом. Повтор тоже
// не прошёл: дело не в значках (чата с ботом нет, file_id чужой), и значки у всех остаются.
type iconGuard struct {
	API
	raw func() string // текущее значение bot.button_emoji

	mu       sync.Mutex
	rejected string // значение настройки, которое Telegram не принял
	failed   bool
}

// skip говорит, что при нынешней настройке значки слать нельзя.
func (g *iconGuard) skip() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.failed && g.rejected == g.raw()
}

// rejectIf запоминает отказ значков, если запрос без них прошёл (или правка совпала с тем, что уже показано),
// и отдаёт ошибку повтора.
func (g *iconGuard) rejectIf(err error) error {
	var te *tg.Error
	if err != nil && (!errors.As(err, &te) || !te.IsNotModified()) {
		return err
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.failed, g.rejected = true, g.raw()
	return err
}

// rejectedIcons говорит, что ответ Telegram 400 относится к клавиатуре со значками.
func rejectedIcons(err error, m *tg.InlineKeyboardMarkup) bool {
	var te *tg.Error
	return errors.As(err, &te) && te.Code == 400 && hasIcons(m) && !te.IsNotModified() && !te.IsNotFound()
}

func hasIcons(m *tg.InlineKeyboardMarkup) bool {
	if m == nil {
		return false
	}
	for _, row := range m.InlineKeyboard {
		for _, b := range row {
			if b.IconCustomEmojiID != "" {
				return true
			}
		}
	}
	return false
}

// withoutIcons копирует клавиатуру без значков.
func withoutIcons(m *tg.InlineKeyboardMarkup) *tg.InlineKeyboardMarkup {
	if m == nil {
		return nil
	}
	out := &tg.InlineKeyboardMarkup{InlineKeyboard: make([][]tg.InlineKeyboardButton, len(m.InlineKeyboard))}
	for i, row := range m.InlineKeyboard {
		out.InlineKeyboard[i] = make([]tg.InlineKeyboardButton, len(row))
		for j, b := range row {
			b.IconCustomEmojiID = ""
			out.InlineKeyboard[i][j] = b
		}
	}
	return out
}

func (g *iconGuard) SendMessage(ctx context.Context, p tg.SendParams) (tg.Message, error) {
	if g.skip() {
		p.Markup = withoutIcons(p.Markup)
	}
	m, err := g.API.SendMessage(ctx, p)
	if rejectedIcons(err, p.Markup) {
		p.Markup = withoutIcons(p.Markup)
		m, err = g.API.SendMessage(ctx, p)
		return m, g.rejectIf(err)
	}
	return m, err
}

func (g *iconGuard) SendRichMessage(ctx context.Context, p tg.RichParams) (tg.Message, error) {
	if g.skip() {
		p.Markup = withoutIcons(p.Markup)
	}
	m, err := g.API.SendRichMessage(ctx, p)
	if rejectedIcons(err, p.Markup) {
		p.Markup = withoutIcons(p.Markup)
		m, err = g.API.SendRichMessage(ctx, p)
		return m, g.rejectIf(err)
	}
	return m, err
}

func (g *iconGuard) EditMessageText(ctx context.Context, p tg.EditParams) error {
	if g.skip() {
		p.Markup = withoutIcons(p.Markup)
	}
	err := g.API.EditMessageText(ctx, p)
	if rejectedIcons(err, p.Markup) {
		p.Markup = withoutIcons(p.Markup)
		return g.rejectIf(g.API.EditMessageText(ctx, p))
	}
	return err
}

func (g *iconGuard) EditMessageReplyMarkup(ctx context.Context, chatID int64, messageID int, m *tg.InlineKeyboardMarkup) error {
	if g.skip() {
		m = withoutIcons(m)
	}
	err := g.API.EditMessageReplyMarkup(ctx, chatID, messageID, m)
	if rejectedIcons(err, m) {
		return g.rejectIf(g.API.EditMessageReplyMarkup(ctx, chatID, messageID, withoutIcons(m)))
	}
	return err
}
