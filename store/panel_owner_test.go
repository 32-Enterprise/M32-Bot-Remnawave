package store

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
	"github.com/32-Enterprise/worker/panel"
	"github.com/32-Enterprise/worker/panel/paneltest"
)

// moved это база после переезда на новую панель 3.x: номера там идут заново, и номер абонента достался u2002
// с устройством f1.
type moved struct {
	c      *core.Core
	s      *CoreStore
	uid    int64
	tariff int64
	sub    core.Subscription // подписка до переезда
	panel  *paneltest.Panel
}

// movePanel покупает абоненту подписку на одной панели 3.x и переезжает на новую. expired: подписка истекла
// до переезда, и старая панель об этом узнала.
func movePanel(t *testing.T, expired bool) moved {
	t.Helper()
	ctx := context.Background()
	s, uid := newCoreStore(t)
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
	if _, err := coretest.Adjust(ctx, c, uid, 200, "тест"); err != nil {
		t.Fatal(err)
	}
	if _, err := coretest.Buy(ctx, c, uid, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ProcessDue(ctx); err != nil {
		t.Fatal(err)
	}
	if expired {
		clock.Add(31 * 24 * time.Hour)
		if _, err := c.ExpireDue(ctx); err != nil {
			t.Fatal(err)
		}
		if _, err := c.ProcessDue(ctx); err != nil {
			t.Fatal(err)
		}
	}
	sub, err := s.SubByUser(ctx, uid)
	if err != nil || sub.PanelUUID == "" {
		t.Fatalf("подписка до переезда: %+v (%v)", sub, err)
	}
	fresh := paneltest.New(t, paneltest.V3)
	ref := fresh.Add(paneltest.User{Username: "u2002", TelegramID: 2002, Status: "ACTIVE", ExpireAt: clock.Now().Add(90 * 24 * time.Hour),
		Devices: []string{"f1"}})
	if ref != sub.PanelUUID {
		t.Fatalf("у другого пользователя номер %s, ждали %s", ref, sub.PanelUUID)
	}
	return moved{c: world(fresh), s: s, uid: uid, tariff: tr.ID, sub: sub, panel: fresh}
}

// other это пользователь u2002 новой панели.
func (m moved) other(t *testing.T) paneltest.User {
	t.Helper()
	for _, u := range m.panel.Users() {
		if u.Username == "u2002" {
			return u
		}
	}
	t.Fatal("u2002 пропал из панели")
	return paneltest.User{}
}

// Устройства, отвязка и новая ссылка после переезда находят абонента по имени, а нет его, отвечают, что подписка ещё
// оформляется. Пользователя под номером абонента они не трогают.
func TestNewPanelDeviceOpsFindOwnUser(t *testing.T) {
	ctx := context.Background()
	t.Run("свой под другим номером", func(t *testing.T) {
		m := movePanel(t, false)
		before := m.other(t)
		m.panel.Add(paneltest.User{Username: "u1001", TelegramID: 1001, Status: "ACTIVE", ExpireAt: m.sub.ExpiresAt, Devices: []string{"a", "b"}})
		list, err := m.c.Devices(ctx, m.uid)
		if err != nil || len(list) != 2 || list[0].HWID != "a" {
			t.Fatalf("устройства: %+v (%v)", list, err)
		}
		if err := m.c.ResetDevices(ctx, m.uid); err != nil {
			t.Fatal(err)
		}
		fresh, err := m.c.RevokeLink(ctx, m.uid)
		if err != nil {
			t.Fatal(err)
		}
		users := m.panel.Users()
		if own := users[1]; len(own.Devices) != 0 || own.ShortUUID == "" || fresh.SubURL != m.panel.URL()+"/sub/"+own.ShortUUID {
			t.Fatalf("абонент в панели %+v, ссылка в базе %s", own, fresh.SubURL)
		}
		if o := m.other(t); !slices.Equal(o.Devices, []string{"f1"}) || o.ShortUUID != before.ShortUUID {
			t.Fatalf("другой пользователь изменён: %+v", o)
		}
	})
	t.Run("своего нет", func(t *testing.T) {
		m := movePanel(t, false)
		before := m.other(t)
		if list, err := m.c.Devices(ctx, m.uid); err != nil || len(list) != 0 {
			t.Fatalf("своего нет, а устройства %+v (%v)", list, err)
		}
		if err := m.c.ResetDevices(ctx, m.uid); !errors.Is(err, core.ErrPanelPending) {
			t.Fatalf("сброс: %v", err)
		}
		if _, err := m.c.RevokeLink(ctx, m.uid); !errors.Is(err, core.ErrPanelPending) {
			t.Fatalf("новая ссылка: %v", err)
		}
		if o := m.other(t); !slices.Equal(o.Devices, []string{"f1"}) || o.ShortUUID != before.ShortUUID {
			t.Fatalf("другой пользователь изменён: %+v", o)
		}
		if got, _ := m.s.SubByUser(ctx, m.uid); got.SubURL != m.sub.SubURL {
			t.Fatalf("ссылка в базе сменилась: %s", got.SubURL)
		}
	})
}

// Подписка истекла до переезда, и под её номером на новой панели другой пользователь: сверка сбрасывает устаревший
// номер, другого пользователя не трогает. Продление заводит абонента в новой панели под его именем.
func TestNewPanelExpiredSubDropsStaleRef(t *testing.T) {
	ctx := context.Background()
	m := movePanel(t, true)
	before := m.other(t)
	if n, err := m.c.Reconcile(ctx); err != nil || n != 0 {
		t.Fatalf("сверка: %d расхождений (%v)", n, err)
	}
	if got, _ := m.s.SubByUser(ctx, m.uid); got.PanelUUID != "" {
		t.Fatalf("у истёкшей подписки остался номер другого пользователя %q", got.PanelUUID)
	}
	if o := m.other(t); o.Status != "ACTIVE" || !o.ExpireAt.Equal(before.ExpireAt) || len(m.panel.Users()) != 1 {
		t.Fatalf("панель изменилась: %+v", m.panel.Users())
	}
	if _, err := coretest.Buy(ctx, m.c, m.uid, m.tariff, 30); err != nil {
		t.Fatal(err)
	}
	if _, err := m.c.ProcessDue(ctx); err != nil {
		t.Fatal(err)
	}
	if got, _ := m.s.SubByUser(ctx, m.uid); got.PanelUUID == "" || got.PanelUUID != m.panel.Ref("u1001") {
		t.Fatalf("после продления подписка ведёт на %q, абонент в панели %q", got.PanelUUID, m.panel.Ref("u1001"))
	}
	if o := m.other(t); o.Status != "ACTIVE" || !o.ExpireAt.Equal(before.ExpireAt) {
		t.Fatalf("другой пользователь изменён: %+v", o)
	}
}

// У перенесённых из панели нет своего лимита устройств (null, панель берёт общий) или там стоит «без лимита» (0).
// Выдача дней и мягкий доступ доходят до панели, а лимит устройств остаётся каким был. Купленный тариф ставит свой.
func TestImportedKeepsPanelDeviceLimit(t *testing.T) {
	ctx := context.Background()
	for _, gen := range []paneltest.Generation{paneltest.V2, paneltest.V3} {
		s, _ := newCoreStore(t)
		clock := coretest.NewClock(time.Now().UTC().Truncate(time.Second))
		cfg := coretest.NewConfig(t)
		for k, v := range map[string]string{"grace.enabled": "true", "grace.days": "3", "grace.squads": "22222222-2222-2222-2222-222222222222"} {
			if err := cfg.Set(k, v); err != nil {
				t.Fatal(err)
			}
		}
		fake := paneltest.New(t, gen)
		c := core.New(core.Deps{Store: s, Clock: clock, Config: cfg,
			Panel: panel.CoreAdapter{Client: panel.New(fake.URL(), paneltest.Token, nil)}, OwnerID: 1})
		end := clock.Now().Add(10 * 24 * time.Hour)
		fake.Add(paneltest.User{Username: "shared", TelegramID: 5001, Status: "ACTIVE", ExpireAt: end, Strategy: "NO_RESET", DeviceShared: true})
		fake.Add(paneltest.User{Username: "free", TelegramID: 5002, Status: "ACTIVE", ExpireAt: end, Strategy: "NO_RESET"})
		fake.Add(paneltest.User{Username: "own", TelegramID: 5003, Status: "ACTIVE", ExpireAt: end, Strategy: "NO_RESET", DeviceLimit: 4})
		if rep, err := c.ImportPanel(ctx, c.ConsoleActor(), true); err != nil || rep.Subs != 3 {
			t.Fatalf("перенос: %+v %v", rep, err)
		}
		process := func(when string, end time.Time) {
			t.Helper()
			if _, err := c.ProcessDue(ctx); err != nil {
				t.Fatal(err)
			}
			users := fake.Users()
			if a, b, o := users[0], users[1], users[2]; !a.DeviceShared || b.DeviceShared || b.DeviceLimit != 0 || o.DeviceLimit != 4 || !a.ExpireAt.Equal(end) {
				t.Fatalf("%s: в панели %+v", when, users)
			}
		}
		for _, tg := range []int64{5001, 5002, 5003} {
			u, err := s.UserByTg(ctx, tg)
			if err != nil {
				t.Fatal(err)
			}
			if _, _, err := c.GrantDaysOnce(ctx, c.ConsoleActor(), u.ID, 3, coretest.Key()); err != nil {
				t.Fatal(err)
			}
		}
		process("выдача дней", end.Add(3*24*time.Hour))
		clock.Add(13*24*time.Hour + time.Minute)
		if _, err := c.ExpireDue(ctx); err != nil {
			t.Fatal(err)
		}
		process("мягкий доступ", end.Add(6*24*time.Hour))

		tr, err := c.SaveTariff(ctx, c.ConsoleActor(), core.Tariff{Name: "Месяц", Active: true, Devices: 2, Reset: "MONTH",
			Squads: []string{"11111111-1111-1111-1111-111111111111"}, Periods: []core.Period{{Days: 30, Price: 100}}})
		if err != nil {
			t.Fatal(err)
		}
		u, _ := s.UserByTg(ctx, 5001)
		if _, err := coretest.Adjust(ctx, c, u.ID, 100, "тест"); err != nil {
			t.Fatal(err)
		}
		if _, err := coretest.Buy(ctx, c, u.ID, tr.ID, 30); err != nil {
			t.Fatal(err)
		}
		if _, err := c.ProcessDue(ctx); err != nil {
			t.Fatal(err)
		}
		if got := fake.Users()[0]; got.DeviceShared || got.DeviceLimit != 2 {
			t.Fatalf("купленный тариф: %+v", got)
		}
	}
}
