package bot

import (
	"context"
	"strings"
	"testing"
	"time"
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
