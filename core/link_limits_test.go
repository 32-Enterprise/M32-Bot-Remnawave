package core_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Код привязки почты считается в те же пределы писем, что код входа. Просящий привязку ещё не владелец адреса:
// IP его сессий не снимает пределов, иначе любой из своего кабинета заваливал бы чужой ящик письмами.
// На пару «адрес и IP» 3 письма в час, на адрес со всех IP 10.
func TestLinkEmailStartKeepsAddressCap(t *testing.T) {
	ctx := context.Background()
	setup := func(t *testing.T) (*emailEnv, core.User) {
		t.Helper()
		e := newEmailEnv(t)
		mailOn(t, e)
		if err := e.cfg.Set("mail.per_minute", "1000"); err != nil {
			t.Fatal(err)
		}
		return e, e.botUser(t, 7001)
	}
	// from открывает просящему сессию с n-го IP: с этого IP в его аккаунт уже входили.
	from := func(t *testing.T, e *emailEnv, u core.User, n int) core.LoginInfo {
		t.Helper()
		ip := fmt.Sprintf("198.51.100.%d", n)
		info := core.LoginInfo{IP: ip, Key: ip}
		if _, _, err := e.c.OpenSession(ctx, u.ID, core.SessionTg, info); err != nil {
			t.Fatal(err)
		}
		return info
	}
	t.Run("пара адреса и IP", func(t *testing.T) {
		e, u := setup(t)
		ip := from(t, e, u, 1)
		for i := range 3 {
			if err := e.c.LinkEmailStart(ctx, u.ID, "victim@example.com", ip); err != nil {
				t.Fatalf("письмо %d: %v", i+1, err)
			}
		}
		if err := e.c.LinkEmailStart(ctx, u.ID, "victim@example.com", ip); !errors.Is(err, core.ErrTooManyTries) {
			t.Fatalf("четвёртое письмо на чужой адрес с одного IP: %v", err)
		}
	})
	t.Run("адрес со всех IP", func(t *testing.T) {
		e, u := setup(t)
		sent := 0
		for n := 1; n <= 4; n++ {
			ip := from(t, e, u, n)
			for range 3 {
				err := e.c.LinkEmailStart(ctx, u.ID, "victim@example.com", ip)
				if err != nil && !errors.Is(err, core.ErrTooManyTries) {
					t.Fatal(err)
				}
				if err == nil {
					sent++
				}
			}
		}
		if sent != 10 {
			t.Fatalf("писем на чужой адрес за час: %d, ждали 10", sent)
		}
	})
}
