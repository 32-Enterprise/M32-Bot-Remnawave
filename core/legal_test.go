package core_test

import (
	"context"
	"errors"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

func setLegal(t *testing.T, e *payEnv, kv ...string) {
	t.Helper()
	for i := 0; i < len(kv); i += 2 {
		if err := e.cfg.Set(kv[i], kv[i+1]); err != nil {
			t.Fatal(err)
		}
	}
}

// Ссылки не заданы: согласие не спрашивается и ничего не закрыто.
func TestLegalOffWithoutLinks(t *testing.T) {
	ctx := context.Background()
	e := newPayEnv(t)
	if _, on := e.c.LegalTerms(); on {
		t.Fatal("согласие включено без ссылок")
	}
	if e.c.LegalNeeded(e.user) {
		t.Fatal("согласие требуется без ссылок")
	}
	if _, err := e.c.Trial(ctx, e.user.ID); err != nil {
		t.Fatalf("пробный: %v", err)
	}
}

// Пока абонент не согласился, покупка, пополнение и пробный закрыты, после согласия открыты.
func TestLegalBlocksPurchasesUntilAccepted(t *testing.T) {
	ctx := context.Background()
	e := newPayEnv(t)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	e.topup(t, 1000)
	setLegal(t, e, "legal.offer_url", "https://example.com/offer", "legal.privacy_url", "https://example.com/privacy")

	terms, on := e.c.LegalTerms()
	if !on || terms.OfferURL != "https://example.com/offer" || terms.PrivacyURL != "https://example.com/privacy" || terms.Version != "1" {
		t.Fatalf("условия: %+v %v", terms, on)
	}
	u, _ := e.c.User(ctx, e.user.ID)
	if !e.c.LegalNeeded(u) {
		t.Fatal("согласие не требуется")
	}
	if _, err := e.c.Buy(ctx, e.user.ID, tr.ID, 30); !errors.Is(err, core.ErrLegalRequired) {
		t.Fatalf("покупка: %v", err)
	}
	if _, err := e.c.BuyOrRemember(ctx, e.user.ID, tr.ID, 30, tr.Periods[0].Price, "auto-0000000000000001"); !errors.Is(err, core.ErrLegalRequired) {
		t.Fatalf("покупка с ключом: %v", err)
	}
	if _, err := e.c.Trial(ctx, e.user.ID); !errors.Is(err, core.ErrLegalRequired) {
		t.Fatalf("пробный: %v", err)
	}
	if _, _, err := e.c.CreatePayment(ctx, e.user.ID, "fake", 30000); !errors.Is(err, core.ErrLegalRequired) {
		t.Fatalf("пополнение: %v", err)
	}
	if _, err := e.c.BuyTraffic(ctx, e.user.ID, 10); !errors.Is(err, core.ErrLegalRequired) {
		t.Fatalf("докупка: %v", err)
	}

	if err := e.c.AcceptLegal(ctx, e.user.ID, "1"); err != nil {
		t.Fatal(err)
	}
	u, _ = e.c.User(ctx, e.user.ID)
	if e.c.LegalNeeded(u) || u.LegalVersion != "1" || u.LegalAt.IsZero() {
		t.Fatalf("согласие не записано: %+v", u)
	}
	if _, err := e.c.Buy(ctx, e.user.ID, tr.ID, 30); err != nil {
		t.Fatalf("покупка после согласия: %v", err)
	}
	if _, _, err := e.c.CreatePayment(ctx, e.user.ID, "fake", 30000); err != nil {
		t.Fatalf("пополнение после согласия: %v", err)
	}
}

// Смена версии просит согласиться снова. Согласие на устаревшую версию не принимается.
func TestLegalNewVersionAsksAgain(t *testing.T) {
	ctx := context.Background()
	e := newPayEnv(t)
	setLegal(t, e, "legal.offer_url", "https://example.com/offer")
	if err := e.c.AcceptLegal(ctx, e.user.ID, "1"); err != nil {
		t.Fatal(err)
	}
	setLegal(t, e, "legal.version", "2")
	u, _ := e.c.User(ctx, e.user.ID)
	if !e.c.LegalNeeded(u) {
		t.Fatal("после смены версии согласие не запрошено")
	}
	if _, err := e.c.Trial(ctx, e.user.ID); !errors.Is(err, core.ErrLegalRequired) {
		t.Fatalf("пробный после смены версии: %v", err)
	}
	if err := e.c.AcceptLegal(ctx, e.user.ID, "1"); !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("согласие на старую версию: %v", err)
	}
	if err := e.c.AcceptLegal(ctx, e.user.ID, "2"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.Trial(ctx, e.user.ID); err != nil {
		t.Fatalf("пробный после согласия: %v", err)
	}
}

// Оплата, которая уже идёт, зачисляется и без нового согласия: деньги абонента не зависят от документов.
func TestLegalDoesNotBlockCredit(t *testing.T) {
	ctx := context.Background()
	e := newPayEnv(t)
	p, _, err := e.c.CreatePayment(ctx, e.user.ID, "fake", 30000)
	if err != nil {
		t.Fatal(err)
	}
	setLegal(t, e, "legal.offer_url", "https://example.com/offer")
	if err := e.c.Credit(ctx, "fake", core.GatewayEvent{ExternalID: p.ExternalID, ExtAmount: 30000, Status: core.PayPaid}); err != nil {
		t.Fatalf("зачисление: %v", err)
	}
	if e.balance(t) != 30000 {
		t.Fatal("оплата не зачислена")
	}
}
