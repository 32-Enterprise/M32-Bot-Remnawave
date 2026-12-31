package mail

import (
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Письмо с кодом входа или привязки уходит и на адрес, где аккаунта ещё нет: его подвал не говорит, что на эту
// почту заведён аккаунт, но называет сервис. Остальные письма идут с общим подвалом.
func TestCodeMailFooterNoAccountClaim(t *testing.T) {
	s := &Sender{Texts: builtinTexts{}, App: func(string) string { return "Север" }, Now: func() time.Time { return fixed }}
	vars := map[string]string{"code": "123456", "minutes": "10"}
	for _, key := range []string{"mail.code", "mail.link_code"} {
		for _, lang := range []string{"ru", "en"} {
			c := s.compose(core.MailMessage{Lang: lang, Key: key, Vars: vars})
			for _, claim := range []string{"заведён аккаунт", "account is registered"} {
				if strings.Contains(c.text, claim) || strings.Contains(c.html, claim) {
					t.Errorf("%s %s: подвал говорит, что аккаунт есть:\n%s", key, lang, c.text)
				}
			}
			parts := strings.Split(strings.TrimSpace(c.text), "\n\n")
			if footer := parts[len(parts)-1]; len(parts) < 2 || !strings.Contains(footer, "Север") {
				t.Errorf("%s %s: нет подвала с названием сервиса:\n%s", key, lang, c.text)
			}
		}
	}
	for _, lang := range []string{"ru", "en"} {
		c := s.compose(core.MailMessage{Lang: lang, Key: "notify.bought", Vars: map[string]string{"days": "30", "until": "05.01.2027"}})
		if !strings.Contains(c.text, map[string]string{"ru": "заведён аккаунт", "en": "account is registered"}[lang]) {
			t.Errorf("%s: у чека нет общего подвала:\n%s", lang, c.text)
		}
	}
}
