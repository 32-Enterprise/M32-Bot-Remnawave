package bot

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Перенесённая подписка показывает лимиты из панели, без автопродления и докупки.
func TestImportedSubScreen(t *testing.T) {
	e := newEnv(t)
	e.set(t, "addons.traffic", "10:15000", "addons.device_month", "10000")
	e.start(t)
	e.panel.AddListed(core.PanelEntry{Ref: "r1", Username: "old_one", TgID: userTg, Status: "ACTIVE",
		ExpireAt: t0.Add(45 * 24 * time.Hour), CreatedAt: t0.Add(-100 * 24 * time.Hour), SubURL: "https://sub.example/r1",
		TrafficBytes: 50 << 30, Devices: 3, Reset: "MONTH"})
	if _, err := e.c.ImportPanel(context.Background(), e.c.ConsoleActor(), true); err != nil {
		t.Fatal(err)
	}
	e.press(t, userTg, 5, "sub")
	got := e.api.take()
	golden(t, "sub_imported", got)
	if s := render(got); strings.Contains(s, "→ ar:") || strings.Contains(s, "→ at]") || strings.Contains(s, "→ ad]") {
		t.Fatalf("у перенесённой подписки автопродление или докупка: %s", s)
	}
}

// «Да» на импорт из панели: кнопки сразу сменяются на «Импорт идёт, итог придёт сюда», импорт идёт в фоне, итог
// приходит владельцу отдельным сообщением.
func TestImportYesAnswersAtOnce(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	e.panel.AddListed(core.PanelEntry{Ref: "r1", Username: "old_one", TgID: 2001, Status: "ACTIVE",
		ExpireAt: t0.Add(45 * 24 * time.Hour), CreatedAt: t0.Add(-100 * 24 * time.Hour), SubURL: "https://sub.example/r1",
		TrafficBytes: 50 << 30, Devices: 3, Reset: "MONTH"})
	p, err := e.c.RequestImport(ctx, e.c.ConsoleActor())
	if err != nil {
		t.Fatal(err)
	}
	e.sync(t)
	yes, msg := fmt.Sprintf("cf:%d:y", p.ID), 0
	for _, c := range e.api.take() {
		if strings.Contains(render([]call{c}), yes) {
			msg = c.msg
		}
	}
	if msg == 0 {
		t.Fatal("владельцу не пришла заявка с кнопками")
	}
	e.pressIn(t, owner, owner, msg, yes)
	pressed := e.api.take()
	e.c.Settle()
	if _, err := e.c.UserByTg(ctx, 2001); err != nil {
		t.Fatalf("импорт не прошёл: %v", err)
	}
	e.sync(t)
	golden(t, "import_started", append(pressed, e.api.take()...))
}
