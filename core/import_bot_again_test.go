package core_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Повторный запуск ничего не удваивает: второй раз всё пропускается как «уже перенесён».
func TestImportBotTwiceNoDuplicates(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	e.inPanel(1, 40, "ACTIVE")
	b := core.MigBundle{
		Users: []core.MigUser{{Ref: 1, TgID: 5001, Balance: 700}, {Ref: 2, TgID: 5002, ReferrerRef: 1, Balance: 300},
			{Ref: 3, TgID: 1001, Balance: 100}, {Ref: 4, Deleted: true}},
		Subs:      []core.MigSub{{Ref: 1, UserRef: 1, PanelUUID: botUUID(1), ExpireAt: t0.AddDate(0, 0, 40), Status: "active"}},
		Promos:    []core.MigPromo{{Ref: 1, Code: "CASH500", Kind: core.PromoMoney, Value: 5000, MaxUses: 10, Active: true}},
		PromoUses: []core.MigPromoUse{{Code: "CASH500", UserRef: 2}},
	}
	first := e.importBot(t, b)
	if first.Created != 2 || first.Filled != 1 || first.Balances != 3 || first.Subs != 1 || first.Referrals != 1 || first.Promos != 1 {
		t.Fatalf("первый раз: %+v", first)
	}
	ledger := len(e.st.AllLedger())
	second := e.importBot(t, b)
	want := map[string]int{"уже перенесён": 4, "удалён в боте": 1}
	if !reflect.DeepEqual(second.Reasons, want) || second.Created+second.Filled+second.Kept+second.Balances+second.Subs+
		second.Referrals+second.Promos+second.PromoUses+second.Bans != 0 || second.BalanceSum != 0 {
		t.Fatalf("второй раз: %+v", second)
	}
	if len(e.st.AllLedger()) != ledger || e.tgUser(t, 5001).Balance != 700 || e.balance(t) != 100 {
		t.Fatal("второй раз двинул деньги")
	}
	if err := moneyOK(t, e.st); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.Sub(ctx, e.tgUser(t, 5001).ID); err != nil {
		t.Fatal(err)
	}
}

// Большой набор пишется порциями: сбой во второй порции оставляет первую записанной, повтор доводит
// перенос до конца и ничего не удваивает.
func TestImportBotBatches(t *testing.T) {
	e, f := faulty(t, newEnv)
	var users []core.MigUser
	for i := range 1200 {
		users = append(users, core.MigUser{Ref: int64(i + 1), TgID: int64(100_000 + i), Balance: 100})
	}
	b := core.MigBundle{Source: core.MigBedolaga, Users: users}
	f.armName("Store.Tx", 1)
	if _, err := e.c.ImportBot(context.Background(), core.AsActor(owner), b, true); !errors.Is(err, errFault) {
		t.Fatalf("сбой второй порции: %v", err)
	}
	f.arm(0)
	if n := len(importLedger(e)); n == 0 || n == len(users) {
		t.Fatalf("после сбоя перенесено %d из %d: порций нет", n, len(users))
	}
	rep := e.importBot(t, b)
	if l := importLedger(e); len(l) != len(users) || rep.Reasons["уже перенесён"] == 0 || rep.Created+rep.Reasons["уже перенесён"] != len(users) {
		t.Fatalf("повтор: перенесено %d, отчёт %+v", len(l), rep)
	}
	if err := moneyOK(t, e.st); err != nil {
		t.Fatal(err)
	}
}

// Второй бот того же вида с теми же исходными id: его абоненты, связь «кто привёл» и промокоды переносятся, повтор
// его же бэкапа ничего не удваивает.
func TestImportBotOtherBackupSameRefs(t *testing.T) {
	e := newEnv(t)
	cash := func(ref int64, code string) core.MigPromo {
		return core.MigPromo{Ref: ref, Code: code, Kind: core.PromoMoney, Value: 5000, MaxUses: 10, Active: true}
	}
	e.importBot(t, core.MigBundle{Users: []core.MigUser{{Ref: 1, TgID: 5001, Balance: 70000}}, Promos: []core.MigPromo{cash(21, "FIRST1")}})
	other := core.MigBundle{Users: []core.MigUser{{Ref: 1, TgID: 6001, Balance: 30000, ReferrerRef: 2}, {Ref: 2, TgID: 6002}},
		Promos: []core.MigPromo{cash(21, "SECOND")}}
	rep := e.importBot(t, other)
	if rep.Created != 2 || rep.Balances != 1 || rep.Referrals != 1 || rep.Promos != 1 || rep.Reasons["уже перенесён"] != 0 {
		t.Fatalf("второй бот: %+v", rep)
	}
	if u := e.tgUser(t, 6001); u.Balance != 30000 || u.ReferrerID != e.tgUser(t, 6002).ID {
		t.Fatalf("абонент второго бота: %+v", u)
	}
	if e.tgUser(t, 5001).Balance != 70000 {
		t.Fatal("переезд второго бота тронул абонента первого")
	}
	again := e.importBot(t, other)
	if again.Reasons["уже перенесён"] != 3 || again.Created+again.Balances+again.Referrals+again.Promos != 0 ||
		e.tgUser(t, 6001).Balance != 30000 {
		t.Fatalf("повтор второго бота: %+v", again)
	}
	if err := moneyOK(t, e.st); err != nil {
		t.Fatal(err)
	}
}

// Отметки прошлых переездов только с исходным id («бот:id»): повтор того же бэкапа по ним по-прежнему всё пропускает,
// а абонент и промокод другого бота с тем же id переносятся.
func TestImportBotOldMarks(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	cash := func(code string) core.MigPromo {
		return core.MigPromo{Ref: 21, Code: code, Kind: core.PromoMoney, Value: 5000, MaxUses: 10, Active: true}
	}
	// Так прошлый переезд оставил абонента 5001 с промокодом FIRST1.
	if _, err := e.c.Register(ctx, 5001, "old", "ru"); err != nil {
		t.Fatal(err)
	}
	e.promo(t, core.Promo{Code: "FIRST1", Kind: core.PromoMoney, Value: 5000, MaxUses: 10})
	err := e.st.Tx(ctx, func(tx core.Tx) error {
		for _, m := range [][2]string{{"import_bot", "bedolaga:1"}, {"import_bot_new", "bedolaga:1"}, {"import_bot", "bedolaga:promo:21"}} {
			if _, err := tx.AddNotice(0, m[0], m[1], t0); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	same := e.importBot(t, core.MigBundle{Users: []core.MigUser{{Ref: 1, TgID: 5001, Balance: 70000}}, Promos: []core.MigPromo{cash("FIRST1")}})
	if same.Reasons["уже перенесён"] != 2 || same.Balances != 0 || e.tgUser(t, 5001).Balance != 0 {
		t.Fatalf("повтор того же бэкапа: %+v", same)
	}
	other := e.importBot(t, core.MigBundle{Users: []core.MigUser{{Ref: 1, TgID: 6001, Balance: 30000}}, Promos: []core.MigPromo{cash("SECOND")}})
	if other.Created != 1 || other.Promos != 1 || e.tgUser(t, 6001).Balance != 30000 {
		t.Fatalf("другой бот: %+v", other)
	}
}
