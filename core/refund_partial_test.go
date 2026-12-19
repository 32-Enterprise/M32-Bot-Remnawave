package core_test

import (
	"context"
	"errors"
	"strconv"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// partialAlerts отдаёт тревоги о частичном возврате из очереди.
func partialAlerts(t *testing.T, e *env) []core.AdminTask {
	t.Helper()
	var out []core.AdminTask
	for _, a := range adminTasks(t, e) {
		if a.Key == "admin.partial_refund" {
			out = append(out, a)
		}
	}
	return out
}

// Касса назвала сумму возврата меньше платежа: ядро не умеет отменить часть, поэтому зачисление остаётся,
// абонент не получает «платёж возвращён», админы один раз на сумму получают тревогу. Возврат всей суммы,
// как и возврат без суммы (TestRefundReversesCredit), отменяет зачисление.
func TestPartialRefundKeepsCredit(t *testing.T) {
	e := newPayEnv(t)
	ctx := context.Background()
	p, _, err := e.c.CreatePayment(ctx, e.user.ID, "fake", 30000)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.c.Credit(ctx, "fake", core.GatewayEvent{ExternalID: p.ExternalID, ExtAmount: 30000, Status: core.PayPaid}); err != nil {
		t.Fatal(err)
	}
	part := core.GatewayEvent{ExternalID: p.ExternalID, Refunded: 10000, Status: core.PayRefunded}
	for range 2 {
		if err := e.c.Credit(ctx, "fake", part); err != nil {
			t.Fatal(err)
		}
	}
	if b, st := e.balance(t), e.st.Payment(p.ID).Status; b != 30000 || st != core.PayPaid {
		t.Fatalf("возврат 100 из 300: баланс %d, платёж %s", b, st)
	}
	alerts := partialAlerts(t, e.env)
	if len(alerts) != 1 || alerts[0].Topic != core.TopicPayments || alerts[0].Vars["amount"] != "10000" ||
		alerts[0].Vars["payment"] != strconv.FormatInt(p.ID, 10) {
		t.Fatalf("тревоги о частичном возврате: %+v", alerts)
	}
	if got := countNotify(t, e.env, "notify.refunded"); got != 0 {
		t.Fatalf("абоненту «платёж возвращён» после частичного возврата: %d", got)
	}
	// Чужой номер оплаты: возврат не наш, тревоги нет.
	foreign := core.GatewayEvent{PaymentID: p.ID, ExternalID: "fake-old", Refunded: 5000, Status: core.PayRefunded}
	if err := e.c.Credit(ctx, "fake", foreign); !errors.Is(err, core.ErrInvalid) || len(partialAlerts(t, e.env)) != 1 {
		t.Fatalf("частичный возврат по чужому номеру: %v", err)
	}
	full := core.GatewayEvent{ExternalID: p.ExternalID, Refunded: 30000, Status: core.PayRefunded}
	if err := e.c.Credit(ctx, "fake", full); err != nil {
		t.Fatal(err)
	}
	if b, st := e.balance(t), e.st.Payment(p.ID).Status; b != 0 || st != core.PayRefunded {
		t.Fatalf("полный возврат: баланс %d, платёж %s", b, st)
	}
}

// Частичный возврат пришёл раньше оплаты: платёж не закрывается как возвращённый, оплата зачисляется,
// а тревога у админов уже есть.
func TestPartialRefundBeforePaid(t *testing.T) {
	e := newPayEnv(t)
	ctx := context.Background()
	p, _, err := e.c.CreatePayment(ctx, e.user.ID, "fake", 30000)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.c.Credit(ctx, "fake", core.GatewayEvent{ExternalID: p.ExternalID, Refunded: 10000, Status: core.PayRefunded}); err != nil {
		t.Fatal(err)
	}
	if st := e.st.Payment(p.ID).Status; st != core.PayPending {
		t.Fatalf("частичный возврат закрыл неоплаченный платёж: %s", st)
	}
	if err := e.c.Credit(ctx, "fake", core.GatewayEvent{ExternalID: p.ExternalID, ExtAmount: 30000, Status: core.PayPaid}); err != nil {
		t.Fatal(err)
	}
	if b := e.balance(t); b != 30000 || len(partialAlerts(t, e.env)) != 1 {
		t.Fatalf("баланс %d, тревог %d", b, len(partialAlerts(t, e.env)))
	}
}
