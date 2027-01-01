package core_test

import (
	"context"
	"errors"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Владелец взял заявку в выплату и переводит деньги вне бота: абонент заявку уже не отменяет, сумма остаётся
// списанной, выплата проходит, и деньги выплачены один раз. Взять заявку второй раз можно, решённую нельзя.
func TestWithdrawCancelWhilePaying(t *testing.T) {
	e := withdrawEnv(t)
	ctx := context.Background()
	w, err := e.withdraw(1200, details)
	if err != nil {
		t.Fatal(err)
	}
	taken, err := e.c.TakeWithdraw(ctx, core.AsActor(owner), w.ID)
	if err != nil || taken.Status != core.WithdrawOpen || taken.TakenAt.IsZero() {
		t.Fatalf("взятие в выплату: %+v %v", taken, err)
	}
	if last := e.st.Audit()[len(e.st.Audit())-1]; last.Action != "withdraw.take" || last.Details["id"] != itoa(int(w.ID)) {
		t.Fatalf("журнал %+v", last)
	}
	noDetails(t, e)
	if _, err := e.c.CancelWithdraw(ctx, e.user.ID, w.ID); !errors.Is(err, core.ErrWithdrawTaken) {
		t.Fatalf("отмена взятой заявки: %v", err)
	}
	if b := e.balance(t); b != 300 {
		t.Fatalf("баланс %d после отмены взятой заявки", b)
	}
	again, err := e.c.TakeWithdraw(ctx, core.AsActor(owner), w.ID)
	if err != nil || !again.TakenAt.Equal(taken.TakenAt) {
		t.Fatalf("второе взятие: %+v %v", again, err)
	}
	if _, err := e.c.PayWithdraw(ctx, core.AsActor(owner), w.ID); err != nil {
		t.Fatalf("выплата взятой заявки: %v", err)
	}
	m, err := e.c.RefMoney(ctx, e.user.ID)
	if err != nil || m.Paid != 1200 || m.Pending != 0 || m.Balance != 300 || m.Available != 300 {
		t.Fatalf("деньги после выплаты %+v %v", m, err)
	}
	if _, err := e.c.TakeWithdraw(ctx, core.AsActor(owner), w.ID); !errors.Is(err, core.ErrWithdrawDecided) {
		t.Fatalf("взятие решённой заявки: %v", err)
	}
	if _, err := e.c.TakeWithdraw(ctx, core.AsActor(owner), 999); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("нет такой заявки: %v", err)
	}
	// Отказать по взятой заявке владелец может: сумма вернётся на баланс.
	setCfg(t, e, "ref.withdraw_min", "100")
	w, err = e.withdraw(300, details)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.TakeWithdraw(ctx, core.AsActor(owner), w.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.RejectWithdraw(ctx, core.AsActor(owner), w.ID, "реквизиты не подошли"); err != nil || e.balance(t) != 300 {
		t.Fatalf("отказ по взятой заявке: %v, баланс %d", err, e.balance(t))
	}
}

// Отмена абонентом и взятие в выплату одновременно: проходит что-то одно. Взяли: отмены не прошли, сумма списана.
// Отменили: взять уже нельзя, сумма вернулась на баланс.
func TestRaceWithdrawTakeCancel(t *testing.T) {
	e := withdrawEnv(t)
	ctx := context.Background()
	w, err := e.withdraw(1200, details)
	if err != nil {
		t.Fatal(err)
	}
	errs := race(func(i int) error {
		if i%2 == 0 {
			_, err := e.c.TakeWithdraw(ctx, core.AsActor(owner), w.ID)
			return err
		}
		_, err := e.c.CancelWithdraw(ctx, e.user.ID, w.ID)
		return err
	})
	v, err := e.c.UserWithdraw(ctx, e.user.ID)
	if err != nil || len(v.History) != 1 {
		t.Fatalf("заявки %+v %v", v.History, err)
	}
	canceled := v.History[0].Status == core.WithdrawCanceled
	cancels := 0
	for i, err := range errs {
		take := i%2 == 0
		if !take && err == nil {
			cancels++
			continue
		}
		switch {
		case take && canceled && !errors.Is(err, core.ErrWithdrawDecided),
			take && !canceled && err != nil,
			!take && canceled && !errors.Is(err, core.ErrWithdrawDecided),
			!take && !canceled && !errors.Is(err, core.ErrWithdrawTaken):
			t.Errorf("вызов %d при отмене %v: %v", i, canceled, err)
		}
	}
	if canceled != (cancels == 1) || cancels > 1 {
		t.Fatalf("прошло отмен %d, заявка отменена %v", cancels, canceled)
	}
	want := int64(300)
	if canceled {
		want = 1500
	}
	if b := e.balance(t); b != want {
		t.Fatalf("баланс %d, ждали %d (отменена %v)", b, want, canceled)
	}
	if err := moneyOK(t, e.st); err != nil {
		t.Fatal(err)
	}
}
