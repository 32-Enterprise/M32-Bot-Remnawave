package texts

import (
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

// Тексты абоненту пишутся словами, без значков: ни эмодзи в начале сообщения или кнопки, ни внутри, ни стрелок.
// Вес и цвет кнопке даёт style экрана, значок владелец ставит сам в «Оформлении» (Premium-эмодзи или эмодзи кнопки).
// Раньше здесь был словарь «один смысл, один эмодзи»: эмодзи-приставки на каждом тексте читались как шаблон, их убрали.

// emojis отдаёт эмодзи текста по порядку, без вариационного селектора U+FE0F.
func emojis(s string) []string {
	rs := []rune(s)
	var out []string
	for i, r := range rs {
		if r == 0xFE0F || r == 0x200D {
			continue
		}
		next := i+1 < len(rs) && rs[i+1] == 0xFE0F
		if r >= 0x1F000 && r <= 0x1FAFF || r >= 0x2600 && r <= 0x27BF || r >= 0x2300 && r <= 0x23FF ||
			r >= 0x2B00 && r <= 0x2BFF || next {
			out = append(out, string(r))
		}
	}
	return out
}

func TestEmojis(t *testing.T) {
	for in, want := range map[string]int{"✅ Готово": 1, "↩️ Вернуть": 1, "🎁 и 🎉": 2, "Без значков, 100 ₽ и −20%": 0} {
		if got := len(emojis(in)); got != want {
			t.Errorf("%q: эмодзи %d, ждали %d", in, got, want)
		}
	}
}

func TestNoEmojiForSubscriber(t *testing.T) {
	for _, d := range defs {
		if !forSubscriber(d.Key) {
			continue
		}
		for _, s := range []string{d.Default, d.En} {
			if e := emojis(s); len(e) > 0 {
				t.Errorf("%s: эмодзи %v в %q, текст абоненту пишется без значков", d.Key, e, s)
			}
			if strings.ContainsAny(s, "←→↩↪⬅➡•·") {
				t.Errorf("%s: стрелка или точка-разделитель в %q", d.Key, s)
			}
		}
	}
}

// firstVisible отдаёт первый знак, который видит абонент: без разметки и пробелов в начале.
func firstVisible(s string) (rune, bool) {
	s = strings.TrimLeft(htmlTag.ReplaceAllString(s, ""), " \n")
	if s == "" {
		return 0, false
	}
	r, _ := utf8.DecodeRuneInString(s)
	return r, true
}

// Сообщение и кнопка не начинаются со значка. Так новый текст с приставкой вроде «✓», «➜» или «★», которой нет
// в диапазонах эмодзи, тоже не пройдёт. Плюс и минус это знаки числа («+5 ГБ», «−20%»), они разрешены.
func TestSubscriberTextStartsWithWord(t *testing.T) {
	for _, d := range defs {
		if !forSubscriber(d.Key) {
			continue
		}
		for _, s := range []string{d.Default, d.En} {
			if r, ok := firstVisible(s); ok && unicode.IsSymbol(r) && !strings.ContainsRune("+−", r) {
				t.Errorf("%s: начинается со значка %q: %q", d.Key, r, s)
			}
		}
	}
}

func TestFirstVisibleSymbol(t *testing.T) {
	for in, symbol := range map[string]bool{"✓ Готово": true, "<b>★ Тариф</b>": true, "➜ Дальше": true, "← Назад": true,
		"+5 ГБ": false, "−20%": false, "{tariff}": false, "<b>Подписка</b>": false, ", не хватает": false} {
		r, _ := firstVisible(in)
		if got := unicode.IsSymbol(r) && !strings.ContainsRune("+−", r); got != symbol {
			t.Errorf("%q: значок %v, ждали %v", in, got, symbol)
		}
	}
}
