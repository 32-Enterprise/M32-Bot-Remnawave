package core_test

import (
	"context"
	"errors"
	"maps"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

// moneyWant это таблица видов движений денег, как её задумали: причина, стороны и чем держится повтор. Таблица
// в коде должна совпасть с ней строка в строку, иначе новый вид, знак или вид без ключа проходят молча.
var moneyWant = map[core.RefType]core.MoneyRule{
	core.RefPayment:    {Reason: core.ReasonTopup, Credit: true, Repeat: core.RepeatRef},
	core.RefRefund:     {Reason: core.ReasonRefund, Debit: true, Repeat: core.RepeatRef},
	core.RefGift:       {Reason: core.ReasonBuy, Debit: true, Repeat: core.RepeatRef},
	core.RefGiftRefund: {Reason: core.ReasonRefund, Credit: true, Repeat: core.RepeatRef},
	core.RefRefWelcome: {Reason: core.ReasonReferral, Credit: true, Repeat: core.RepeatRef},
	core.RefRefBuy:     {Reason: core.ReasonReferral, Credit: true, Repeat: core.RepeatRef},
	core.RefRefGift:    {Reason: core.ReasonReferral, Credit: true, Repeat: core.RepeatRef},
	core.RefTariff:     {Reason: core.ReasonBuy, Debit: true, Repeat: core.RepeatKey},
	core.RefTrial:      {Reason: core.ReasonBuy, Debit: true, Repeat: core.RepeatKey},
	core.RefDevice:     {Reason: core.ReasonBuy, Debit: true, Repeat: core.RepeatKey},
	core.RefTraffic:    {Reason: core.ReasonBuy, Debit: true, Repeat: core.RepeatKey},
	core.RefPromo:      {Reason: core.ReasonPromo, Credit: true, Repeat: core.RepeatKey},
	core.RefPlanCancel: {Reason: core.ReasonRefund, Credit: true, Repeat: core.RepeatKey},
	core.RefAdmin:      {Reason: core.ReasonAdmin, Credit: true, Debit: true, Repeat: core.RepeatKey},
	core.RefImport:     {Reason: core.ReasonImport, Credit: true, Repeat: core.RepeatKey},

	core.RefWithdraw:     {Reason: core.ReasonWithdraw, Debit: true, Repeat: core.RepeatRef},
	core.RefWithdrawBack: {Reason: core.ReasonRefund, Credit: true, Repeat: core.RepeatRef},
	core.RefRefBack:      {Reason: core.ReasonRefBack, Debit: true, Repeat: core.RepeatRef},

	core.RefRefWelcomeBack: {Reason: core.ReasonRefund, Debit: true, Repeat: core.RepeatRef},
}

var allReasons = []core.Reason{core.ReasonTopup, core.ReasonBuy, core.ReasonPromo, core.ReasonReferral,
	core.ReasonAdmin, core.ReasonRefund, core.ReasonImport, core.ReasonWithdraw}

func TestMoneyRulesTable(t *testing.T) {
	if got := core.MoneyRules(); !maps.Equal(got, moneyWant) {
		t.Fatalf("таблица видов денег в коде:\n%v\nждали:\n%v", got, moneyWant)
	}
}

// Каждый вид проходит только со своей причиной, в свою сторону и со своим ключом повтора. Чужая причина, чужой
// знак, номер события вместо ключа и наоборот, вид без ключа там, где ключ обязателен, отрицательная сумма
// и незнакомый вид дают ErrInternal и не трогают баланс.
func TestMoneyRulesEnforced(t *testing.T) {
	_, st, u := newCore(t)
	if err := moneyTx(st, core.Credit, topup(u.ID, 1_000_000, 1)); err != nil {
		t.Fatal(err)
	}
	id := int64(100)
	for ref, rule := range moneyWant {
		byRef := rule.Repeat == core.RepeatRef
		for _, out := range []bool{false, true} {
			for _, reason := range allReasons {
				id++
				e := core.Entry{UserID: u.ID, Amount: 100, Reason: reason, Ref: ref}
				if byRef {
					e.RefID = id
				} else {
					e.Key = itoa(int(id))
				}
				checkMove(t, st, e, out, reason == rule.Reason && (out && rule.Debit || !out && rule.Credit))
			}
			id++
			e := core.Entry{UserID: u.ID, Amount: 100, Reason: rule.Reason, Ref: ref}
			// Без номера и ключа не проходит ни один вид.
			checkMove(t, st, e, out, false)
			e.RefID, e.Key = id, itoa(int(id))
			checkMove(t, st, e, out, false) // и номер, и ключ сразу
			if !byRef {
				e.Key = ""
				checkMove(t, st, e, out, false) // номер вместо ключа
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

// Ключ повтора двигает деньги один раз у абонента и вида: тот же ключ у другого абонента или у другого вида проходит.
func TestMoneyKeyMovesOnce(t *testing.T) {
	c, st, u := newCore(t)
	other, err := c.Register(context.Background(), 1002, "petr", "ru")
	if err != nil {
		t.Fatal(err)
	}
	promo := func(userID int64, ref core.RefType, reason core.Reason) core.Entry {
		return core.Entry{UserID: userID, Amount: 500, Reason: reason, Ref: ref, Key: "7"}
	}
	if err := moneyTx(st, core.Credit, promo(u.ID, core.RefPromo, core.ReasonPromo)); err != nil {
		t.Fatal(err)
	}
	if err := moneyTx(st, core.Credit, promo(u.ID, core.RefPromo, core.ReasonPromo)); !errors.Is(err, core.ErrDuplicate) {
		t.Fatalf("тот же ключ второй раз: ждали ErrDuplicate, получили %v", err)
	}
	if err := moneyTx(st, core.Credit, promo(other.ID, core.RefPromo, core.ReasonPromo)); err != nil {
		t.Fatalf("тот же ключ у другого абонента: %v", err)
	}
	if err := moneyTx(st, core.Credit, promo(u.ID, core.RefPlanCancel, core.ReasonRefund)); err != nil {
		t.Fatalf("тот же ключ у другого вида: %v", err)
	}
	if b := balance(t, st, u.ID); b != 1000 {
		t.Fatalf("баланс %d, ждали 1000", b)
	}
	if hist := st.AllLedger(); len(hist) != 3 || hist[0].Key != "7" {
		t.Fatalf("история без ключа: %+v", hist)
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

// Списания и возвраты из сценариев несут свой ключ повтора: покупка ключ запроса, возврат за смену номер её оплаты,
// правка админа ключ запроса. Смена без номера оплаты не возвращается молча без ключа: ErrInternal и баланс прежний.
func TestMoneyKeysFromScenarios(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	month := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	year := e.tariff(t, "Год", core.Period{Days: 365, Price: 1000})
	if _, _, err := e.c.AdminAdjustOnce(ctx, core.AsActor(owner), e.user.ID, 5000, "тест", "adjust-key-00000001"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.BuyOrRemember(ctx, e.user.ID, month.ID, 30, 100, "buy-key-0000000001"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.BuyOrRemember(ctx, e.user.ID, year.ID, 365, 1000, "buy-key-0000000002"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.CancelPlanOnce(ctx, e.user.ID, "cancel-key-00000001"); err != nil {
		t.Fatal(err)
	}
	hist := e.st.AllLedger()
	if len(hist) != 4 {
		t.Fatalf("история: %+v", hist)
	}
	want := []string{"adjust:adjust-key-00000001", "buy:buy-key-0000000001", "buy:buy-key-0000000002", itoa(int(hist[2].ID))}
	for i, h := range hist {
		if h.Key != want[i] {
			t.Errorf("строка %d (%s %d): ключ %q, ждали %q", i, h.RefType, h.Amount, h.Key, want[i])
		}
	}

	sub, err := e.st.SubByUser(ctx, e.user.ID)
	if err != nil {
		t.Fatal(err)
	}
	sub.NextTariffID, sub.NextDays, sub.NextPrice, sub.NextBuyID = year.ID, 365, 1000, 0
	e.st.SetSub(sub)
	before := e.balance(t)
	if _, err := e.c.CancelPlanOnce(ctx, e.user.ID, "cancel-key-00000002"); !errors.Is(err, core.ErrInternal) {
		t.Fatalf("возврат смены без номера оплаты: ждали ErrInternal, получили %v", err)
	}
	if e.balance(t) != before {
		t.Fatalf("баланс %d, ждали %d", e.balance(t), before)
	}
}
