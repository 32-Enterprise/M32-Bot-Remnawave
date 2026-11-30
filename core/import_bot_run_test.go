package core_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Пробный прогон делает всю работу и откатывает её: отчёт как при записи, а в базе ни абонентов, ни денег,
// ни журнала, ни задач.
func TestImportBotDryRunWritesNothing(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	e.inPanel(1, 40, "ACTIVE")
	b := core.MigBundle{Source: core.MigRemnashop,
		Users:     []core.MigUser{{Ref: 1, TgID: 5001, Balance: 700}, {Ref: 2, TgID: 5002, ReferrerRef: 1}, {Ref: 3, Deleted: true}},
		Subs:      []core.MigSub{{Ref: 1, UserRef: 1, PanelUUID: botUUID(1), ExpireAt: t0.AddDate(0, 0, 40), Status: "active"}},
		Promos:    []core.MigPromo{{Ref: 1, Code: "CASH500", Kind: core.PromoMoney, Value: 5000, MaxUses: 10, Active: true}},
		PromoUses: []core.MigPromoUse{{Code: "CASH500", UserRef: 2}},
		Warnings:  []core.MigWarning{{Table: "users", Ref: 4, Reason: "плохая дата"}}}
	dry, err := e.c.ImportBot(ctx, core.AsActor(owner), b, false)
	if err != nil {
		t.Fatal(err)
	}
	if dry.Applied || dry.Created != 2 || dry.Subs != 1 || dry.Balances != 1 || dry.Referrals != 1 || dry.Promos != 1 ||
		dry.PromoUses != 1 || dry.Reasons["удалён в боте"] != 1 || dry.WarningCount != 1 || len(dry.Warnings) != 1 {
		t.Fatalf("пробный отчёт: %+v", dry)
	}
	if _, err := e.c.UserByTg(ctx, 5001); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("пробный прогон завёл абонента: %v", err)
	}
	if len(e.st.AllLedger()) != 0 || len(e.st.Audit()) != 0 || len(e.st.Tasks()) != 0 {
		t.Fatal("пробный прогон оставил деньги, журнал или задачи")
	}
	if page, _ := e.c.Promos(ctx, core.AsActor(owner), 0); len(page.Items) != 0 {
		t.Fatal("пробный прогон завёл промокод")
	}
	applied, err := e.c.ImportBot(ctx, core.AsActor(owner), b, true)
	if err != nil {
		t.Fatal(err)
	}
	dry.Applied = true
	if !reflect.DeepEqual(dry, applied) {
		t.Fatalf("пробный отчёт\n%+v\nразошёлся с записью\n%+v", dry, applied)
	}
}

func TestImportBotOwnerOnly(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	b := core.MigBundle{Source: core.MigBedolaga, Users: []core.MigUser{{Ref: 1, TgID: 5001}}}
	if _, err := e.c.ImportBot(ctx, core.AsActor(777), b, true); !errors.Is(err, core.ErrOwnerOnly) {
		t.Fatalf("помощник запустил переезд: %v", err)
	}
	if _, err := e.c.UserByTg(ctx, 5001); !errors.Is(err, core.ErrNotFound) {
		t.Fatal("отказ всё равно завёл абонента")
	}
	if a := e.st.Audit(); len(a) != 1 || a[0].Action != "denied:import.bot" {
		t.Fatalf("журнал: %+v", a)
	}
	if _, err := e.c.ImportBot(ctx, core.AsActor(owner), core.MigBundle{Source: "other"}, true); !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("неизвестный бот: %v", err)
	}
}

func TestImportBotAuditAndAlert(t *testing.T) {
	e := newEnv(t)
	e.importBot(t, core.MigBundle{Source: core.MigRemnashop, Users: []core.MigUser{
		{Ref: 1, TgID: 5001, Balance: 15000}, {Ref: 2, TgID: 1001}, {Ref: 3, Deleted: true}}})
	a := e.st.Audit()
	if len(a) != 1 || a[0].Action != "import.bot" || a[0].Details["source"] != "remnashop" || a[0].Details["users"] != "1" ||
		a[0].Details["filled"] != "1" || a[0].Details["amount"] != "15000" || a[0].Details["skipped"] != "1" {
		t.Fatalf("журнал: %+v", a)
	}
	e.process(t)
	if len(e.notes.ToOwner) != 1 || e.notes.ToOwner[0].Key != "admin.imported_bot" || e.notes.ToOwner[0].Vars["balances"] != "1" {
		t.Fatalf("итог владельцу: %+v", e.notes.ToOwner)
	}
	for _, n := range e.notes.ToAdmins {
		if n.Key == "admin.new_user" {
			t.Fatal("переезд прислал событие о каждом новом абоненте")
		}
	}
}
