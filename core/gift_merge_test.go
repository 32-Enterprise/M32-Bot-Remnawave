package core_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Подарок получателю в мягком доступе: срок считается от прежней даты, мягкий доступ снимается, абонент возвращается
// в панель на своих лимитах.
func TestClaimGiftInGrace(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	graceOn(t, e)
	sub := e.boughtLimited(t)
	end := sub.ExpiresAt
	tr, _ := e.c.Tariff(ctx, sub.TariffID)
	buyer := newEnvUser(t, e, 2002)
	if _, err := e.c.AdminAdjust(ctx, core.AsActor(owner), buyer, 10000, "тест"); err != nil {
		t.Fatal(err)
	}
	if err := e.cfg.Set("gifts.ttl_days", "90"); err != nil {
		t.Fatal(err)
	}
	out, err := e.c.BuyGift(ctx, buyer, tr.ID, 30, periodPrice(tr, 30), giftKey)
	if err != nil {
		t.Fatal(err)
	}
	e.clock.Add(30*gDay + time.Minute)
	if _, err := e.c.ExpireDue(ctx); err != nil {
		t.Fatal(err)
	}
	if cur, _ := e.c.Sub(ctx, e.user.ID); cur.GraceUntil.IsZero() {
		t.Fatalf("мягкий доступ не включился: %+v", cur)
	}

	got, err := e.c.ClaimGift(ctx, e.user.ID, out.Code)
	if err != nil || got.Queued {
		t.Fatalf("получение: %+v %v", got, err)
	}
	cur, _ := e.c.Sub(ctx, e.user.ID)
	if !cur.GraceUntil.IsZero() || cur.Status != core.SubActive || !cur.ExpiresAt.Equal(end.Add(30*gDay)) {
		t.Fatalf("после подарка в мягком доступе: %+v", cur)
	}
	e.process(t)
	pu, _ := e.panel.User("u1001")
	if !pu.Enabled || !pu.ExpireAt.Equal(end.Add(30*gDay)) || pu.TrafficBytes != 100<<30 {
		t.Fatalf("панель после подарка: %+v", pu)
	}
}

// Получение подарка, как и покупка, требует согласия с документами, если ссылки заданы.
func TestGiftNeedsLegalConsent(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	e.topup(t, 1000)
	code := giftFor(t, e, tr, 30, giftKey)
	friend := newEnvUser(t, e, 2002)
	if err := e.cfg.Set("legal.offer_url", "https://example.com/offer"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.ClaimGift(ctx, friend, code); !errors.Is(err, core.ErrLegalRequired) {
		t.Fatalf("получение без согласия: %v", err)
	}
	if _, err := e.c.BuyGift(ctx, e.user.ID, tr.ID, 30, periodPrice(tr, 30), "gift-key-0000000002"); !errors.Is(err, core.ErrLegalRequired) {
		t.Fatalf("покупка без согласия: %v", err)
	}
	if _, err := e.c.Sub(ctx, friend); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("подписка появилась без согласия: %v", err)
	}
	// Отказ по согласию попытку не считает: подарок остаётся целым и после согласия получается.
	terms, _ := e.c.LegalTerms()
	if err := e.c.AcceptLegal(ctx, friend, terms.Version); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.ClaimGift(ctx, friend, code); err != nil {
		t.Fatalf("получение после согласия: %v", err)
	}
	if err := e.c.AcceptLegal(ctx, e.user.ID, terms.Version); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.BuyGift(ctx, e.user.ID, tr.ID, 30, periodPrice(tr, 30), "gift-key-0000000002"); err != nil {
		t.Fatalf("покупка после согласия: %v", err)
	}
}
