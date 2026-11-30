package core_test

import (
	"errors"
	"maps"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

// moneyWant это таблица видов движений денег, как её задумали: причина и стороны. Таблица в коде должна совпасть
// с ней строка в строку, иначе новый вид или знак проходят молча.
var moneyWant = map[core.RefType]core.MoneyRule{
	core.RefPayment:    {Reason: core.ReasonTopup, Credit: true, ByRef: true},
	core.RefRefund:     {Reason: core.ReasonRefund, Debit: true, ByRef: true},
	core.RefGift:       {Reason: core.ReasonBuy, Debit: true, ByRef: true},
	core.RefGiftRefund: {Reason: core.ReasonRefund, Credit: true, ByRef: true},
	core.RefRefWelcome: {Reason: core.ReasonReferral, Credit: true, ByRef: true},
	core.RefRefBuy:     {Reason: core.ReasonReferral, Credit: true, ByRef: true},
	core.RefRefGift:    {Reason: core.ReasonReferral, Credit: true, ByRef: true},
	core.RefTariff:     {Reason: core.ReasonBuy, Debit: true},
	core.RefTrial:      {Reason: core.ReasonBuy, Debit: true},
	core.RefDevice:     {Reason: core.ReasonBuy, Debit: true},
	core.RefTraffic:    {Reason: core.ReasonBuy, Debit: true},
	core.RefPromo:      {Reason: core.ReasonPromo, Credit: true},
	core.RefPlanCancel: {Reason: core.ReasonRefund, Credit: true},
	core.RefAdmin:      {Reason: core.ReasonAdmin, Credit: true, Debit: true},
}

var allReasons = []core.Reason{core.ReasonTopup, core.ReasonBuy, core.ReasonPromo, core.ReasonReferral,
	core.ReasonAdmin, core.ReasonRefund}

func TestMoneyRulesTable(t *testing.T) {
	if got := core.MoneyRules(); !maps.Equal(got, moneyWant) {
		t.Fatalf("таблица видов денег в коде:\n%v\nждали:\n%v", got, moneyWant)
	}
}

// Каждый вид проходит только со своей причиной и в свою сторону; чужая причина, чужой знак, вид без номера
// события там, где номер держит повтор, отрицательная сумма и незнакомый вид дают ErrInternal и не трогают баланс.
func TestMoneyRulesEnforced(t *testing.T) {
	_, st, u := newCore(t)
	if err := moneyTx(st, core.Credit, topup(u.ID, 1_000_000, 1)); err != nil {
		t.Fatal(err)
	}
	id := int64(100)
	for ref, rule := range moneyWant {
		for _, out := range []bool{false, true} {
			for _, reason := range allReasons {
				id++
				e := core.Entry{UserID: u.ID, Amount: 100, Reason: reason, Ref: ref, RefID: id}
				checkMove(t, st, e, out, reason == rule.Reason && (out && rule.Debit || !out && rule.Credit))
			}
			if rule.ByRef {
				checkMove(t, st, core.Entry{UserID: u.ID, Amount: 100, Reason: rule.Reason, Ref: ref}, out, false)
			}
		}
	}
	for _, e := range []core.Entry{
		{UserID: u.ID, Amount: -100, Reason: core.ReasonTopup, Ref: core.RefPayment, RefID: 1},
		{UserID: u.ID, Amount: -100, Reason: core.ReasonBuy, Ref: core.RefTariff},
		{UserID: u.ID, Amount: 100, Reason: core.ReasonTopup, Ref: "bonus", RefID: 2},
	} {
		checkMove(t, st, e, false, false)
		checkMove(t, st, e, true, false)
	}
}

// checkMove проводит e зачислением или списанием (out) и сверяет итог: ok значит прошло и баланс сдвинулся
// на сумму, иначе ErrInternal и баланс прежний.
func checkMove(t *testing.T, st coretest.Inspect, e core.Entry, out, ok bool) {
	t.Helper()
	move, dir, sign := core.Credit, "зачисление", int64(1)
	if out {
		move, dir, sign = core.Debit, "списание", -1
	}
	want := balance(t, st, e.UserID)
	err := moneyTx(st, move, e)
	if ok {
		want += sign * e.Amount
	}
	switch {
	case ok && err != nil:
		t.Errorf("%s %q с причиной %q: %v", dir, e.Ref, e.Reason, err)
	case !ok && !errors.Is(err, core.ErrInternal):
		t.Errorf("%s %q с причиной %q, сумма %d: ждали ErrInternal, получили %v", dir, e.Ref, e.Reason, e.Amount, err)
	}
	if got := balance(t, st, e.UserID); got != want {
		t.Errorf("%s %q с причиной %q: баланс %d, ждали %d", dir, e.Ref, e.Reason, got, want)
	}
}
