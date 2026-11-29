package main

import (
	"io"
	"log/slog"
	"testing"

	"github.com/32-Enterprise/worker/core/coretest"
)

// Кассы семейства FreeKassa принимают уведомления только с адресов кассы.
func TestFreeKassaFamilyRestrictedByIP(t *testing.T) {
	tl := newTelegram(func() string { return "1:x" }, "http://tg.invalid", "https://w.example", func() bool { return false },
		slog.New(slog.NewTextHandler(io.Discard, nil)))
	list := gateways(coretest.NewConfig(t), tl, "https://w.example")
	for _, name := range []string{"freekassa", "kassaai"} {
		found := false
		for _, g := range list {
			if g.Name() != name {
				continue
			}
			found = true
			r, ok := g.(interface{ IPRestricted() bool })
			if !ok || !r.IPRestricted() {
				t.Errorf("%s: фильтр адресов уведомлений не включён", name)
			}
		}
		if !found {
			t.Errorf("кассы %s нет", name)
		}
	}
}
