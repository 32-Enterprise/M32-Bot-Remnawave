package core_test

import (
	"context"
	"errors"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// linkTg привязывает Telegram tg к почтовому аккаунту uid: ссылка из кабинета, открытие и «Да, это я» в боте.
func (e *emailEnv) linkTg(t *testing.T, uid, tg int64) {
	t.Helper()
	ctx := context.Background()
	st, err := e.c.LinkTgStart(ctx, uid)
	if err != nil {
		t.Fatal(err)
	}
	p, err := e.c.LinkTgOpen(ctx, st.Nonce, tg)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.LinkTgConfirm(ctx, p.ID, tg, "x"); err != nil {
		t.Fatal(err)
	}
}

// Пробный взят, пока Telegram был привязан, и привязку отменили: этот Telegram пробный уже не получит ни у другой
// почты, ни в новом аккаунте бота. Иначе один Telegram брал бы пробный снова и снова через одноразовые почты.
func TestTrialNotAgainAfterUnlink(t *testing.T) {
	ctx := context.Background()
	trialThenUnlink := func(t *testing.T) *emailEnv {
		t.Helper()
		e := newEmailEnv(t)
		e.linkTg(t, e.u.ID, 777)
		if _, err := e.c.Trial(ctx, e.u.ID); err != nil {
			t.Fatalf("пробный с привязанным Telegram: %v", err)
		}
		if err := e.c.UnlinkTelegram(ctx, e.u.ID); err != nil {
			t.Fatal(err)
		}
		return e
	}
	t.Run("другая почта", func(t *testing.T) {
		e := trialThenUnlink(t)
		d := e.newUser(t, 0, "d@example.com")
		e.linkTg(t, d.ID, 777)
		if _, err := e.c.Trial(ctx, d.ID); !errors.Is(err, core.ErrTrialUsed) {
			t.Fatalf("второй пробный тем же Telegram через другую почту: %v", err)
		}
	})
	t.Run("новый аккаунт в боте", func(t *testing.T) {
		e := trialThenUnlink(t)
		u, err := e.c.Register(ctx, 777, "x", "ru")
		if err != nil {
			t.Fatal(err)
		}
		if e.c.TrialOpen(u, false) {
			t.Fatal("бот предлагает пробный Telegram, который его уже брал")
		}
		if _, err := e.c.Trial(ctx, u.ID); !errors.Is(err, core.ErrTrialUsed) {
			t.Fatalf("второй пробный тем же Telegram в новом аккаунте бота: %v", err)
		}
	})
	// Отвязали Telegram без пробного: его пробный не тронут.
	t.Run("без пробного", func(t *testing.T) {
		e := newEmailEnv(t)
		e.linkTg(t, e.u.ID, 777)
		if err := e.c.UnlinkTelegram(ctx, e.u.ID); err != nil {
			t.Fatal(err)
		}
		u, err := e.c.Register(ctx, 777, "x", "ru")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := e.c.Trial(ctx, u.ID); err != nil {
			t.Fatalf("пробный Telegram, который его не брал: %v", err)
		}
	})
}
