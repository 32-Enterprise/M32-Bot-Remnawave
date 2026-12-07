package bot

import (
	"context"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Потерял ссылку: владелец присылает боту /admin в личке и получает ссылку ворот с кнопкой копирования, помощник
// команды тоже. Абоненту и в группе бот ссылку не даёт и об админке не говорит: /admin для них как незнакомая
// команда. Ни абонент, ни помощник тревоги владельцу не будят: отказов в журнале нет.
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
		t.Fatalf("владелец не получил ссылку: %s", strings.ReplaceAll(got, link.URL, "<ссылка ворот>"))
	}

	e.text(t, userTg, "/admin")
	if got := render(e.api.take()); strings.Contains(got, "/admin/") || got == "" {
		t.Fatalf("абонент получил адрес админки или ничего, ответ пустой: %v", got == "")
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
	if got := render(e.api.take()); !strings.Contains(got, "<code>"+link.URL+"</code>") {
		t.Fatal("помощник команды не получил ссылку")
	}
	denied, err := e.c.Audit(ctx, e.c.ConsoleActor(), core.AuditFilter{Action: "denied:admin.gate.link"}, 0)
	if err != nil || len(denied.Items) != 0 {
		t.Fatalf("отказы в журнале: %d %v", len(denied.Items), err)
	}

	e.group(t, -100, owner, false, "/admin", nil)
	if got := render(e.api.take()); strings.Contains(got, "/admin/") {
		t.Fatal("ссылка в группе")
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
