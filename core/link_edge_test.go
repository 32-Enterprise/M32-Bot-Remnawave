package core_test

import (
	"context"
	"errors"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Привязка наперегонки: почта или Telegram уже есть у аккаунта, вторая привязка отказывает своим кодом и ничего
// не меняет. Перезаписать их нельзя.
func TestLinkSecondRaceRefused(t *testing.T) {
	ctx := context.Background()
	t.Run("вторая почта", func(t *testing.T) {
		e := mailEnv(t)
		u := e.botUser(t, 4001)
		first := e.linkCode(t, u.ID, "a@example.com")
		second := e.linkCode(t, u.ID, "b@example.com")
		if _, err := e.c.LinkEmailConfirm(ctx, u.ID, "a@example.com", first, web); err != nil {
			t.Fatal(err)
		}
		before := e.st.Fingerprint()
		if _, err := e.c.LinkEmailConfirm(ctx, u.ID, "b@example.com", second, web); !errors.Is(err, core.ErrLinkHasMail) {
			t.Fatalf("вторая почта: %v", err)
		}
		if e.st.Fingerprint() != before {
			t.Fatal("вторая почта что-то изменила")
		}
	})
	// Telegram появился у аккаунта другим путём, пока ссылка была открыта: ни открытие, ни «Да» его не перезапишут.
	for _, at := range []string{"до открытия", "до «Да»"} {
		t.Run("Telegram уже есть "+at, func(t *testing.T) {
			e := newEmailEnv(t)
			st, err := e.c.LinkTgStart(ctx, e.u.ID)
			if err != nil {
				t.Fatal(err)
			}
			withTg := func() {
				u, err := e.st.User(ctx, e.u.ID)
				if err != nil {
					t.Fatal(err)
				}
				u.TgID = 7007
				e.st.SetUser(u)
			}
			if at == "до открытия" {
				withTg()
				if _, err := e.c.LinkTgOpen(ctx, st.Nonce, 5005); !errors.Is(err, core.ErrLinkHasTg) {
					t.Fatalf("открытие: %v", err)
				}
				return
			}
			p, err := e.c.LinkTgOpen(ctx, st.Nonce, 5005)
			if err != nil {
				t.Fatal(err)
			}
			withTg()
			before := e.st.Fingerprint()
			if _, err := e.c.LinkTgConfirm(ctx, p.ID, 5005, "x"); !errors.Is(err, core.ErrLinkHasTg) {
				t.Fatalf("«Да»: %v", err)
			}
			if e.st.Fingerprint() != before {
				t.Fatal("«Да» что-то изменило")
			}
		})
	}
	t.Run("почта выключена", func(t *testing.T) {
		e := mailEnv(t)
		u := e.botUser(t, 4001)
		code := e.linkCode(t, u.ID, "a@example.com")
		if err := e.cfg.Set("mail.enabled", "false"); err != nil {
			t.Fatal(err)
		}
		if _, err := e.c.LinkEmailConfirm(ctx, u.ID, "a@example.com", code, web); !errors.Is(err, core.ErrEmailOff) {
			t.Fatalf("почта выключена: %v", err)
		}
	})
	t.Run("отвязать нечего", func(t *testing.T) {
		e := newEmailEnv(t)
		if until := e.c.TgUnlinkUntil(ctx, e.u); !until.IsZero() {
			t.Fatalf("у аккаунта без Telegram срок отвязки %v", until)
		}
	})
}

// Цена подарка: подарки выключены, тариф скрыт или срока нет: отказ своим кодом.
func TestGiftQuoteRefusals(t *testing.T) {
	ctx := context.Background()
	e, tr := boughtEnv(t)
	if _, err := e.c.GiftQuote(ctx, e.user.ID, tr.ID, 7); !errors.Is(err, core.ErrNoPeriod) {
		t.Fatalf("срока нет: %v", err)
	}
	hidden := tr
	hidden.Active = false
	if _, err := e.c.SaveTariff(ctx, core.AsActor(owner), hidden); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.GiftQuote(ctx, e.user.ID, tr.ID, 30); !errors.Is(err, core.ErrTariffHidden) {
		t.Fatalf("скрытый тариф: %v", err)
	}
	if err := e.cfg.Set("gifts.enabled", "false"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.GiftQuote(ctx, e.user.ID, tr.ID, 30); !errors.Is(err, core.ErrGiftOff) {
		t.Fatalf("подарки выключены: %v", err)
	}
}

// Почта, которую привязывают, у пустого аккаунта со своим Telegram: этот Telegram не теряет аккаунт, а текущему
// аккаунту не предлагают отменить привязку его собственного Telegram.
func TestLinkEmailOfAccountWithOwnTelegram(t *testing.T) {
	e := newEmailEnv(t)
	mailOn(t, e)
	ctx := context.Background()
	e.linkTg(t, e.u.ID, 5007)
	u := e.botUser(t, 4001)
	code := e.linkCode(t, u.ID, "ivan@example.com")
	before := e.st.Fingerprint()
	_, err := e.c.LinkEmailConfirm(ctx, u.ID, "ivan@example.com", code, web)
	if owner, terr := e.st.UserByTg(ctx, 5007); terr != nil || owner.ID != e.u.ID {
		t.Errorf("Telegram почтового аккаунта у аккаунта %d: %v", owner.ID, terr)
	}
	if got, _ := e.st.User(ctx, u.ID); !e.c.TgUnlinkUntil(ctx, got).IsZero() {
		t.Error("аккаунту предлагают отменить привязку его собственного Telegram")
	}
	if !errors.Is(err, core.ErrLinkHasTg) || e.st.Fingerprint() != before {
		t.Fatalf("привязка почты аккаунта со своим Telegram: %v", err)
	}
}

// Привязка Telegram не вливает аккаунт этого Telegram, у которого своя почта: отказ ErrLinkHasMail при открытии
// ссылки, а если почта появилась после открытия, при «Да». Оба аккаунта, их почта и Telegram остаются как были.
func TestLinkTgOfAccountWithOwnEmail(t *testing.T) {
	ctx := context.Background()
	for _, at := range []string{"до открытия", "до «Да»"} {
		t.Run(at, func(t *testing.T) {
			e := newEmailEnv(t)
			b := e.botUser(t, 4001)
			withMail := func() {
				b.Email, b.EmailVerifiedAt = "b@example.com", t0
				e.st.SetUser(b)
			}
			st, err := e.c.LinkTgStart(ctx, e.u.ID)
			if err != nil {
				t.Fatal(err)
			}
			if at == "до открытия" {
				withMail()
				before := e.st.Fingerprint()
				if _, err := e.c.LinkTgOpen(ctx, st.Nonce, 4001); !errors.Is(err, core.ErrLinkHasMail) || e.st.Fingerprint() != before {
					t.Fatalf("открытие: %v", err)
				}
			} else {
				p, err := e.c.LinkTgOpen(ctx, st.Nonce, 4001)
				if err != nil {
					t.Fatal(err)
				}
				withMail()
				before := e.st.Fingerprint()
				if _, err := e.c.LinkTgConfirm(ctx, p.ID, 4001, "x"); !errors.Is(err, core.ErrLinkHasMail) || e.st.Fingerprint() != before {
					t.Fatalf("«Да»: %v", err)
				}
			}
			if owner, err := e.st.UserByTg(ctx, 4001); err != nil || owner.ID != b.ID || owner.Email != "b@example.com" {
				t.Fatalf("аккаунт Telegram после отказа: %+v %v", owner, err)
			}
		})
	}
}
