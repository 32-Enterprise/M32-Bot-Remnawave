package bot

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/tg"
)

func TestLegalConsentInBot(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	e.step = 10 * time.Second // много действий подряд: часы идут быстрее, чтобы не упереться во флуд
	e.set(t, "trial.enabled", "true", "trial.days", "3",
		"legal.offer_url", "https://example.com/offer", "legal.privacy_url", "https://example.com/privacy", "legal.version", "2026-12")

	// Первый вход: сначала согласие, меню после него.
	e.text(t, userTg, "/start")
	golden(t, "legal_ask", e.api.take())

	// Помощь и платежи доступны без согласия, согласие не навязывается.
	e.text(t, userTg, "/help")
	e.text(t, userTg, "/paysupport")
	out := e.api.take()
	if len(out) == 0 || strings.Contains(render(out), "Согласен") {
		t.Fatalf("помощь и платежи без согласия: %s", render(out))
	}

	// Пробный закрыт, вместо ошибки показывается согласие.
	e.press(t, userTg, 101, "trial")
	if got := render(e.api.take()); !strings.Contains(got, "tos:2026-12") {
		t.Fatalf("пробный без согласия не показал согласие: %s", got)
	}
	u, _ := e.c.UserByTg(ctx, userTg)
	if u.TrialUsed {
		t.Fatal("пробный выдан без согласия")
	}

	// Согласие: записано, показано меню, пробный открыт.
	e.press(t, userTg, 101, "tos:2026-12")
	u, _ = e.c.UserByTg(ctx, userTg)
	if u.LegalVersion != "2026-12" || u.LegalAt.IsZero() {
		t.Fatalf("согласие не записано: %+v", u)
	}
	golden(t, "legal_accepted", e.api.take())
	e.press(t, userTg, 101, "trial")
	if u, _ = e.c.UserByTg(ctx, userTg); !u.TrialUsed {
		t.Fatal("пробный не выдан после согласия")
	}

	// Смена версии: согласие просится снова, нажатие на старой версии ничего не записывает.
	e.set(t, "legal.version", "2027-01")
	e.text(t, userTg, "/start")
	if got := render(e.api.take()); !strings.Contains(got, "tos:2027-01") {
		t.Fatalf("новая версия не запрошена: %s", got)
	}
	e.press(t, userTg, 101, "tos:2026-12")
	if u, _ = e.c.UserByTg(ctx, userTg); u.LegalVersion != "2026-12" {
		t.Fatalf("согласие на старую версию записано: %+v", u)
	}
}

func TestLegalOffWithoutLinks(t *testing.T) {
	e := newEnv(t)
	e.text(t, userTg, "/start")
	if strings.Contains(render(e.api.take()), "lg:") {
		t.Fatal("согласие спрашивается без ссылок")
	}
}

// Ссылка с промокодом до согласия: сначала экран согласия, после согласия промокод применяется.
func TestLegalThenPromoFromStartLink(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	e.step = 10 * time.Second
	if _, err := e.c.SavePromo(ctx, e.c.ConsoleActor(), core.Promo{Code: "BONUS7", Kind: core.PromoMoney, Value: 700, MaxUses: 1000, Active: true}); err != nil {
		t.Fatal(err)
	}
	e.set(t, "legal.offer_url", "https://example.com/offer", "legal.version", "2026-12")
	e.text(t, userTg, "/start promo_BONUS7")
	golden(t, "legal_ask_promo", e.api.take())
	if u, _ := e.c.UserByTg(ctx, userTg); u.Balance != 0 {
		t.Fatalf("промокод применён до согласия: %d", u.Balance)
	}
	e.press(t, userTg, 101, "tos:2026-12")
	if u, _ := e.c.UserByTg(ctx, userTg); u.Balance != 700 || u.LegalVersion != "2026-12" {
		t.Fatalf("после согласия: баланс %d, версия %q", u.Balance, u.LegalVersion)
	}
}

// Реферальная ссылка: реферал записан при входе, согласие показано, после него меню.
func TestLegalThenReferralFromStartLink(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	e.step = 10 * time.Second
	e.set(t, "legal.offer_url", "https://example.com/offer", "legal.version", "2026-12")
	inviter := e.start(t)
	_ = inviter
	e.api.take()
	const guest = 2002
	m := &tg.Message{MessageID: 900, From: &tg.User{ID: guest, FirstName: "Гость", LanguageCode: "ru"},
		Chat: tg.Chat{ID: guest, Type: "private"}, Text: "/start ref_" + inviter.RefCode}
	if err := e.b.handle(ctx, tg.Update{UpdateID: e.next(), Message: m}); err != nil {
		t.Fatal(err)
	}
	if got := render(e.api.take()); !strings.Contains(got, "tos:2026-12") {
		t.Fatalf("согласие не показано: %s", got)
	}
	u, _ := e.c.UserByTg(ctx, guest)
	if u.ReferrerID != inviter.ID {
		t.Fatalf("реферал не записан: %+v", u)
	}
}

// Промокод без согласия закрыт и в ядре.
func TestApplyPromoNeedsLegal(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	u := e.start(t)
	if _, err := e.c.SavePromo(ctx, e.c.ConsoleActor(), core.Promo{Code: "BONUS8", Kind: core.PromoMoney, Value: 800, MaxUses: 1000, Active: true}); err != nil {
		t.Fatal(err)
	}
	e.set(t, "legal.offer_url", "https://example.com/offer")
	if _, err := e.c.ApplyPromo(ctx, u.ID, "BONUS8"); !errors.Is(err, core.ErrLegalRequired) {
		t.Fatalf("%v", err)
	}
}

// Вход по ссылке кампании тоже идёт через согласие: с автопробным пробный включается только после него.
// Кампания засчитывает нового абонента сразу при входе.
func TestLegalThenCampaignFromStartLink(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	e.step = 10 * time.Second
	camp, err := e.c.SaveCampaign(ctx, e.c.ConsoleActor(), core.Campaign{Code: "blog1", Name: "Блог", Active: true})
	if err != nil {
		t.Fatal(err)
	}
	e.set(t, "trial.auto", "true", "legal.offer_url", "https://example.com/offer", "legal.version", "2026-12")
	e.text(t, userTg, "/start c_blog1")
	if got := render(e.api.take()); !strings.Contains(got, "tos:2026-12") {
		t.Fatalf("согласие не показано: %s", got)
	}
	if u, _ := e.c.UserByTg(ctx, userTg); u.TrialUsed {
		t.Fatal("пробный включён без согласия")
	}
	from := t0.AddDate(0, 0, -1)
	if rep, err := e.c.CampaignReport(ctx, e.c.ConsoleActor(), camp.ID, from, from.AddDate(0, 0, 3)); err != nil || rep.New != 1 {
		t.Fatalf("кампания не засчитала нового: %+v %v", rep, err)
	}
	e.press(t, userTg, 101, "tos:2026-12")
	e.api.take()
	if u, _ := e.c.UserByTg(ctx, userTg); !u.TrialUsed {
		t.Fatal("после согласия пробный не включился")
	}
}
