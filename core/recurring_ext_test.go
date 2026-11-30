package core_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/pay/gatewaytest"
	"github.com/32-Enterprise/worker/pay/manual"
)

// extStore роняет запись номера платежа кассы, пока fail взведён: сбой базы между запросами кассы.
type extStore struct {
	*extFlag
	core.Store
}

type extFlag struct{ fail, consent bool }

type extTx struct {
	core.Tx
	f *extFlag
}

func (t extTx) SetPaymentExt(id int64, ext string, amount int64, cur string) error {
	if t.f.fail {
		return errors.New("база недоступна")
	}
	return t.Tx.SetPaymentExt(id, ext, amount, cur)
}

func (t extTx) Consent(id int64) (core.Consent, error) {
	if t.f.consent {
		return core.Consent{}, errors.New("база недоступна")
	}
	return t.Tx.Consent(id)
}

func (s extStore) Tx(ctx context.Context, fn func(core.Tx) error) error {
	return s.Store.Tx(ctx, func(tx core.Tx) error { return fn(extTx{Tx: tx, f: s.extFlag}) })
}

// twoStep это касса как Т-Банк: Init выдаёт новый номер на каждый вызов, ключа повтора нет, Charge списывает.
// Номер отдаётся ядру до списания.
type twoStep struct {
	*gatewaytest.FakeRecurrer
	inits int
}

func (g *twoStep) Charge(ctx context.Context, method string, p core.Payment, key string, hooks core.ChargeHooks) (core.ChargeResult, error) {
	g.inits++
	ext := fmt.Sprintf("ts-%d", g.inits)
	if err := hooks.Record(ext); err != nil {
		return core.ChargeResult{}, err
	}
	res, err := g.FakeRecurrer.Charge(ctx, method, p, key, hooks)
	res.ExternalID = ext
	return res, err
}

// Касса без ключа повтора: номер платежа записывается до списания. Запись упала: списания нет, повтор
// идёт заново и списывает один раз; записанный номер больше не даёт повторов.
func TestChargeExtSavedBeforeCharge(t *testing.T) {
	e := newRecEnv(t)
	e.subscribe(t, pmRef)
	e.gw.NoDedupe = true
	gw := &twoStep{FakeRecurrer: e.gw}
	flag := &extFlag{}
	e.c = core.New(core.Deps{Store: extStore{extFlag: flag, Store: e.st}, Clock: e.clock, Config: e.cfg, Panel: e.panel,
		Notifier: e.notes, OwnerID: owner, Gateways: []core.Gateway{gw, manual.New(e.cfg)}, Methods: e.cfg})
	e.beforeEnd(t, 47)

	flag.fail = true
	e.charge(t)
	if n := len(e.gw.Charges()); n != 0 {
		t.Fatalf("номер платежа не записан, а касса списала: %d", n)
	}
	flag.fail = false
	for range 3 {
		e.clock.Add(2 * time.Minute)
		e.charge(t)
	}
	if n := len(e.gw.Charges()); n != 1 {
		t.Fatalf("списаний %d, нужно одно", n)
	}
	if p := e.st.Payment(e.gw.Charges()[0].PaymentID); p.ExternalID != "ts-2" {
		t.Fatalf("номер платежа кассы: %q", p.ExternalID)
	}
	if cs := e.consent(t); cs.Fails != 0 {
		t.Fatal("сбой записи засчитан отказом")
	}
	end := e.sub(t).ExpiresAt
	e.confirmCharge(t)
	if got := e.sub(t).ExpiresAt; !got.Equal(end.Add(month)) {
		t.Fatalf("подписка не продлена: %v", got)
	}
}

// guardStep это касса в два шага, у которой база падает ровно на проверке согласия между шагами.
type guardStep struct {
	*gatewaytest.FakeRecurrer
	flag *extFlag
}

func (g guardStep) Charge(ctx context.Context, method string, p core.Payment, key string, hooks core.ChargeHooks) (core.ChargeResult, error) {
	g.flag.consent = g.flag.fail
	ok, err := hooks.Allow()
	g.flag.consent = false
	if err != nil {
		return core.ChargeResult{}, err
	}
	if !ok {
		return core.ChargeResult{Declined: true, Reason: core.ConsentOff}, nil
	}
	return g.FakeRecurrer.Charge(ctx, method, p, key, hooks)
}

// Сбой базы при проверке согласия между шагами кассы: денег не взято, попытка не потрачена и не засчитана
// отказом, повтор списывает один раз.
func TestChargeGuardFailureKeepsAttempt(t *testing.T) {
	e := newRecEnv(t)
	e.subscribe(t, pmRef)
	flag := &extFlag{fail: true}
	e.c = core.New(core.Deps{Store: extStore{extFlag: flag, Store: e.st}, Clock: e.clock, Config: e.cfg, Panel: e.panel,
		Notifier: e.notes, OwnerID: owner, Gateways: []core.Gateway{guardStep{FakeRecurrer: e.gw, flag: flag}, manual.New(e.cfg)},
		Methods: e.cfg})
	e.beforeEnd(t, 47)

	e.charge(t)
	if n := len(e.gw.Charges()); n != 0 {
		t.Fatalf("согласие не проверено, а касса списала: %d", n)
	}
	if cs := e.consent(t); cs.Fails != 0 || cs.Status != core.ConsentActive {
		t.Fatalf("сбой проверки засчитан отказом: %+v", cs)
	}
	if n := e.sent("notify.recurring_retry"); n != 0 {
		t.Fatalf("абоненту ушло %d сообщений о повторе", n)
	}
	flag.fail = false
	for range 3 {
		e.clock.Add(2 * time.Minute)
		e.charge(t)
	}
	if n := len(e.gw.Charges()); n != 1 {
		t.Fatalf("списаний %d, нужно одно", n)
	}
	end := e.sub(t).ExpiresAt
	e.confirmCharge(t)
	if got := e.sub(t).ExpiresAt; !got.Equal(end.Add(month)) {
		t.Fatalf("подписка не продлена: %v", got)
	}
}
