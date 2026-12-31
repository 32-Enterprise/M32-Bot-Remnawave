package core_test

import (
	"context"
	"errors"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/pay/gatewaytest"
)

// Сумма счёта, выведенная кассой по комиссии (FeeInferred), зачисляется, только если касса не сообщала по платежу
// другую сумму. Сообщала: оплата не зачисляется, вторая тревога о сумме не уходит, платёж ждёт админа.
func TestFeeInferredAfterMismatch(t *testing.T) {
	e := newEnv(t)
	if err := e.cfg.Set("fake.enabled", "true"); err != nil {
		t.Fatal(err)
	}
	e.c = core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner,
		Gateways: []core.Gateway{&curFake{Fake: gatewaytest.Fake{Secret: "s"}, cur: "RUB", ext: 30000}}})
	ctx := context.Background()
	reported, _, err := e.c.CreatePayment(ctx, e.user.ID, "fake", 30000)
	if err != nil {
		t.Fatal(err)
	}
	hook := core.GatewayEvent{ExternalID: reported.ExternalID, ExtAmount: 29000, Status: core.PayPaid}
	if err := e.c.Credit(ctx, "fake", hook); !errors.Is(err, core.ErrAmountMismatch) {
		t.Fatalf("уведомление о другой сумме: %v", err)
	}
	byFee := core.GatewayEvent{ExternalID: reported.ExternalID, ExtAmount: 30000, FeeInferred: true, Status: core.PayPaid}
	if err := e.c.Credit(ctx, "fake", byFee); !errors.Is(err, core.ErrAmountMismatch) || e.balance(t) != 0 {
		t.Fatalf("сумма по комиссии после уведомления о другой сумме: %v, баланс %d", err, e.balance(t))
	}
	alerts := 0
	for _, a := range adminTasks(t, e) {
		if a.Key == "admin.amount_mismatch" {
			alerts++
		}
	}
	if alerts != 1 || e.st.Payment(reported.ID).Status != core.PayPending {
		t.Fatalf("тревог о сумме %d, платёж %s", alerts, e.st.Payment(reported.ID).Status)
	}

	fresh, _, err := e.c.CreatePayment(ctx, e.user.ID, "fake", 30000)
	if err != nil {
		t.Fatal(err)
	}
	byFee.ExternalID = fresh.ExternalID
	if err := e.c.Credit(ctx, "fake", byFee); err != nil || e.balance(t) != 30000 {
		t.Fatalf("сумма по комиссии без уведомления о другой сумме: %v, баланс %d", err, e.balance(t))
	}
}
