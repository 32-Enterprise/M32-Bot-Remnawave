package core_test

import (
	"context"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

// emptyPanel отвечает на синхронизацию и чтение пустым абонентом без ошибки, как панель за перенаправлением.
type emptyPanel struct{ *coretest.Panel }

func (emptyPanel) Sync(context.Context, core.PanelUser) (core.PanelResult, error) {
	return core.PanelResult{}, nil
}

func (emptyPanel) Get(context.Context, core.PanelUser) (core.PanelResult, error) {
	return core.PanelResult{}, nil
}

// Пустой ответ панели не стирает у подписки номер и ссылку: сверка не считает его расхождением, а синхронизация
// не закрывает задачу и повторит её.
func TestEmptyPanelAnswerKeepsSub(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	sub := e.bought(t)
	c := core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: emptyPanel{e.panel}, Notifier: e.notes, OwnerID: owner})
	if n, err := c.Reconcile(ctx); err != nil || n != 0 {
		t.Fatalf("пустой ответ панели посчитан расхождением: %d (%v)", n, err)
	}
	if _, err := c.Buy(ctx, e.user.ID, sub.TariffID, 30); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ProcessDue(ctx); err != nil {
		t.Fatal(err)
	}
	if n := e.st.Pending(core.KindPanelSync); n != 1 {
		t.Fatalf("синхронизация с пустым ответом закрыта: в очереди %d", n)
	}
	fresh, err := c.Sub(ctx, e.user.ID)
	if err != nil || fresh.PanelUUID != sub.PanelUUID || fresh.SubURL != sub.SubURL {
		t.Fatalf("подписка %q %s, была %q %s (%v)", fresh.PanelUUID, fresh.SubURL, sub.PanelUUID, sub.SubURL, err)
	}
}
