package core_test

import (
	"context"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

// passPanel это панель, которая на первом чтении зовёт during: так тест меняет подписку, пока идёт проход сверки.
type passPanel struct {
	*coretest.Panel
	during func()
}

func (p *passPanel) Get(ctx context.Context, u core.PanelUser) (core.PanelResult, error) {
	if f := p.during; f != nil {
		p.during = nil
		f()
	}
	return p.Panel.Get(ctx, u)
}

// Проход сверки идёт долго, и за это время подписку продлили, у неё вышел срок или поправили лимиты её тарифа, а панель
// это уже знает. Это не расхождение: тревоги и лишней синхронизации нет.
func TestReconcileIgnoresChangeDuringPass(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name   string
		during func(t *testing.T, e *env, other core.User, tr core.Tariff)
	}{
		{"продлили", func(t *testing.T, e *env, other core.User, tr core.Tariff) {
			if _, err := e.c.AdminAdjust(ctx, core.AsActor(1), other.ID, 10000, "тест"); err != nil {
				t.Fatal(err)
			}
			if _, err := e.c.Buy(ctx, other.ID, tr.ID, 30); err != nil {
				t.Fatal(err)
			}
			e.process(t)
		}},
		{"вышел срок", func(t *testing.T, e *env, _ core.User, _ core.Tariff) {
			e.clock.Add(2 * time.Minute)
			e.panel.Edit("u2002", func(u *core.PanelUser) { u.Enabled = false })
		}},
		{"поправили тариф", func(t *testing.T, e *env, _ core.User, tr core.Tariff) {
			tr.Devices = 5
			if _, err := e.c.SaveTariff(ctx, core.AsActor(owner), tr); err != nil {
				t.Fatal(err)
			}
			e.process(t)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t)
			tr := e.limitedTariff(t)
			e.topup(t, 10000)
			if _, err := e.c.Buy(ctx, e.user.ID, tr.ID, 30); err != nil {
				t.Fatal(err)
			}
			other, err := e.c.Register(ctx, 2002, "petr", "ru")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := e.c.AdminAdjust(ctx, core.AsActor(1), other.ID, 10000, "тест"); err != nil {
				t.Fatal(err)
			}
			if _, err := e.c.Buy(ctx, other.ID, tr.ID, 30); err != nil {
				t.Fatal(err)
			}
			e.process(t)
			e.clock.Add(30*24*time.Hour - 30*time.Second) // до конца обеих подписок полминуты

			p := &passPanel{Panel: e.panel}
			p.during = func() { tc.during(t, e, other, tr) }
			c := core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: p, Notifier: e.notes, OwnerID: owner})
			if n, err := c.Reconcile(ctx); err != nil || n != 0 {
				t.Fatalf("расхождений %d (%v), ждали 0", n, err)
			}
			if n := e.st.Pending(core.KindPanelSync); n != 0 {
				t.Fatalf("сверка поставила синхронизаций: %d", n)
			}
			e.process(t)
			for _, a := range e.notes.ToAdmins {
				if a.Key == "admin.panel_diff" {
					t.Fatalf("тревога о расхождениях: %+v", a)
				}
			}
		})
	}
}
