package core_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

var t0 = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

func newCore(t *testing.T) (*core.Core, coretest.Inspect, core.User) {
	t.Helper()
	st := newStore(t)
	c := core.New(core.Deps{Store: st, Clock: coretest.NewClock(t0), Config: coretest.NewConfig(t), OwnerID: owner})
	u, err := c.Register(context.Background(), 1001, "ivan", "ru")
	if err != nil {
		t.Fatal(err)
	}
	return c, st, u
}

// moneyTx проводит одно движение денег (core.Credit или core.Debit) в своей транзакции.
func moneyTx(st coretest.Inspect, move func(core.Tx, time.Time, core.Entry) (core.LedgerEntry, error), e core.Entry) error {
	return st.Tx(context.Background(), func(tx core.Tx) error {
		_, err := move(tx, t0, e)
		return err
	})
}

// topup это пополнение кассой платежом с номером id.
func topup(userID, amount, id int64) core.Entry {
	return core.Entry{UserID: userID, Amount: amount, Reason: core.ReasonTopup, Ref: core.RefPayment, RefID: id}
}

func balance(t *testing.T, st coretest.Inspect, id int64) int64 {
	t.Helper()
	u, err := st.User(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return u.Balance
}

func TestHistoryMatchesBalance(t *testing.T) {
	c, st, u := newCore(t)
	if err := moneyTx(st, core.Credit, topup(u.ID, 50000, 1)); err != nil {
		t.Fatal(err)
	}
	if err := moneyTx(st, core.Debit, core.Entry{UserID: u.ID, Amount: 15000, Reason: core.ReasonBuy, Ref: core.RefTariff, Key: "buy:1"}); err != nil {
		t.Fatal(err)
	}
	hist, err := c.History(context.Background(), u.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(hist) != 2 || hist[0].Amount != -15000 || hist[1].Amount != 50000 {
		t.Fatalf("история не та: %+v", hist)
	}
	if b := balance(t, st, u.ID); b != 35000 {
		t.Fatalf("баланс %d, ждали 35000", b)
	}
}

func TestNoNegativeBalance(t *testing.T) {
	_, st, u := newCore(t)
	if err := moneyTx(st, core.Credit, topup(u.ID, 1000, 1)); err != nil {
		t.Fatal(err)
	}
	err := moneyTx(st, core.Debit, core.Entry{UserID: u.ID, Amount: 1500, Reason: core.ReasonBuy, Ref: core.RefTariff, Key: "buy:1"})
	if !errors.Is(err, core.ErrNotEnoughMoney) {
		t.Fatalf("ждали ErrNotEnoughMoney, получили %v", err)
	}
	if b := balance(t, st, u.ID); b != 1000 {
		t.Fatalf("баланс %d, ждали 1000", b)
	}
}

func TestKopecksAddUp(t *testing.T) {
	_, st, u := newCore(t)
	for i := range 3 {
		e := core.Entry{UserID: u.ID, Amount: 3333, Reason: core.ReasonPromo, Ref: core.RefPromo, Key: itoa(i + 1)}
		if err := moneyTx(st, core.Credit, e); err != nil {
			t.Fatal(err)
		}
	}
	if b := balance(t, st, u.ID); b != 9999 {
		t.Fatalf("баланс %d, ждали 9999", b)
	}
}

func TestSameEventMovesOnce(t *testing.T) {
	_, st, u := newCore(t)
	e := topup(u.ID, 30000, 7)
	if err := moneyTx(st, core.Credit, e); err != nil {
		t.Fatal(err)
	}
	if err := moneyTx(st, core.Credit, e); !errors.Is(err, core.ErrDuplicate) {
		t.Fatalf("ждали ErrDuplicate, получили %v", err)
	}
	if b := balance(t, st, u.ID); b != 30000 {
		t.Fatalf("баланс %d, ждали 30000", b)
	}
}

func TestZeroAmountRejected(t *testing.T) {
	_, st, u := newCore(t)
	if err := moneyTx(st, core.Credit, topup(u.ID, 0, 1)); !errors.Is(err, core.ErrZeroAmount) {
		t.Fatalf("ждали ErrZeroAmount, получили %v", err)
	}
}

func TestRegisterOnce(t *testing.T) {
	c, _, u := newCore(t)
	again, err := c.Register(context.Background(), 1001, "other", "en")
	if err != nil {
		t.Fatal(err)
	}
	if again.ID != u.ID {
		t.Fatalf("повторная регистрация создала второго абонента: %d и %d", u.ID, again.ID)
	}
}
