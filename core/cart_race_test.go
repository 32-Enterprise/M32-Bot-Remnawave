package core_test

import (
	"context"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
	"github.com/32-Enterprise/worker/pay/manual"
)

// cartGapStore ловит промежуток, когда выбор корзины уже прочитан, а покупка по нему ещё не прошла:
// транзакция прочитала выбор и закончилась, а выбор остался на месте. В этот промежуток один раз
// выполняется gap, как будто в ту же секунду пришёл другой запрос.
type cartGapStore struct {
	coretest.Inspect
	gap func()
}

type cartReadTx struct {
	core.Tx
	read *int64
}

func (t cartReadTx) PendingBuy(userID int64) (core.PendingBuy, error) {
	*t.read = userID
	return t.Tx.PendingBuy(userID)
}

func (s *cartGapStore) Tx(ctx context.Context, fn func(core.Tx) error) error {
	var read int64
	err := s.Inspect.Tx(ctx, func(tx core.Tx) error { return fn(cartReadTx{Tx: tx, read: &read}) })
	if err != nil || read == 0 || s.gap == nil {
		return err
	}
	left := s.Inspect.Tx(ctx, func(tx core.Tx) error {
		_, err := tx.PendingBuy(read)
		return err
	}) == nil
	if left {
		gap := s.gap
		s.gap = nil
		gap()
	}
	return nil
}

func TestSmartCartNoSecondCharge(t *testing.T) {
	cases := []struct {
		name string
		// other это запрос, который приходит, пока корзина покупает. late: выполнить его и тогда,
		// когда промежутка не было (второе зачисление придёт всё равно, а ручную покупку после
		// покупки корзиной абонент делает уже осознанно).
		other func(t *testing.T, e *payEnv, tr core.Tariff)
		late  bool
	}{
		{"ручная покупка", func(t *testing.T, e *payEnv, tr core.Tariff) {
			out, err := e.c.BuyOrRemember(context.Background(), e.user.ID, tr.ID, 30, tr.Periods[0].Price, "manual-buy-0000000001")
			if err != nil || out.Short != nil {
				t.Fatalf("ручная покупка: %+v %v", out, err)
			}
		}, false},
		{"второе зачисление", func(t *testing.T, e *payEnv, _ core.Tariff) { e.pay(t, 30000) }, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newPayEnv(t)
			gs := &cartGapStore{Inspect: e.st}
			e.c = core.New(core.Deps{Store: gs, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes,
				OwnerID: owner, Gateways: []core.Gateway{e.fake, manual.New(e.cfg)}})
			tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 30000})
			if err := e.c.RememberBuy(context.Background(), e.user.ID, tr.ID, 30, 30000); err != nil {
				t.Fatal(err)
			}
			amount := int64(60000)
			if tc.late {
				amount = 30000
			}
			gs.gap = func() { tc.other(t, e, tr) }
			e.pay(t, amount)
			if gs.gap != nil && tc.late {
				gs.gap = nil
				tc.other(t, e, tr)
			}
			if b := balance(t, e.st, e.user.ID); b != 30000 {
				t.Fatalf("баланс %d, ждали 30000: выбор корзины куплен второй раз", b)
			}
			sub, err := e.c.Sub(context.Background(), e.user.ID)
			if err != nil || sub.ExpiresAt.Sub(e.clock.Now()) != 30*24*time.Hour {
				t.Fatalf("подписка не на 30 дней: %+v (%v)", sub, err)
			}
		})
	}
}
