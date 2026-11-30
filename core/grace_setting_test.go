package core_test

import (
	"context"
	"errors"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Мягкий доступ без сквада не включается: абонент остался бы без серверов.
func TestGraceNeedsSquad(t *testing.T) {
	ctx := context.Background()
	e := newCfgEnv(t)
	if _, err := e.c.SetSetting(ctx, core.AsActor(owner), "grace.enabled", "true"); !errors.Is(err, core.ErrGraceNoSquad) {
		t.Fatalf("включили без сквада: %v", err)
	}
	if e.cfg.Bool("grace.enabled") {
		t.Fatal("настройка включилась")
	}
	if _, err := e.c.SetSetting(ctx, core.AsActor(owner), "grace.squads", "sq-grace"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.SetSetting(ctx, core.AsActor(owner), "grace.enabled", "true"); err != nil {
		t.Fatalf("со сквадом: %v", err)
	}
	// Сквад нельзя стереть, пока мягкий доступ включён.
	if _, err := e.c.SetSetting(ctx, core.AsActor(owner), "grace.squads", " , "); !errors.Is(err, core.ErrGraceNoSquad) {
		t.Fatalf("стёрли сквад при включённом: %v", err)
	}
	if _, err := e.c.ResetSetting(ctx, core.AsActor(owner), "grace.squads"); !errors.Is(err, core.ErrGraceNoSquad) {
		t.Fatalf("сбросили сквад при включённом: %v", err)
	}
	if _, err := e.c.SetSetting(ctx, core.AsActor(owner), "grace.enabled", "false"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.ResetSetting(ctx, core.AsActor(owner), "grace.squads"); err != nil {
		t.Fatalf("сброс при выключенном: %v", err)
	}
}
