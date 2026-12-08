package settings

import (
	"errors"
	"strings"
	"testing"
)

// Вид Mini App выбирается из четырёх. Чужое значение отклоняется подсказкой, прежний вид остаётся.
func TestAppStyle(t *testing.T) {
	s, _ := newSettings(t)
	if s.String("app.style") != "card" {
		t.Fatalf("вид по умолчанию %q", s.String("app.style"))
	}
	for _, v := range []string{"neon", "", "Card", "card ", "wallet,aura", "Custom"} {
		err := s.Set("app.style", v)
		var bad *BadValue
		if !errors.Is(err, ErrBadValue) || !errors.As(err, &bad) || bad.Hint == "" {
			t.Errorf("%q: %v", v, err)
		}
	}
	if s.String("app.style") != "card" {
		t.Errorf("после отказа вид %q", s.String("app.style"))
	}
	for _, v := range []string{"wallet", "aura", "custom", "card"} {
		if err := s.Set("app.style", v); err != nil || s.String("app.style") != v {
			t.Errorf("%s: %v, вид %q", v, err, s.String("app.style"))
		}
	}
}

// Источник своего дизайна: умолчания и проверка формы каждого ключа. Связь ключей между собой (custom только
// с источником) и домен бота проверяет ядро: реестр не знает ни других настроек, ни адреса сервиса.
func TestDesignSource(t *testing.T) {
	s, _ := newSettings(t)
	for key, want := range map[string]string{"app.design_source": "archive", "app.design_url": "", "app.design_sha": ""} {
		if got := s.String(key); got != want {
			t.Errorf("%s по умолчанию %q, ждали %q", key, got, want)
		}
	}
	sha := strings.Repeat("ab", 32)
	cases := []struct {
		name, key, value string
		ok               bool
	}{
		{"архив", "app.design_source", "archive", true},
		{"свой хостинг", "app.design_source", "url", true},
		{"чужой источник", "app.design_source", "zip", false},
		{"источник с заглавной", "app.design_source", "URL", false},
		{"пустой источник", "app.design_source", "", false},

		{"адрес https", "app.design_url", "https://design.example.org", true},
		{"адрес с путём и портом", "app.design_url", "https://cdn.example.org:8443/miniapp/index.html?v=2", true},
		{"пустой адрес", "app.design_url", "", true},
		{"адрес http", "app.design_url", "http://example.com", false},
		{"адрес javascript", "app.design_url", "javascript:alert(1)", false},
		{"без схемы", "app.design_url", "design.example.org", false},
		{"с логином", "app.design_url", "https://user:pass@design.example.org", false},
		{"IP вместо домена", "app.design_url", "https://203.0.113.5", false},
		{"IPv6 вместо домена", "app.design_url", "https://[2001:db8::1]/", false},
		{"имя без точки", "app.design_url", "https://localhost", false},
		{"пробел", "app.design_url", "https://design.example.org/a b", false},
		{"кавычка", "app.design_url", `https://design.example.org/"`, false},
		{"знак меньше", "app.design_url", "https://design.example.org/<x", false},
		{"юникод в домене", "app.design_url", "https://дизайн.рф", false},
		{"длинный адрес", "app.design_url", "https://design.example.org/" + strings.Repeat("a", 500), false},

		{"sha архива", "app.design_sha", sha, true},
		{"пустой sha", "app.design_sha", "", true},
		{"sha заглавными", "app.design_sha", strings.ToUpper(sha), false},
		{"sha короче", "app.design_sha", sha[:63], false},
		{"sha не hex", "app.design_sha", strings.Repeat("zz", 32), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := s.Validate(tc.key, tc.value)
			if tc.ok && err != nil {
				t.Fatalf("ждали успех: %v", err)
			}
			var bad *BadValue
			if !tc.ok && (!errors.As(err, &bad) || bad.Hint == "") {
				t.Fatalf("ждали отказ с подсказкой, получили %v", err)
			}
			if !tc.ok && strings.Contains(err.Error(), tc.value) && tc.value != "" {
				t.Errorf("значение попало в текст ошибки: %v", err)
			}
		})
	}
}
