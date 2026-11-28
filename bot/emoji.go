package bot

import (
	"errors"
	"strings"

	"github.com/bini69-oi/worker/settings"
	"github.com/bini69-oi/worker/texts"
)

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
	for _, p := range emojiPairs(raw) {
		if p[0] == key {
			return p[1]
		}
	}
	return ""
}

// checkButtonEmoji проверяет настройку: ключи это тексты кнопок (btn.*), id это число из цифр, повторов нет.
// Опечатка не молчит: значок просто не появился бы, а админ не понял бы почему.
func checkButtonEmoji(v string) error {
	if strings.TrimSpace(v) == "" {
		return nil
	}
	bad := errors.New("формат: ключ кнопки и id через равно, пары через запятую, пример btn.buy=5368324170671202286")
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
		if !strings.HasPrefix(p[0], "btn.") || !known[p[0]] {
			return errors.New("нет кнопки с ключом " + p[0] + ": ключи вида btn.buy берутся из раздела «Тексты»")
		}
		if seen[p[0]] {
			return errors.New("кнопка " + p[0] + " повторяется")
		}
		seen[p[0]] = true
		if len(p[1]) > 32 || strings.Trim(p[1], "0123456789") != "" {
			return bad
		}
	}
	return nil
}
