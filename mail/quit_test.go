package mail

import (
	"context"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Сервер ответил 250 на конец письма и закрыл соединение без ответа на QUIT: письмо принято, Send возвращает nil.
func TestSendAcceptedWithoutQuitReply(t *testing.T) {
	srv := newFakeSMTP(t, false, false)
	srv.dropQuit.Store(true)
	err := newSender(srv, SecurityStartTLS).Send(context.Background(), core.MailMessage{To: "a@example.com", Lang: "ru",
		Key: "mail.code", Vars: map[string]string{"code": "123456", "minutes": "10"}})
	if err != nil || len(srv.messages()) != 1 {
		t.Fatalf("Send: %v, принято писем %d", err, len(srv.messages()))
	}
}
