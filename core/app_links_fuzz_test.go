package core

import (
	"net/url"
	"strings"
	"testing"
	"unicode/utf8"
)

// Разбор своих ссылок владельца не падает ни на каком входе, а принятые ссылки держат правила: не больше limit,
// подпись непустая до 40 знаков, ссылка https с адресом сайта, без пробелов и угловых скобок, без повторов.
func FuzzParseAppLinks(f *testing.F) {
	for _, s := range []string{"", "Кабинет | https://cabinet.example", "Канал | t.me/example_news; Сайт | https://a.example/x?y=1",
		"a|https://", "|", ";;;", "Текст | javascript:alert(1)", "Т | https://a.example\nТ | https://a.example", "x | t.me/"} {
		f.Add(s, 5)
	}
	f.Fuzz(func(t *testing.T, raw string, limit int) {
		if limit < 1 || limit > maxAppLinks {
			limit = maxAppLinks
		}
		links, hint := parseAppLinks(raw, limit)
		if hint != nil {
			if links != nil {
				t.Fatalf("отказ со ссылками %+v", links)
			}
			return
		}
		if len(links) > limit {
			t.Fatalf("ссылок %d при пределе %d", len(links), limit)
		}
		seen := map[string]bool{}
		for _, l := range links {
			u, err := url.Parse(l.URL)
			if err != nil || u.Scheme != "https" || u.Host == "" || len(l.URL) > maxAppLinkURL || strings.ContainsAny(l.URL, " \t<>\"") {
				t.Fatalf("принята ссылка %q", l.URL)
			}
			if l.Text == "" || utf8.RuneCountInString(l.Text) > maxAppLinkText || strings.TrimSpace(l.Text) != l.Text {
				t.Fatalf("принята подпись %q", l.Text)
			}
			if seen["t:"+l.Text] || seen["u:"+l.URL] {
				t.Fatalf("повтор в %+v", links)
			}
			seen["t:"+l.Text], seen["u:"+l.URL] = true, true
		}
	})
}
