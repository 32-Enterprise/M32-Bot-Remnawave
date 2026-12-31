package core_test

import (
	"context"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Ссылку подписки, которую сменили в панели (перевыпуск в панели, новый домен подписок), сверка записывает в базу.
// Это не расхождение: панель она не трогает и админу о нём не пишет.
func TestReconcileTakesLinkChangedInPanel(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	sub := e.bought(t)
	got, err := e.panel.RevokeLink(ctx, core.PanelUser{Ref: sub.PanelUUID, Username: "u1001"})
	if err != nil || got.SubURL == sub.SubURL {
		t.Fatalf("ссылка в панели %q (%v)", got.SubURL, err)
	}
	e.st.DropTasks()
	if n, err := e.c.Reconcile(ctx); err != nil || n != 0 {
		t.Fatalf("сверка: расхождений %d (%v)", n, err)
	}
	fresh, err := e.c.Sub(ctx, e.user.ID)
	if err != nil || fresh.SubURL != got.SubURL {
		t.Fatalf("ссылка в базе %q, в панели %q (%v)", fresh.SubURL, got.SubURL, err)
	}
	if n := len(e.st.Tasks()); n != 0 {
		t.Fatalf("сверка поставила задач: %d", n)
	}
}
