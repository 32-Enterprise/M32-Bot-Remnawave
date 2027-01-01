package core_test

import (
	"context"
	"errors"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Вход и привязка по почте работают, только когда заданы адрес SMTP-сервера и отправителя: без них письмо с кодом
// не уйдёт.
func TestEmailNeedsSMTP(t *testing.T) {
	ctx := context.Background()
	for _, key := range []string{"mail.host", "mail.from"} {
		t.Run(key, func(t *testing.T) {
			e := newEmailEnv(t)
			mailOn(t, e)
			if !e.c.EmailOn() {
				t.Fatal("почта настроена, а вход по ней выключен")
			}
			if err := e.cfg.Set(key, ""); err != nil {
				t.Fatal(err)
			}
			if e.c.EmailOn() {
				t.Fatal("вход по почте включён без SMTP")
			}
			if err := e.c.EmailStart(ctx, "ivan@example.com", "ru", web); !errors.Is(err, core.ErrEmailOff) {
				t.Fatalf("запрос кода входа: %v", err)
			}
			if err := e.c.LinkEmailStart(ctx, e.botUser(t, 4001).ID, "a@example.com", web); !errors.Is(err, core.ErrEmailOff) {
				t.Fatalf("запрос кода привязки: %v", err)
			}
			if n := len(e.mail.Messages()); n != 0 {
				t.Fatalf("писем %d", n)
			}
		})
	}
}
