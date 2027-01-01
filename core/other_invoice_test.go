package core_test

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/pay"
	"github.com/32-Enterprise/worker/pay/gatewaytest"
)

// otherFake это касса, у которой под номером заказа нашлась только оплата, не совпавшая с платежом.
type otherFake struct{ gatewaytest.Fake }

func (f *otherFake) Status(context.Context, core.Payment) (core.GatewayEvent, error) {
	return core.GatewayEvent{}, pay.ErrOtherInvoice
}

// Сверка и проверка платежа нашли у кассы оплату, которая не совпала с платежом: журнал говорит именно это,
// а не что касса не ответила. Платёж ждёт.
func TestOtherInvoiceInLog(t *testing.T) {
	var log bytes.Buffer
	e := newEnv(t)
	if err := e.cfg.Set("fake.enabled", "true"); err != nil {
		t.Fatal(err)
	}
	e.c = core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner,
		Log: slog.New(slog.NewTextHandler(&log, nil)), Gateways: []core.Gateway{&otherFake{gatewaytest.Fake{Secret: "s"}}}})
	ctx := context.Background()
	p, _, err := e.c.CreatePayment(ctx, e.user.ID, "fake", 30000)
	if err != nil {
		t.Fatal(err)
	}
	e.clock.Add(2 * time.Minute)
	if n, err := e.c.ReconcilePayments(ctx); err != nil || n != 0 {
		t.Fatalf("сверка: зачислено %d (%v)", n, err)
	}
	got, err := e.c.MyPayment(ctx, e.user.ID, p.ID)
	if err != nil || got.Status != core.PayPending {
		t.Fatalf("проверка: %s (%v)", got.Status, err)
	}
	if out := log.String(); strings.Count(out, "оплата у кассы не совпала с платежом") != 2 || strings.Contains(out, "не ответила") {
		t.Fatalf("журнал: %q", out)
	}
}
