package core_test

import (
	"context"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Правка тарифа, которая меняет трафик, устройства или сквады, доходит до панели у всех живых подписок тарифа:
// по задаче синхронизации на подписку. Срок и цена проданных подписок прежние, подписки другого тарифа не трогаются.
// Название и цена панель не трогают. Правка помощника доходит до панели после «Да» владельца.
func TestTariffLimitsReachPanel(t *testing.T) {
	e := newSecEnv(t)
	ctx := context.Background()
	e.addHelper(t, core.PermTariffs)
	tr, err := e.c.SaveTariff(ctx, core.AsActor(owner), core.Tariff{Name: "Месяц", Active: true, Devices: 2, TrafficBytes: 10 << 30,
		Reset: "MONTH", Squads: []string{"a"}, Periods: []core.Period{{Days: 30, Price: 100}}})
	if err != nil {
		t.Fatal(err)
	}
	other := e.tariff(t, "Другой", core.Period{Days: 30, Price: 100})
	buyers := []int64{e.user.ID}
	for _, tg := range []int64{2002, 2003} {
		u, err := e.c.Register(ctx, tg, "", "ru")
		if err != nil {
			t.Fatal(err)
		}
		buyers = append(buyers, u.ID)
	}
	var sold []core.Subscription
	for i, uid := range buyers {
		id := tr.ID
		if i == 2 {
			id = other.ID
		}
		if _, err := e.c.AdminAdjust(ctx, core.AsActor(owner), uid, 10000, "тест"); err != nil {
			t.Fatal(err)
		}
		s, err := e.c.Buy(ctx, uid, id, 30)
		if err != nil {
			t.Fatal(err)
		}
		sold = append(sold, s)
	}
	e.process(t)
	e.st.DropTasks()

	renamed := tr
	renamed.Name, renamed.Periods = "Месяц плюс", []core.Period{{Days: 30, Price: 200}}
	if tr, err = e.c.SaveTariff(ctx, core.AsActor(owner), renamed); err != nil || e.syncTasks() != 0 {
		t.Fatalf("название и цена: %v, задач панели %d", err, e.syncTasks())
	}

	more := tr
	more.Devices, more.TrafficBytes, more.Squads = 5, 20<<30, []string{"a", "b"}
	if tr, err = e.c.SaveTariff(ctx, core.AsActor(owner), more); err != nil || e.syncTasks() != 2 {
		t.Fatalf("лимиты: %v, задач панели %d, ждали 2", err, e.syncTasks())
	}
	e.process(t)
	for _, name := range []string{"u1001", "u2002"} {
		if pu, ok := e.panel.User(name); !ok || pu.Devices != 5 || pu.TrafficBytes != 20<<30 || len(pu.Squads) != 2 {
			t.Fatalf("%s в панели: %+v", name, pu)
		}
	}
	if pu, _ := e.panel.User("u2003"); pu.Devices != 0 || len(pu.Squads) != 2 || pu.Squads[0] != "a" {
		t.Fatalf("подписка другого тарифа изменилась: %+v", pu)
	}
	for i, s := range sold[:2] {
		got, err := e.c.Sub(ctx, buyers[i])
		if err != nil || got.Price != s.Price || !got.ExpiresAt.Equal(s.ExpiresAt) || got.PeriodDays != s.PeriodDays {
			t.Fatalf("проданная подписка изменилась: было %+v, стало %+v (%v)", s, got, err)
		}
	}

	e.st.DropTasks()
	fewer := tr
	fewer.Devices = 3
	res, err := e.c.SaveTariffAs(ctx, core.AsActor(helper), fewer)
	if err != nil || !res.Pending || e.syncTasks() != 0 {
		t.Fatalf("правка помощника до «Да»: %+v %v, задач панели %d", res, err, e.syncTasks())
	}
	e.approve(t, res.ConfirmID)
	if n := e.syncTasks(); n != 2 {
		t.Fatalf("после «Да» задач панели %d, ждали 2", n)
	}
	e.process(t)
	if pu, _ := e.panel.User("u1001"); pu.Devices != 3 {
		t.Fatalf("после «Да» в панели %d устройств", pu.Devices)
	}
}
