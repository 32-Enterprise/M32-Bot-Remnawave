package store

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
	"github.com/32-Enterprise/worker/pay/gatewaytest"
)

func payCore(t *testing.T) (*core.Core, *CoreStore, int64, *gatewaytest.Fake) {
	t.Helper()
	s, uid := newCoreStore(t)
	cfg := coretest.NewConfig(t)
	if err := cfg.Set("fake.enabled", "true"); err != nil {
		t.Fatal(err)
	}
	fake := &gatewaytest.Fake{Secret: "s", Paid: map[string]bool{}}
	c := core.New(core.Deps{Store: s, Clock: coretest.NewClock(tNow), Config: cfg, Gateways: []core.Gateway{fake}, OwnerID: 1})
	return c, s, uid, fake
}

// TestCreditConcurrentOnce: вебхуки и сверка приходят одновременно, а деньги зачисляются один раз.
func TestCreditConcurrentOnce(t *testing.T) {
	c, s, uid, fake := payCore(t)
	ctx := context.Background()
	p, _, err := c.CreatePayment(ctx, uid, "fake", 30000)
	if err != nil {
		t.Fatal(err)
	}
	fake.Paid[p.ExternalID] = true
	ev := core.GatewayEvent{ExternalID: p.ExternalID, ExtAmount: 30000, Status: core.PayPaid}

	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() {
			if i%2 == 0 {
				_ = c.Credit(ctx, "fake", ev)
			} else {
				_, _ = c.ReconcilePayments(ctx)
			}
		})
	}
	wg.Wait()
	u, _ := s.User(ctx, uid)
	var rows int
	if err := s.db.R.QueryRow("SELECT COUNT(*) FROM ledger WHERE ref_type = 'payment'").Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if u.Balance != 30000 || rows != 1 {
		t.Fatalf("баланс %d и строк зачисления %d, ждали 30000 и 1", u.Balance, rows)
	}
}

func TestPaymentRoundTrip(t *testing.T) {
	c, s, uid, _ := payCore(t)
	ctx := context.Background()
	p, inv, err := c.CreatePayment(ctx, uid, "fake", 30000)
	if err != nil {
		t.Fatal(err)
	}
	tx(t, s, func(tx core.Tx) error {
		got, err := tx.PaymentByExt("fake", inv.ExternalID)
		if err == nil && (got.ID != p.ID || got.ExtAmount != 30000 || got.ExtCurrency != "RUB" || got.Status != core.PayPending) {
			t.Errorf("платёж прочитан не так: %+v", got)
		}
		return err
	})
	pending, err := s.PendingPayments(ctx, tNow.Add(time.Second))
	if err != nil || len(pending) != 1 {
		t.Fatalf("ждали один ожидающий платёж: %d (%v)", len(pending), err)
	}
}

func TestPaymentExternalUnique(t *testing.T) {
	_, s, uid, _ := payCore(t)
	var a, b int64
	tx(t, s, func(tx core.Tx) error {
		var err error
		if a, err = tx.CreatePayment(core.Payment{UserID: uid, Gateway: "stars", Amount: 100, Status: core.PayPending, CreatedAt: tNow}); err != nil {
			return err
		}
		b, err = tx.CreatePayment(core.Payment{UserID: uid, Gateway: "stars", Amount: 100, Status: core.PayPending, CreatedAt: tNow})
		return err
	})
	tx(t, s, func(tx core.Tx) error {
		ok, err := tx.MarkPaid(a, "charge-1", tNow)
		if !ok {
			t.Error("первая оплата не отмечена")
		}
		return err
	})
	err := s.Tx(context.Background(), func(tx core.Tx) error { _, err := tx.MarkPaid(b, "charge-1", tNow); return err })
	if !errors.Is(err, core.ErrDuplicate) {
		t.Fatalf("тот же номер оплаты Telegram на другом платеже: ждали ErrDuplicate, получили %v", err)
	}
}

// PaidSum считает только оплаченные платежи: ожидающий и возвращённый не в счёт.
func TestPaidSum(t *testing.T) {
	_, s, uid, _ := payCore(t)
	tx(t, s, func(tx core.Tx) error {
		if sum, err := tx.PaidSum(uid); err != nil || sum != 0 {
			t.Errorf("без оплат: %d %v", sum, err)
		}
		var ids [3]int64
		for i, amount := range []int64{100, 9900, 5000} {
			id, err := tx.CreatePayment(core.Payment{UserID: uid, Gateway: "fake", Amount: amount, Status: core.PayPending, CreatedAt: tNow})
			if err != nil {
				return err
			}
			ids[i] = id
		}
		for _, id := range ids {
			if _, err := tx.MarkPaid(id, "", tNow); err != nil {
				return err
			}
		}
		if _, err := tx.MarkRefunded(ids[2], tNow); err != nil {
			return err
		}
		if _, err := tx.CreatePayment(core.Payment{UserID: uid, Gateway: "fake", Amount: 700, Status: core.PayPending, CreatedAt: tNow}); err != nil {
			return err
		}
		if sum, err := tx.PaidSum(uid); err != nil || sum != 10000 {
			t.Errorf("сумма оплат %d, ждали 10000 (%v)", sum, err)
		}
		return nil
	})
}

// RefRealUsed копит учтённые в рефералке настоящие деньги абонента, без абонента ErrNotFound.
func TestRefRealUsed(t *testing.T) {
	_, s, uid, _ := payCore(t)
	tx(t, s, func(tx core.Tx) error {
		for _, n := range []int64{500, 1500} {
			if err := tx.AddRefRealUsed(uid, n); err != nil {
				return err
			}
		}
		if used, err := tx.RefRealUsed(uid); err != nil || used != 2000 {
			t.Errorf("учтено: %d %v", used, err)
		}
		if _, err := tx.RefRealUsed(uid + 100); !errors.Is(err, core.ErrNotFound) {
			t.Errorf("чужой абонент: %v", err)
		}
		return nil
	})
}
