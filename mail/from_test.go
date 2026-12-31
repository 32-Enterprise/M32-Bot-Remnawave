package mail

import (
	"context"
	netmail "net/mail"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Имя отправителя со знаками , : ; ( ) @ < > " и кириллицей даёт в заголовке From одного отправителя: имя целиком
// и адрес отправителя, а не список адресов, группу или комментарий.
func TestFromNameWithSpecials(t *testing.T) {
	names := []string{
		"Fast, VPN", "Fast VPN: secure", "VPN; bot", "A (b)", "VPN @ home", "Fast <VPN>", `Fast "VPN"`,
		"Север, VPN", "VPN: быстрый", "Север; бот", "Север (VPN)", "Север @ дом", "Север <VPN>", "Мой VPN",
	}
	for _, name := range names {
		srv := newFakeSMTP(t, false, false)
		s := newSender(srv, SecurityStartTLS)
		cfg := s.Config()
		cfg.FromName = name
		s.Config = func() Config { return cfg }
		if err := s.Send(context.Background(), core.MailMessage{To: "a@example.com", Lang: "ru", Key: "mail.code",
			Vars: map[string]string{"code": "1", "minutes": "10"}}); err != nil {
			t.Fatal(err)
		}
		raw := parse(t, srv.messages()[0].Data).h.Get("From")
		from, err := netmail.ParseAddress(raw)
		if err != nil || from.Name != name || from.Address != "no-reply@vpn.example.com" {
			t.Errorf("имя %q: From %q разобран как %+v (%v)", name, raw, from, err)
		}
	}
}
