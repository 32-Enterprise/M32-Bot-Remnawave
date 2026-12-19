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
// почты, ни в новом аккаунте бота. Пробный один на Telegram за всё время.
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

// Отмена привязки закрывает доступ, который открыл этот Telegram: сессию Mini App и вход в браузере через бота.
// Сессии почты, открытые до привязки и после неё, остаются: отменяет привязку владелец почты.
func TestUnlinkTelegramClosesTelegramSessions(t *testing.T) {
	e := newEmailEnv(t)
	ctx := context.Background()
	own, _, err := e.c.OpenSession(ctx, e.u.ID, core.SessionWeb, web)
	if err != nil {
		t.Fatal(err)
	}
	e.linkTg(t, e.u.ID, 5006)
	later, _, err := e.c.OpenSession(ctx, e.u.ID, core.SessionWeb, web)
	if err != nil {
		t.Fatal(err)
	}
	there := core.LoginInfo{IP: "203.0.113.9", Agent: "test"}
	tgTok, _, err := e.c.TgLogin(ctx, 5006, "x", "ru", "", there)
	if err != nil {
		t.Fatal(err)
	}
	st, p := webLogin(t, e.env, 5006)
	if a, err := e.c.WebLoginAnswer(ctx, p.ID, 5006, st.Code); err != nil || !a.Confirmed {
		t.Fatalf("вход через бота: %+v %v", a, err)
	}
	res, err := e.c.WebLoginPoll(ctx, st.ID, there)
	if err != nil || res.Token == "" {
		t.Fatalf("сессия браузера через бота: %+v %v", res, err)
	}
	for name, tok := range map[string]string{"Mini App": tgTok, "браузер через бота": res.Token} {
		if u, _, err := e.c.SessionUser(ctx, tok); err != nil || u.ID != e.u.ID {
			t.Fatalf("%s до отмены: %+v %v", name, u, err)
		}
	}
	if err := e.c.UnlinkTelegram(ctx, e.u.ID); err != nil {
		t.Fatal(err)
	}
	for name, tok := range map[string]string{"Mini App": tgTok, "браузер через бота": res.Token} {
		if _, _, err := e.c.SessionUser(ctx, tok); !errors.Is(err, core.ErrSessionGone) {
			t.Errorf("%s после отмены привязки: ждали ErrSessionGone, получили %v", name, err)
		}
	}
	for name, tok := range map[string]string{"почта до привязки": own, "почта после привязки": later} {
		if u, _, err := e.c.SessionUser(ctx, tok); err != nil || u.ID != e.u.ID {
			t.Errorf("%s закрыта отменой привязки: %v", name, err)
		}
	}
}

// Отмена привязки относится только к Telegram, который привязали к этому аккаунту в последние десять минут.
// Запись о привязке и отмене Telegram у влитого почтового аккаунта её не открывает: собственный Telegram аккаунта
// остаётся при нём.
func TestUnlinkOnlyOwnFreshTelegram(t *testing.T) {
	e := mailEnv(t)
	ctx := context.Background()
	e.linkTg(t, e.u.ID, 5007)
	if err := e.c.UnlinkTelegram(ctx, e.u.ID); err != nil {
		t.Fatal(err)
	}
	u := e.botUser(t, 4001)
	code := e.linkCode(t, u.ID, "ivan@example.com")
	got, err := e.c.LinkEmailConfirm(ctx, u.ID, "ivan@example.com", code, web)
	if err != nil {
		t.Fatal(err)
	}
	if until := e.c.TgUnlinkUntil(ctx, got); !until.IsZero() {
		t.Errorf("отмена привязки предлагается до %v", until)
	}
	if err := e.c.UnlinkTelegram(ctx, u.ID); !errors.Is(err, core.ErrUnlinkLate) {
		t.Errorf("отмена привязки собственного Telegram: %v", err)
	}
	if after, err := e.st.User(ctx, u.ID); err != nil || after.TgID != 4001 {
		t.Fatalf("Telegram аккаунта после отмены: %d %v", after.TgID, err)
	}
}
