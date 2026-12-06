package bot

import (
	"context"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Потерял ссылку: владелец присылает боту /admin в личке и получает ссылку ворот с кнопкой копирования. Абоненту,
// помощнику и команде в группе бот ссылку не даёт и об админке не говорит: /admin для них как незнакомая команда.
func TestAdminLinkCommand(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	e.start(t)
	e.api.take()

	e.text(t, owner, "/admin")
	got := render(e.api.take())
	link, err := e.c.AdminGateLink(ctx, e.c.ConsoleActor())
	if err != nil || !link.On {
		t.Fatalf("ворота: %+v %v", link, err)
	}
	if !strings.Contains(got, "<code>"+link.URL+"</code>") || !strings.Contains(got, "⧉ "+link.URL) {
		t.Fatalf("владелец не получил ссылку: %s", got)
	}

	e.text(t, userTg, "/admin")
	if got := render(e.api.take()); strings.Contains(got, "/admin/") || got == "" {
		t.Fatalf("абонент: %s", got)
	}

	id, err := e.c.RequestAddHelper(ctx, e.c.ConsoleActor(), 50, []core.Perm{core.PermUsers}, "helper password 1")
	if err != nil {
		t.Fatal(err)
	}
	if err := e.c.AnswerConfirm(ctx, id.ID, owner, true); err != nil {
		t.Fatal(err)
	}
	e.api.take()
	e.text(t, 50, "/admin")
	if got := render(e.api.take()); strings.Contains(got, "/admin/g/") || got == "" {
		t.Fatalf("помощник: %s", got)
	}

	e.group(t, -100, owner, false, "/admin", nil)
	if got := render(e.api.take()); strings.Contains(got, "/admin/") {
		t.Fatalf("ссылка в группе: %s", got)
	}

	// Ворота выключены командой сервера: владелец получает адрес админки и подсказку, как включить ворота.
	if err := e.c.AdminGateOff(ctx); err != nil {
		t.Fatal(err)
	}
	e.text(t, owner, "/admin")
	if got := render(e.api.take()); !strings.Contains(got, "<code>/admin/</code>") || !strings.Contains(got, "worker admin gate rotate") {
		t.Fatalf("при выключенных воротах: %s", got)
	}
}
