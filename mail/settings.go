package mail

import (
	"strings"
	"unicode/utf8"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/settings"
)

func init() {
	settings.SetCheck("mail.host", func(v string) *settings.Hint {
		if CheckHost(v) != nil {
			return settings.Bad("адрес SMTP-сервера: имя или IP без пробелов и двоеточий")
		}
		return nil
	})
	settings.SetCheck("mail.security", func(v string) *settings.Hint {
		if CheckSecurity(v) != nil {
			return settings.Bad("защита соединения: starttls, tls или none")
		}
		return nil
	})
	settings.SetCheck("mail.port", func(v string) *settings.Hint {
		n, ok := atoi(v)
		if !ok || n < 1 || n > 65535 {
			return settings.Bad("порт от 1 до 65535")
		}
		return nil
	})
	settings.SetCheck("mail.from", func(v string) *settings.Hint {
		if v == "" {
			return nil
		}
		if _, err := core.NormalizeEmail(v); err != nil {
			return settings.Bad("адрес отправителя должен выглядеть как no-reply@example.com")
		}
		return nil
	})
	settings.SetCheck("mail.from_name", func(v string) *settings.Hint {
		if utf8.RuneCountInString(v) > 80 || strings.ContainsAny(v, "\r\n<>") {
			return settings.Bad("имя отправителя до 80 знаков, без угловых скобок и переводов строк")
		}
		return nil
	})
}

func atoi(v string) (int, bool) {
	n := 0
	v = strings.TrimSpace(v)
	if v == "" || len(v) > 6 {
		return 0, false
	}
	for _, r := range v {
		if r < '0' || r > '9' {
			return 0, false
		}
		n = n*10 + int(r-'0')
	}
	return n, true
}

// FromSettings читает настройки SMTP при каждой отправке: админ меняет их без перезапуска.
func FromSettings(cfg *settings.Settings) func() Config {
	return func() Config {
		return Config{
			Enabled: cfg.Bool("mail.enabled"), Host: cfg.String("mail.host"), Port: int(cfg.Int("mail.port")),
			Security: cfg.String("mail.security"), User: cfg.String("mail.user"), Password: cfg.Secret("mail.password"),
			From: cfg.String("mail.from"), FromName: cfg.String("mail.from_name"),
		}
	}
}
