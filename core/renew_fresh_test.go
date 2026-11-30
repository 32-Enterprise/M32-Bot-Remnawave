package core_test

import (
	"context"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

// subsGapStore выполняет gap один раз сразу после того, как прогон автопродления прочитал список подписок:
// подписка меняется между снимком и транзакцией продления.
type subsGapStore struct {
	coretest.Inspect
	gap func()
}

type subsReadTx struct {
	core.Tx
	read *bool
}

func (t subsReadTx) ActiveSubsUntil(at time.Time) ([]core.Subscription, error) {
	*t.read = true
	return t.Tx.ActiveSubsUntil(at)
}

func (s *subsGapStore) Tx(ctx context.Context, fn func(core.Tx) error) error {
	read := false
	err := s.Inspect.Tx(ctx, func(tx core.Tx) error { return fn(subsReadTx{Tx: tx, read: &read}) })
	if err == nil && read && s.gap != nil {
		gap := s.gap
		s.gap = nil
		gap()
	}
	return err
}

// Автопродление покупает по свежей подписке из транзакции: тариф и срок, сменённые после снимка, продлеваются
// своей ценой, а старый тариф не встаёт ждущей сменой.
func TestAutoRenewUsesFreshSub(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	gs := &subsGapStore{Inspect: e.st}
	e.c = core.New(core.Deps{Store: gs, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner})
	month := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	pro := e.tariff(t, "Про", core.Period{Days: 30, Price: 300}, core.Period{Days: 90, Price: 800})
	e.topup(t, 10000)
	if _, err := e.c.Buy(ctx, e.user.ID, month.ID, 30); err != nil {
		t.Fatal(err)
	}
	if err := e.c.SetAutoRenew(ctx, e.user.ID, true); err != nil {
		t.Fatal(err)
	}
	e.clock.Add(29 * 24 * time.Hour)
	var end time.Time
	gs.gap = func() {
		sub, err := e.st.SubByUser(ctx, e.user.ID)
		if err != nil {
			t.Fatal(err)
		}
		sub.TariffID, sub.PeriodDays, sub.Price = pro.ID, 90, 800
		end = sub.ExpiresAt
		e.st.SetSub(sub)
	}
	if n, err := e.c.AutoRenewDue(ctx); err != nil || n != 1 {
		t.Fatalf("продлено %d: %v", n, err)
	}
	sub, _ := e.c.Sub(ctx, e.user.ID)
	if sub.TariffID != pro.ID || sub.PeriodDays != 90 || sub.NextTariffID != 0 || !sub.ExpiresAt.Equal(end.Add(90*24*time.Hour)) {
		t.Fatalf("продлено не по свежей подписке: %+v", sub)
	}
	if b := e.balance(t); b != 10000-100-800 {
		t.Fatalf("баланс %d", b)
	}
}
