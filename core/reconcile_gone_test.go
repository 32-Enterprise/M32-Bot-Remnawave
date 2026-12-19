package core_test

import (
	"context"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Абонента с живой подпиской удалили в панели (руками, восстановлением панели из старой копии, переездом на новую):
// сверка считает это расхождением, синхронизация создаёт его заново по базе, админ получает сообщение. У истёкшей
// подписки доступа и так нет: её пропажа в панели не расхождение.
func TestReconcileRestoresUserDeletedInPanel(t *testing.T) {
	ctx := context.Background()
	t.Run("живая подписка", func(t *testing.T) {
		e := newEnv(t)
		sub := e.bought(t)
		e.panel.Remove(sub.PanelUUID)
		n, err := e.c.Reconcile(ctx)
		if err != nil || n != 1 {
			t.Fatalf("ждали одно расхождение, получили %d (%v)", n, err)
		}
		if p := e.st.Pending(core.KindPanelSync); p != 1 {
			t.Fatalf("синхронизаций в очереди %d, ждали 1", p)
		}
		e.process(t)
		pu, ok := e.panel.User("u1001")
		if !ok || !pu.Enabled || !pu.ExpireAt.Equal(sub.ExpiresAt) {
			t.Fatalf("абонент не вернулся в панель: %+v (есть: %v)", pu, ok)
		}
		fresh, err := e.c.Sub(ctx, e.user.ID)
		if err != nil || fresh.PanelUUID == sub.PanelUUID || fresh.SubURL == "" || fresh.SubURL == sub.SubURL {
			t.Fatalf("новая ссылка из панели не сохранена: было %s, стало %s (%v)", sub.SubURL, fresh.SubURL, err)
		}
		if len(e.notes.ToAdmins) != 1 || e.notes.ToAdmins[0].Key != "admin.panel_diff" {
			t.Fatalf("админ не узнал о расхождении: %+v", e.notes.ToAdmins)
		}
		if n, err := e.c.Reconcile(ctx); err != nil || n != 0 {
			t.Fatalf("после восстановления остались расхождения: %d (%v)", n, err)
		}
	})
	t.Run("истёкшая подписка", func(t *testing.T) {
		e := newEnv(t)
		sub := e.bought(t)
		e.clock.Add(31 * 24 * time.Hour)
		if _, err := e.c.ExpireDue(ctx); err != nil {
			t.Fatal(err)
		}
		e.process(t)
		e.panel.Remove(sub.PanelUUID)
		if n, err := e.c.Reconcile(ctx); err != nil || n != 0 {
			t.Fatalf("пропажа истёкшей подписки в панели считается расхождением: %d (%v)", n, err)
		}
		if p := e.st.Pending(core.KindPanelSync); p != 0 {
			t.Fatalf("синхронизаций в очереди %d, ждали 0", p)
		}
	})
}
