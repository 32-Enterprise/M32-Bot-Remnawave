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

// Абонент без Telegram привязал Telegram: в панели он остаётся под почтовым именем, панель имя при обновлении не
// меняет. Панель обновили с 2.x до 3.x, и сохранённый uuid не годится: синхронизация находит пользователя по
// почтовому имени и не заводит второго.
func TestLinkedEmailUserKeepsOnePanelUser(t *testing.T) {
	s, _ := newCoreStore(t)
	ctx := context.Background()
	fake := paneltest.New(t, paneltest.V3)
	clock := coretest.NewClock(time.Now().UTC().Truncate(time.Second))
	c := core.New(core.Deps{Store: s, Clock: clock, Config: coretest.NewConfig(t),
		Panel: panel.CoreAdapter{Client: panel.New(fake.URL(), paneltest.Token, nil)}, OwnerID: 1})
	var uid int64
	err := s.Tx(ctx, func(tx core.Tx) error {
		var err error
		uid, err = tx.CreateUser(core.User{Email: "ivan@example.com", EmailVerifiedAt: clock.Now(), Lang: "ru", RefCode: "mail1", CreatedAt: clock.Now()})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	tr, err := c.SaveTariff(ctx, c.ConsoleActor(), core.Tariff{Name: "Месяц", Active: true, Squads: []string{"11111111-1111-1111-1111-111111111111"},
		Periods: []core.Period{{Days: 30, Price: 100}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := coretest.Adjust(ctx, c, uid, 100, "тест"); err != nil {
		t.Fatal(err)
	}
	if _, err := coretest.Buy(ctx, c, uid, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	process := func() {
		t.Helper()
		if _, err := c.ProcessDue(ctx); err != nil {
			t.Fatal(err)
		}
	}
	process()
	users := fake.Users()
	if len(users) != 1 || users[0].TelegramID != 0 {
		t.Fatalf("в панели не то: %+v", users)
	}
	mailName := users[0].Username

	link, err := c.LinkTgStart(ctx, uid)
	if err != nil {
		t.Fatal(err)
	}
	p, err := c.LinkTgOpen(ctx, link.Nonce, 777)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.LinkTgConfirm(ctx, p.ID, 777, ""); err != nil {
		t.Fatal(err)
	}
	process()
	if users = fake.Users(); len(users) != 1 || users[0].Username != mailName || users[0].TelegramID != 777 {
		t.Fatalf("после привязки Telegram: %+v", users)
	}

	if _, err := s.db.W.ExecContext(ctx, "UPDATE subscriptions SET panel_uuid = ? WHERE user_id = ?",
		"11111111-2222-3333-4444-555555555555", uid); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Reconcile(ctx); err != nil {
		t.Fatal(err)
	}
	process()
	if users = fake.Users(); len(users) != 1 {
		t.Fatalf("после обновления панели пользователей %d: %+v", len(users), users)
	}
	if saved, _ := s.SubByUser(ctx, uid); saved.PanelUUID != fake.Ref(mailName) {
		t.Fatalf("подписка ведёт на %q, а не на %q", saved.PanelUUID, fake.Ref(mailName))
	}
}

// Абонент без Telegram с номером меньше 10 попадает в панель: имя от трёх знаков, e01-e09, панель короче не примет.
func TestShortEmailUserCreatedInPanel(t *testing.T) {
	s, _ := newCoreStore(t)
	ctx := context.Background()
	fake := paneltest.New(t, paneltest.V3)
	clock := coretest.NewClock(time.Now().UTC().Truncate(time.Second))
	c := core.New(core.Deps{Store: s, Clock: clock, Config: coretest.NewConfig(t),
		Panel: panel.CoreAdapter{Client: panel.New(fake.URL(), paneltest.Token, nil)}, OwnerID: 1})
	var uid int64
	err := s.Tx(ctx, func(tx core.Tx) error {
		var err error
		uid, err = tx.CreateUser(core.User{Email: "ivan@example.com", EmailVerifiedAt: clock.Now(), Lang: "ru", RefCode: "mail1", CreatedAt: clock.Now()})
		return err
	})
	if err != nil || uid >= 10 {
		t.Fatalf("абонент %d: %v", uid, err)
	}
	tr, err := c.SaveTariff(ctx, c.ConsoleActor(), core.Tariff{Name: "Месяц", Active: true, Squads: []string{"11111111-1111-1111-1111-111111111111"},
		Periods: []core.Period{{Days: 30, Price: 100}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := coretest.Adjust(ctx, c, uid, 100, "тест"); err != nil {
		t.Fatal(err)
	}
	if _, err := coretest.Buy(ctx, c, uid, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ProcessDue(ctx); err != nil {
		t.Fatal(err)
	}
	want := fmt.Sprintf("e%02d", uid)
	if users := fake.Users(); len(users) != 1 || users[0].Username != want || users[0].Status != "ACTIVE" {
		t.Fatalf("в панели не то, ждали %s: %+v", want, users)
	}
}

// Переезд на новую панель 3.x с той же базой: номера в панели идут заново, и под номером абонента там другой
// пользователь. Сверка и синхронизация его не трогают, абонент заводится заново, подписка ведёт на его новый номер.
func TestNewPanelOtherUserBehindSavedID(t *testing.T) {
	s, uid := newCoreStore(t)
	ctx := context.Background()
	clock := coretest.NewClock(time.Now().UTC().Truncate(time.Second))
	cfg := coretest.NewConfig(t)
	world := func(p *paneltest.Panel) *core.Core {
		return core.New(core.Deps{Store: s, Clock: clock, Config: cfg,
			Panel: panel.CoreAdapter{Client: panel.New(p.URL(), paneltest.Token, nil)}, OwnerID: 1})
	}
	c := world(paneltest.New(t, paneltest.V3))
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
	saved, _ := s.SubByUser(ctx, uid)

	fresh := paneltest.New(t, paneltest.V3)
	until := clock.Now().Add(90 * 24 * time.Hour)
	if ref := fresh.Add(paneltest.User{Username: "u2002", TelegramID: 2002, Status: "ACTIVE", ExpireAt: until}); ref != saved.PanelUUID {
		t.Fatalf("у другого пользователя номер %s, ждали %s", ref, saved.PanelUUID)
	}
	c = world(fresh)
	if n, err := c.Reconcile(ctx); err != nil || n != 1 {
		t.Fatalf("сверка: ждали одно расхождение, получили %d (%v)", n, err)
	}
	if _, err := c.ProcessDue(ctx); err != nil {
		t.Fatal(err)
	}
	users := fresh.Users()
	if len(users) != 2 {
		t.Fatalf("в панели %d пользователей: %+v", len(users), users)
	}
	if o := users[0]; o.Username != "u2002" || o.TelegramID != 2002 || o.Status != "ACTIVE" || !o.ExpireAt.Equal(until) {
		t.Fatalf("другой пользователь изменён: %+v", o)
	}
	if n := users[1]; n.Username != "u1001" || n.Status != "ACTIVE" || !n.ExpireAt.Equal(sub.ExpiresAt) {
		t.Fatalf("абонент заведён не так: %+v", n)
	}
	if got, _ := s.SubByUser(ctx, uid); got.PanelUUID != fresh.Ref("u1001") || got.SubURL == saved.SubURL {
		t.Fatalf("подписка ведёт на %q (%s), а не на %q", got.PanelUUID, got.SubURL, fresh.Ref("u1001"))
	}
	if n, err := c.Reconcile(ctx); err != nil || n != 0 {
		t.Fatalf("после синхронизации остались расхождения: %d (%v)", n, err)
	}
}
