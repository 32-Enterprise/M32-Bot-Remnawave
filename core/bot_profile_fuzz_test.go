package core_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"unicode"
	"unicode/utf16"

	"github.com/32-Enterprise/worker/core"
)

// Тексты профиля из админки: либо отказ с кодом ядра и без вызова Telegram, либо в Telegram уходят значения
// в пределах, без пробелов по краям, без служебных знаков, имя в одну строку.
func FuzzSetBotProfile(f *testing.F) {
	for _, s := range [][4]string{
		{"", "Север", "VPN", "Быстрый доступ"}, {"ru", "  Север ", "", "a\nb"}, {"en", "a\nb", "", ""}, {"de", "x", "", ""},
		{"ru", strings.Repeat("я", 65), "", ""}, {"ru", "\U0001F600", "\x00", "\r\n"}, {"en", "", strings.Repeat("a", 121), ""},
		{"ru", "\u200b", "\u2028", "\t"}, {"RU", "x", "", ""},
	} {
		f.Add(s[0], s[1], s[2], s[3])
	}
	f.Fuzz(func(t *testing.T, lang, name, short, about string) {
		e, p := profileEnv(t)
		p.vals = map[string]string{}
		_, err := e.c.SetBotProfile(context.Background(), core.AsActor(owner),
			[]core.BotProfileText{{Lang: lang, Name: name, Short: short, About: about}})
		if err != nil {
			if !errors.Is(err, core.ErrInvalid) && !errors.Is(err, core.ErrTooLong) {
				t.Fatalf("ошибка без кода ядра: %v", err)
			}
			if len(p.sets) != 0 {
				t.Fatalf("отказ, а Telegram вызван: %v", p.sets)
			}
			return
		}
		limits := map[string]int{"name": 64, "short_description": 120, "description": 512}
		for k, v := range p.vals {
			field := strings.Split(k, "|")[0]
			if n := len(utf16.Encode([]rune(v))); n > limits[field] {
				t.Fatalf("%s: %d знаков", k, n)
			}
			if v != strings.TrimSpace(v) {
				t.Fatalf("%s: пробелы по краям %q", k, v)
			}
			if strings.ContainsFunc(v, func(r rune) bool {
				return unicode.IsControl(r) && (r != '\n' || field == "name") || field == "name" && unicode.In(r, unicode.Zl, unicode.Zp)
			}) {
				t.Fatalf("%s: служебный знак в %q", k, v)
			}
		}
	})
}
