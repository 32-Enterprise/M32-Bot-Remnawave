package mail

import (
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/settings"
)

func init() {
	settings.SetCheck("mail.host", CheckHost)
	settings.SetCheck("mail.security", CheckSecurity)
	settings.SetCheck("mail.port", func(v string) error {
		n, ok := atoi(v)
		if !ok || n < 1 || n > 65535 {
			return errors.New("порт от 1 до 65535")
		}
		return nil
	})
	settings.SetCheck("mail.from", func(v string) error {
		if v == "" {
			return nil
		}
		if _, err := core.NormalizeEmail(v); err != nil {
			return errors.New("адрес отправителя должен выглядеть как no-reply@example.com")
		}
		return nil
	})
	settings.SetCheck("mail.from_name", func(v string) error {
		if utf8.RuneCountInString(v) > 80 || strings.ContainsAny(v, "\r\n<>") {
			return errors.New("имя отправителя до 80 знаков, без угловых скобок и переводов строк")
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
