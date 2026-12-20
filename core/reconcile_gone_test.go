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

// Под номером абонента в панели оказался другой пользователь: панель восстановили из копии или переехали на новую,
// а номера в 3.x идут заново. Сверка считает абонента пропавшим и другого пользователя не трогает: живую подписку
// синхронизация заводит заново со своей ссылкой, у истёкшей расхождения нет.
func TestReconcileLeavesOtherUserBehindRef(t *testing.T) {
	ctx := context.Background()
	other := func(e *env, ref string) time.Time {
		until := e.clock.Now().Add(90 * 24 * time.Hour)
		e.panel.Remove(ref)
		e.panel.AddListed(core.PanelEntry{Ref: ref, Username: "u777", TgID: 777, Status: "ACTIVE", ExpireAt: until, Devices: 5})
		return until
	}
	untouched := func(t *testing.T, e *env, ref string, until time.Time) {
		t.Helper()
		if o, _ := e.panel.User("u777"); o.Ref != ref || o.TgID != 777 || !o.Enabled || !o.ExpireAt.Equal(until) || o.Devices != 5 {
			t.Fatalf("другой пользователь изменён: %+v", o)
		}
	}
	t.Run("живая подписка", func(t *testing.T) {
		e := newEnv(t)
		sub := e.bought(t)
		until := other(e, sub.PanelUUID)
		if n, err := e.c.Reconcile(ctx); err != nil || n != 1 {
			t.Fatalf("ждали одно расхождение, получили %d (%v)", n, err)
		}
		e.process(t)
		untouched(t, e, sub.PanelUUID, until)
		own, ok := e.panel.User("u1001")
		if !ok || !own.Enabled || !own.ExpireAt.Equal(sub.ExpiresAt) {
			t.Fatalf("абонент не заведён заново: %+v (есть: %v)", own, ok)
		}
		fresh, err := e.c.Sub(ctx, e.user.ID)
		if err != nil || fresh.PanelUUID != own.Ref || fresh.SubURL == "" || fresh.SubURL == sub.SubURL {
			t.Fatalf("подписка ведёт на %q (%s), а не на %q (%v)", fresh.PanelUUID, fresh.SubURL, own.Ref, err)
		}
		if n, err := e.c.Reconcile(ctx); err != nil || n != 0 {
			t.Fatalf("после синхронизации остались расхождения: %d (%v)", n, err)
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
		until := other(e, sub.PanelUUID)
		if n, err := e.c.Reconcile(ctx); err != nil || n != 0 {
			t.Fatalf("другой пользователь под номером истёкшей подписки считается расхождением: %d (%v)", n, err)
		}
		e.process(t)
		untouched(t, e, sub.PanelUUID, until)
		if fresh, err := e.c.Sub(ctx, e.user.ID); err != nil || fresh.PanelUUID != "" || fresh.SubURL != sub.SubURL {
			t.Fatalf("номер другого пользователя не сброшен: %q, ссылка %s (%v)", fresh.PanelUUID, fresh.SubURL, err)
		}
	})
}
