package core_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// По умолчанию включено всё, выключенный раздел пропадает из списка и даёт E1007, неизвестный раздел выключен.
func TestFeatures(t *testing.T) {
	e := newEnv(t)
	all := []string{"app", "balance", "devices", "gifts", "lang", "promo", "referrals", "support", "trial"}
	if got := e.c.Features(); !slices.Equal(got, all) {
		t.Fatalf("умолчание: %v", got)
	}
	for _, key := range []string{"feature.promo", "trial.enabled", "gifts.enabled"} {
		if err := e.cfg.Set(key, "false"); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{"app", "balance", "devices", "lang", "referrals", "support"}
	if got := e.c.Features(); !slices.Equal(got, want) {
		t.Fatalf("после выключения: %v", got)
	}
	if err := e.c.Need(core.FeaturePromo); !errors.Is(err, core.ErrFeatureOff) {
		t.Fatalf("промокоды выключены: %v", err)
	}
	if err := e.c.Need(core.FeatureApp); err != nil {
		t.Fatalf("Mini App включён: %v", err)
	}
	if e.c.Feature("опечатка") || !errors.Is(e.c.Need("опечатка"), core.ErrFeatureOff) {
		t.Fatal("неизвестный раздел должен быть выключен")
	}
}
