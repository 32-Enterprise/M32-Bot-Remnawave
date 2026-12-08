package core_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

// Свой дизайн не ответил у абонента: в журнале Worker одна запись на сессию с причиной, повтор той же сессии
// ничего не пишет, другая сессия пишет свою. Причина только из списка.
func TestDesignFailedOncePerSession(t *testing.T) {
	var log bytes.Buffer
	st := newStore(t)
	c := core.New(core.Deps{Store: st, Clock: coretest.NewClock(t0), Config: coretest.NewConfig(t), Panel: coretest.NewPanel(),
		OwnerID: owner, Log: slog.New(slog.NewTextHandler(&log, nil))})
	ctx := context.Background()
	u, err := c.Register(ctx, 1001, "ivan", "ru")
	if err != nil {
		t.Fatal(err)
	}
	if err := c.DesignFailed(ctx, u.ID, "s1", "timeout"); err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(log.String(), "reason=timeout"); n != 1 {
		t.Fatalf("первая запись: %d в %q", n, log.String())
	}
	if err := c.DesignFailed(ctx, u.ID, "s1", "load"); err != nil {
		t.Fatal(err)
	}
	if strings.Count(log.String(), "свой дизайн") != 1 {
		t.Fatalf("повтор той же сессии записан: %q", log.String())
	}
	if err := c.DesignFailed(ctx, u.ID, "s2", "load"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(log.String(), "reason=load") || strings.Count(log.String(), "свой дизайн") != 2 {
		t.Fatalf("другая сессия: %q", log.String())
	}
	if err := c.DesignFailed(ctx, u.ID, "s5", "ready"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(log.String(), "reason=ready") {
		t.Fatalf("hello без ready: %q", log.String())
	}
	for _, bad := range []string{"", "other", strings.Repeat("x", 100)} {
		if err := c.DesignFailed(ctx, u.ID, "s3", bad); !errors.Is(err, core.ErrInvalid) {
			t.Fatalf("причина %q: %v", bad, err)
		}
	}
	if err := c.DesignFailed(ctx, u.ID, "", "load"); !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("без сессии: %v", err)
	}
	if err := c.DesignFailed(ctx, 99999, "s4", "load"); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("нет абонента: %v", err)
	}
}
