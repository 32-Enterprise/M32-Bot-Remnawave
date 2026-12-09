package api

import (
	"encoding/json"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

// Кто сколько привёл: пригласившие по числу пришедших, сколько купили, сколько денег и дней начислено. Помощник
// с правом stats видит список.
func TestAdminRefLeadersGolden(t *testing.T) {
	e := newAdminEnv(t)
	if err := e.cfg.Set("ref.days", "7"); err != nil {
		t.Fatal(err)
	}
	ivan := e.subscriber(4001, "ivan")
	tr, err := e.c.SaveTariff(contextBG, e.c.ConsoleActor(), core.Tariff{Name: "Год", Active: true, Squads: []string{"a"},
		Periods: []core.Period{{Days: 365, Price: 100000}}})
	if err != nil {
		t.Fatal(err)
	}
	petr, err := e.c.RegisterRef(contextBG, 4101, "petr", "ru", ivan.RefCode)
	if err != nil {
		t.Fatal(err)
	}
	olga, err := e.c.RegisterRef(contextBG, 4102, "", "ru", ivan.RefCode)
	if err != nil {
		t.Fatal(err)
	}
	// Петр купил при бонусе деньгами, Ольга после смены режима на дни: в списке и деньги, и дни.
	buy := func(tg, id int64) {
		t.Helper()
		p := e.payment(tg, "manual", 100000)
		if err := e.c.ConfirmPayment(contextBG, e.c.ConsoleActor(), p.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := coretest.Buy(contextBG, e.c, id, tr.ID, 365); err != nil {
			t.Fatal(err)
		}
	}
	buy(4101, petr.ID)
	if err := e.cfg.Set("ref.reward", "days"); err != nil {
		t.Fatal(err)
	}
	buy(4102, olga.ID)
	if _, err := e.c.RegisterRef(contextBG, 4103, "", "ru", petr.RefCode); err != nil {
		t.Fatal(err)
	}
	rec := e.get(e.helper(77, core.PermStats), "/api/admin/referrals")
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	golden(t, "admin_referrals", rec.Body.Bytes())
	var out AdminRefLeaders
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	want := []AdminRefLeader{
		{UserID: ivan.ID, TgID: 4001, Username: "ivan", Invited: 2, Bought: 2, Earned: 10000, Days: 7},
		{UserID: petr.ID, TgID: 4101, Username: "petr", Invited: 1},
	}
	if len(out.Items) != 2 || out.Items[0] != want[0] || out.Items[1] != want[1] {
		t.Fatalf("список %+v, ждали %+v", out.Items, want)
	}
}
