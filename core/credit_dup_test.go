package core_test

import (
	"context"
	"errors"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
	"github.com/32-Enterprise/worker/pay/manual"
)

// dupStore отвечает ErrDuplicate на выбранный шаг зачисления, как будто база нашла повтор не там,
// где повтор вебхука: второе живое согласие или старая строка истории без отметки «оплачен».
type dupStore struct {
	coretest.Inspect
	consent, ledger bool
}

type dupTx struct {
	core.Tx
	s *dupStore
}

func (t dupTx) CreateConsent(c core.Consent) (int64, error) {
	if t.s.consent {
		return 0, core.ErrDuplicate
	}
	return t.Tx.CreateConsent(c)
}

func (t dupTx) AddLedger(l core.LedgerEntry) (int64, error) {
	if t.s.ledger && l.Reason == core.ReasonTopup {
		return 0, core.ErrDuplicate
	}
	return t.Tx.AddLedger(l)
}

func (s *dupStore) Tx(ctx context.Context, fn func(core.Tx) error) error {
	return s.Inspect.Tx(ctx, func(tx core.Tx) error { return fn(dupTx{Tx: tx, s: s}) })
}

// Зачисление отличает повтор вебхука (платёж уже оплачен) от сбоя внутри зачисления. Сбой согласия
// деньги не отменяет, абонент узнаёт, что автоплатёж не подключился. Другой повтор не выдаётся за
// «уже зачислено»: касса получает ошибку и пришлёт вебхук снова.
func TestCreditDuplicateNotPaid(t *testing.T) {
	cases := []struct {
		name            string
		consent, ledger bool
		wantErr         bool
		wantStatus      core.PayStatus
		wantBalance     int64
		wantNotSaved    int
	}{
		{"согласие не создалось", true, false, false, core.PayPaid, price, 1},
		{"строка истории уже есть", false, true, true, core.PayPending, 0, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newRecEnv(t)
			ds := &dupStore{Inspect: e.st}
			e.c = core.New(core.Deps{Store: ds, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner,
				Gateways: []core.Gateway{e.gw, manual.New(e.cfg)}, Methods: e.cfg})
			ctx := context.Background()
			p, _, err := e.c.CreateSavingPayment(ctx, e.user.ID, "fake", price, "", e.req(true))
			if err != nil {
				t.Fatal(err)
			}
			saved := e.st.Payment(p.ID)
			ds.consent, ds.ledger = tc.consent, tc.ledger
			err = e.c.Credit(ctx, "fake", core.GatewayEvent{PaymentID: p.ID, ExternalID: saved.ExternalID,
				ExtAmount: saved.ExtAmount, Status: core.PayPaid, Method: pmRef})
			if (err != nil) != tc.wantErr {
				t.Fatalf("Credit: %v", err)
			}
			e.process(t)
			if got := e.st.Payment(p.ID).Status; got != tc.wantStatus {
				t.Errorf("статус платежа %s, ждали %s", got, tc.wantStatus)
			}
			if b := e.balance(t); b != tc.wantBalance {
				t.Errorf("баланс %d, ждали %d", b, tc.wantBalance)
			}
			if n := e.sent("notify.recurring_not_saved"); n != tc.wantNotSaved {
				t.Errorf("уведомлений «автоплатёж не подключён» %d, ждали %d", n, tc.wantNotSaved)
			}
			if _, err := e.c.LiveConsent(ctx, e.user.ID); !errors.Is(err, core.ErrNoConsent) {
				t.Errorf("согласие: %v", err)
			}
		})
	}
}
