package core_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Сохранение промокода из формы, открытой до того, как другой админ код выключил, код снова не включает.
func TestPromoStaleFormKeepsDisabled(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	helperWith(t, e, 50, core.PermPromo)
	if _, err := e.c.SavePromo(ctx, core.AsActor(owner), core.Promo{Code: "DAYS0042", Kind: core.PromoDays, Value: 7, MaxUses: 50, Active: true}); err != nil {
		t.Fatal(err)
	}
	page, err := e.c.Promos(ctx, core.AsActor(owner), 0) // форма владельца открыта: код включён
	if err != nil || len(page.Items) != 1 {
		t.Fatalf("%+v %v", page, err)
	}
	form := page.Items[0]
	if _, err := e.c.SetPromoActive(ctx, core.AsActor(50), form.ID, false); err != nil {
		t.Fatal(err)
	}
	form.ExpiresAt = e.clock.Now().Add(14 * 24 * time.Hour)
	_, err = e.c.SavePromo(ctx, core.AsActor(owner), form)
	after, _ := e.c.Promos(ctx, core.AsActor(owner), 0)
	if len(after.Items) != 1 || after.Items[0].Active {
		t.Fatalf("код снова включён: %+v", after.Items)
	}
	if _, aerr := e.c.ApplyPromo(ctx, e.user.ID, "DAYS0042"); !errors.Is(aerr, core.ErrPromoNotFound) {
		t.Fatalf("выключенный код принимается: %v", aerr)
	}
	if !errors.Is(err, core.ErrPromoChanged) {
		t.Fatalf("сохранение из устаревшей формы: %v, ждали ErrPromoChanged", err)
	}
}
