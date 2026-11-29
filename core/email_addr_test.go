package core_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

func TestNormalizeEmail(t *testing.T) {
	cases := []struct {
		name, in, want string
		bad            bool
	}{
		{"обычный", "ivan@example.com", "ivan@example.com", false},
		{"регистр и пробелы", "  Ivan.Petrov+vpn@Example.COM ", "ivan.petrov+vpn@example.com", false},
		{"поддомен", "a@mail.example.co.uk", "a@mail.example.co.uk", false},
		{"punycode", "a@xn--80ak6aa92e.com", "a@xn--80ak6aa92e.com", false},
		{"пусто", "", "", true},
		{"без собаки", "ivan.example.com", "", true},
		{"две собаки", "a@b@example.com", "", true},
		{"без локальной части", "@example.com", "", true},
		{"без домена", "ivan@", "", true},
		{"домен без точки", "ivan@localhost", "", true},
		{"точка в начале", ".ivan@example.com", "", true},
		{"две точки подряд", "iv..an@example.com", "", true},
		{"пробел внутри", "iv an@example.com", "", true},
		{"перевод строки", "ivan@example.com\r\nBcc: x@y.com", "", true},
		{"запятая", "a@example.com,b@example.com", "", true},
		{"скобки", "<ivan@example.com>", "", true},
		{"кавычки", `"ivan"@example.com`, "", true},
		{"имя и адрес", "Ivan <ivan@example.com>", "", true},
		{"кириллица в домене", "ivan@пример.рф", "", true},
		{"кириллица в имени", "иван@example.com", "", true},
		{"ip в скобках", "ivan@[127.0.0.1]", "", true},
		{"дефис в начале метки", "ivan@-example.com", "", true},
		{"длинная метка", "a@" + strings.Repeat("a", 64) + ".com", "", true},
		{"длинное имя", strings.Repeat("a", 65) + "@example.com", "", true},
		{"слишком длинный", strings.Repeat("a", 60) + "@" + strings.Repeat("b.", 100) + "com", "", true},
		{"нулевой байт", "a\x00@example.com", "", true},
		{"цифровой tld", "a@example.123", "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := core.NormalizeEmail(tc.in)
			if tc.bad {
				if !errors.Is(err, core.ErrBadEmail) {
					t.Fatalf("ждали ErrBadEmail, получили %q, %v", got, err)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("получили %q, %v, ждали %q", got, err, tc.want)
			}
		})
	}
}

func FuzzNormalizeEmail(f *testing.F) {
	for _, s := range []string{"ivan@example.com", "A@B.CO", "a+b@x.y.zz", "", "@", "a@b", "a@b@c.de", "a\r\n@x.com", "ü@x.com", "a@xn--p1ai.com", ".a@b.cc", "a..b@c.dd"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, in string) {
		out, err := core.NormalizeEmail(in)
		if err != nil {
			if !errors.Is(err, core.ErrBadEmail) {
				t.Fatalf("ошибка не ErrBadEmail: %v", err)
			}
			return
		}
		if out != strings.ToLower(out) || len(out) > 254 || strings.Count(out, "@") != 1 {
			t.Fatalf("плохой результат %q из %q", out, in)
		}
		for _, r := range out {
			if r > 126 || r <= 32 || strings.ContainsRune(`<>(),;:\"[]`, r) {
				t.Fatalf("недопустимый знак %q в %q", r, out)
			}
		}
		again, err := core.NormalizeEmail(out)
		if err != nil || again != out {
			t.Fatalf("повторная нормализация %q даёт %q, %v", out, again, err)
		}
	})
}
