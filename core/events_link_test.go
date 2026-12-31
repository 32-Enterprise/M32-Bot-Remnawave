package core_test

import (
	"context"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Перевыпуск ссылки в панели: событие своего абонента со ссылкой, которой нет в базе, ставит синхронизацию, и она
// записывает ссылку, которую панель выдаёт сейчас. Событие с той же ссылкой и событие другого пользователя под этим
// номером ничего не ставят.
func TestPanelEventLinkRevoked(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	sub := e.bought(t)
	e.st.DropTasks()
	ev := core.PanelEvent{Scope: "user", Name: core.EventLinkRevoked, TgID: 1001, Username: "u1001",
		PanelUUID: sub.PanelUUID, SubURL: sub.SubURL}
	if err := e.c.HandlePanelEvent(ctx, ev); err != nil || len(e.st.Tasks()) != 0 {
		t.Fatalf("та же ссылка: задач %d (%v)", len(e.st.Tasks()), err)
	}
	got, err := e.panel.RevokeLink(ctx, core.PanelUser{Ref: sub.PanelUUID, Username: "u1001"})
	if err != nil {
		t.Fatal(err)
	}
	other := ev
	other.TgID, other.Username, other.SubURL = 2002, "u2002", got.SubURL
	if err := e.c.HandlePanelEvent(ctx, other); err != nil || len(e.st.Tasks()) != 0 {
		t.Fatalf("другой пользователь под номером: задач %d (%v)", len(e.st.Tasks()), err)
	}
	ev.SubURL = got.SubURL
	if err := e.c.HandlePanelEvent(ctx, ev); err != nil || e.st.Pending(core.KindPanelSync) != 1 {
		t.Fatalf("перевыпуск: синхронизаций %d (%v)", e.st.Pending(core.KindPanelSync), err)
	}
	e.process(t)
	fresh, err := e.c.Sub(ctx, e.user.ID)
	if err != nil || fresh.SubURL != got.SubURL {
		t.Fatalf("ссылка в базе %q, в панели %q (%v)", fresh.SubURL, got.SubURL, err)
	}
}
