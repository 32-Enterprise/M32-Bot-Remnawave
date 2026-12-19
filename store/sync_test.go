package store

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
	"github.com/32-Enterprise/worker/panel"
	"github.com/32-Enterprise/worker/panel/paneltest"
	"github.com/32-Enterprise/worker/pay/gatewaytest"
)

// TestSyncWithRealPanelClient прогоняет путь целиком на настоящих частях: ядро, SQLite, HTTP-клиент панели
// и фейковая панель 3.x. Покупка доходит до панели, ручная правка в панели откатывается сверкой.
func TestSyncWithRealPanelClient(t *testing.T) {
	s, uid := newCoreStore(t)
	ctx := context.Background()
	fake := paneltest.New(t, paneltest.V3)
	clock := coretest.NewClock(time.Now().UTC().Truncate(time.Second))
	c := core.New(core.Deps{
		Store: s, Clock: clock, Config: coretest.NewConfig(t),
		Panel:   panel.CoreAdapter{Client: panel.New(fake.URL(), paneltest.Token, nil)},
		OwnerID: 1,
	})

	tr, err := c.SaveTariff(ctx, c.ConsoleActor(), core.Tariff{Name: "Месяц", Active: true, Squads: []string{"11111111-1111-1111-1111-111111111111"},
		Periods: []core.Period{{Days: 30, Price: 100}}})

	if err != nil {
		t.Fatal(err)
	}
	if _, err := coretest.Adjust(ctx, c, uid, 100, "тест"); err != nil {
		t.Fatal(err)
	}
	sub, err := coretest.Buy(ctx, c, uid, tr.ID, 30)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.ProcessDue(ctx); err != nil {
		t.Fatal(err)
	}
	users := fake.Users()
	if len(users) != 1 || users[0].Username != "u1001" || users[0].Status != "ACTIVE" || !users[0].ExpireAt.Equal(sub.ExpiresAt) {
		t.Fatalf("в панели не то: %+v", users)
	}
	saved, _ := s.SubByUser(ctx, uid)
	if saved.PanelUUID == "" || saved.SubURL == "" {
		t.Fatalf("идентификатор и ссылка панели не сохранены: %+v", saved)
	}

	fake.Edit("u1001", func(u *paneltest.User) { u.ExpireAt = u.ExpireAt.Add(30 * 24 * time.Hour) })
	if n, err := c.Reconcile(ctx); err != nil || n != 1 {
		t.Fatalf("сверка: ждали одно расхождение, получили %d (%v)", n, err)
	}
	if _, err := c.ProcessDue(ctx); err != nil {
		t.Fatal(err)
	}
	if got := fake.Users()[0].ExpireAt; !got.Equal(sub.ExpiresAt) {
		t.Fatalf("сверка не вернула срок: %v вместо %v", got, sub.ExpiresAt)
	}
}

// Полный возврат оплаты, ушедшей на подписку, срезает срок до этого момента: абонент отключается в панели обеих
// версий, задача синхронизации выполняется, а не повторяется.
func TestRefundCutDisablesPanelUser(t *testing.T) {
	for _, gen := range []paneltest.Generation{paneltest.V2, paneltest.V3} {
		t.Run(fmt.Sprintf("v%d", gen), func(t *testing.T) {
			s, uid := newCoreStore(t)
			ctx := context.Background()
			fake := paneltest.New(t, gen)
			cfg := coretest.NewConfig(t)
			if err := cfg.Set("fake.enabled", "true"); err != nil {
				t.Fatal(err)
			}
			gw := &gatewaytest.Fake{Secret: "s", Paid: map[string]bool{}}
			c := core.New(core.Deps{Store: s, Clock: coretest.NewClock(time.Now().UTC().Truncate(time.Second)), Config: cfg,
				Panel: panel.CoreAdapter{Client: panel.New(fake.URL(), paneltest.Token, nil)}, Gateways: []core.Gateway{gw}, OwnerID: 1})
			tr, err := c.SaveTariff(ctx, c.ConsoleActor(), core.Tariff{Name: "Месяц", Active: true, Squads: []string{"11111111-1111-1111-1111-111111111111"},
				Periods: []core.Period{{Days: 30, Price: 10000}}})
			if err != nil {
				t.Fatal(err)
			}
			p, _, err := c.CreatePayment(ctx, uid, "fake", 10000)
			if err != nil {
				t.Fatal(err)
			}
			if err := c.Credit(ctx, "fake", core.GatewayEvent{ExternalID: p.ExternalID, ExtAmount: 10000, Status: core.PayPaid}); err != nil {
				t.Fatal(err)
			}
			if _, err := coretest.Buy(ctx, c, uid, tr.ID, 30); err != nil {
				t.Fatal(err)
			}
			if _, err := c.ProcessDue(ctx); err != nil {
				t.Fatal(err)
			}
			if err := c.Credit(ctx, "fake", core.GatewayEvent{ExternalID: p.ExternalID, ExtAmount: 10000, Status: core.PayRefunded}); err != nil {
				t.Fatal(err)
			}
			if _, err := c.ProcessDue(ctx); err != nil {
				t.Fatal(err)
			}
			if users := fake.Users(); len(users) != 1 || users[0].Status != "DISABLED" {
				t.Fatalf("после возврата в панели: %+v", users)
			}
			if n, err := NewInspector(s).Pending(ctx, core.KindPanelSync); err != nil || n != 0 {
				t.Fatalf("незавершённых синхронизаций %d (%v)", n, err)
			}
		})
	}
}
