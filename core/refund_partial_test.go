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
// абонент не получает «платёж возвращён», сумма записывается у платежа, админы получают тревогу на каждый новый
// возврат. Накопленная сумма меньше записанной (уведомление не по порядку) ничего не меняет. Возврат всей суммы,
// как и возврат без суммы (TestRefundReversesCredit), отменяет зачисление остатка: снимает то, что ещё не
// возвращалось, а вернувшееся частями админ поправляет по тревоге.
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
	more := core.GatewayEvent{ExternalID: p.ExternalID, Refunded: 15000, Status: core.PayRefunded}
	old := core.GatewayEvent{ExternalID: p.ExternalID, Refunded: 5000, Status: core.PayRefunded}
	for _, ev := range []core.GatewayEvent{more, old, more} {
		if err := e.c.Credit(ctx, "fake", ev); err != nil {
			t.Fatal(err)
		}
	}
	alerts = partialAlerts(t, e.env)
	if got := e.st.Payment(p.ID); len(alerts) != 2 || alerts[1].Vars["amount"] != "5000" || got.PartRefunded != 15000 {
		t.Fatalf("накопленная сумма 150 ₽: записано %d, тревоги %+v", got.PartRefunded, alerts)
	}
	full := core.GatewayEvent{ExternalID: p.ExternalID, Refunded: 30000, Status: core.PayRefunded}
	if err := e.c.Credit(ctx, "fake", full); err != nil {
		t.Fatal(err)
	}
	if b, st := e.balance(t), e.st.Payment(p.ID).Status; b != 15000 || st != core.PayRefunded {
		t.Fatalf("полный возврат: баланс %d, платёж %s, ждали 15000 и refunded", b, st)
	}
}

// paidVia пополняет баланс платежом кассы fake на amount и отдаёт платёж.
func paidVia(t *testing.T, e *payEnv, amount int64) core.Payment {
	t.Helper()
	ctx := context.Background()
	p, _, err := e.c.CreatePayment(ctx, e.user.ID, "fake", amount)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.c.Credit(ctx, "fake", core.GatewayEvent{ExternalID: p.ExternalID, ExtAmount: amount, Status: core.PayPaid}); err != nil {
		t.Fatal(err)
	}
	return p
}

// Касса вернула 100 ₽ из платежа 300 ₽, админ по тревоге снял их правкой баланса. Потом касса вернула остаток
// и прислала накопленную сумму 300 ₽: с абонента снимается только остаток 200 ₽, за платёж всего снято 300 ₽.
func TestPartialThenRestRefundTakesOnlyRest(t *testing.T) {
	e := newPayEnv(t)
	ctx := context.Background()
	paidVia(t, e, 50000)
	p := paidVia(t, e, 30000)
	refund := func(back int64) {
		t.Helper()
		if err := e.c.Credit(ctx, "fake", core.GatewayEvent{ExternalID: p.ExternalID, Refunded: back, Status: core.PayRefunded}); err != nil {
			t.Fatal(err)
		}
	}
	refund(10000)
	if n := len(partialAlerts(t, e.env)); n != 1 || e.balance(t) != 80000 {
		t.Fatalf("частичный возврат: тревог %d, баланс %d", n, e.balance(t))
	}
	if _, err := e.c.AdminAdjust(ctx, core.AsActor(owner), e.user.ID, -10000, "частичный возврат"); err != nil {
		t.Fatal(err)
	}
	refund(30000)
	if b, st := e.balance(t), e.st.Payment(p.ID).Status; b != 50000 || st != core.PayRefunded {
		t.Fatalf("возврат остатка: баланс %d, платёж %s, ждали 50000 и refunded", b, st)
	}
}

// Касса шлёт возвраты по одному с номером возврата (как CloudPayments): повтор того же возврата не записывается
// второй раз, другой возврат на ту же сумму записывается, каждый новый даёт тревогу со своей суммой. Возврат,
// после которого вернули всё, снимает с абонента только то, что ещё не возвращалось.
func TestPartialRefundsOneByOne(t *testing.T) {
	e := newPayEnv(t)
	ctx := context.Background()
	p := paidVia(t, e, 30000)
	refund := func(id string, back int64) {
		t.Helper()
		ev := core.GatewayEvent{ExternalID: p.ExternalID, Refunded: back, RefundID: id, Status: core.PayRefunded}
		if err := e.c.Credit(ctx, "fake", ev); err != nil {
			t.Fatal(err)
		}
	}
	refund("r1", 10000)
	refund("r1", 10000)
	refund("r2", 10000)
	got := e.st.Payment(p.ID)
	if got.PartRefunded != 20000 || got.PartRefundedExt != 20000 || got.Status != core.PayPaid || e.balance(t) != 30000 {
		t.Fatalf("два возврата по 100 ₽: записано %d (%d в валюте кассы), платёж %s, баланс %d",
			got.PartRefunded, got.PartRefundedExt, got.Status, e.balance(t))
	}
	alerts := partialAlerts(t, e.env)
	if len(alerts) != 2 || alerts[0].Vars["amount"] != "10000" || alerts[1].Vars["amount"] != "10000" {
		t.Fatalf("тревоги: %+v", alerts)
	}
	refund("r3", 10000)
	if b, st := e.balance(t), e.st.Payment(p.ID).Status; b != 20000 || st != core.PayRefunded {
		t.Fatalf("последний возврат: баланс %d, платёж %s, ждали 20000 и refunded", b, st)
	}
	refund("r2", 10000)
	if b := e.balance(t); b != 20000 || len(partialAlerts(t, e.env)) != 2 {
		t.Fatalf("повтор после полного возврата: баланс %d, тревог %d", b, len(partialAlerts(t, e.env)))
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
