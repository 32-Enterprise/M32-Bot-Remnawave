package core

import (
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/32-Enterprise/worker/settings"
)

// AppLink это своя ссылка владельца в Mini App: подпись и адрес https.
type AppLink struct {
	Text string
	URL  string
}

const (
	maxAppLinks    = 5   // строк в more.links
	maxAppLinkText = 40  // знаков в подписи
	maxAppLinkURL  = 300 // знаков в адресе
)

func init() {
	settings.SetCheck("more.links", func(v string) *settings.Hint {
		_, hint := parseAppLinks(v, maxAppLinks)
		return hint
	})
	settings.SetCheck("connect.other", func(v string) *settings.Hint {
		_, hint := parseAppLinks(v, 1)
		return hint
	})
}

// AppLinks отдаёт свои ссылки для «Ещё» Mini App из more.links. Пусто, если ссылок нет.
func (c *Core) AppLinks() []AppLink {
	links, _ := parseAppLinks(c.cfg.String("more.links"), maxAppLinks)
	return links
}

// ConnectOther отдаёт ссылку под списком приложений на экране подключения из connect.other.
func (c *Core) ConnectOther() (AppLink, bool) {
	links, _ := parseAppLinks(c.cfg.String("connect.other"), 1)
	if len(links) == 0 {
		return AppLink{}, false
	}
	return links[0], true
}

// parseAppLinks разбирает строки «Текст | ссылка», разделённые «;» или переносом, не больше limit. Ссылка https://
// или t.me/ (её делает https://t.me/). Любая плохая строка отклоняет всю запись: владелец сразу видит ошибку.
// Две строки с одной подписью или одной ссылкой тоже отклоняются: в «Ещё» вышли бы две одинаковые строки.
func parseAppLinks(raw string, limit int) ([]AppLink, *settings.Hint) {
	var out []AppLink
	seen := map[string]bool{}
	for _, line := range strings.FieldsFunc(raw, func(r rune) bool { return r == ';' || r == '\n' }) {
		if strings.TrimSpace(line) == "" {
			continue
		}
		text, link, ok := strings.Cut(line, "|")
		text, link = strings.TrimSpace(text), strings.TrimSpace(link)
		if !ok || text == "" || link == "" {
			return nil, settings.Bad("каждая ссылка строкой «Текст | ссылка», строки через «;»")
		}
		if utf8.RuneCountInString(text) > maxAppLinkText {
			return nil, settings.Bad("подпись ссылки не длиннее 40 знаков")
		}
		if strings.HasPrefix(link, "t.me/") {
			link = "https://" + link
		}
		u, err := url.Parse(link)
		if err != nil || u.Scheme != "https" || u.Host == "" || len(link) > maxAppLinkURL || strings.ContainsAny(link, " \t<>\"") {
			return nil, settings.Bad("ссылка вида https://example.com или t.me/канал")
		}
		if seen["t:"+text] || seen["u:"+link] {
			return nil, settings.Bad("ссылки и подписи не повторяются")
		}
		seen["t:"+text], seen["u:"+link] = true, true
		out = append(out, AppLink{Text: text, URL: link})
	}
	if len(out) > limit {
		if limit == 1 {
			return nil, settings.Bad("здесь одна ссылка «Текст | ссылка»")
		}
		return nil, settings.Bad("не больше 5 ссылок")
	}
	return out, nil
}
