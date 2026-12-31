package core_test

import (
	"context"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Бот стоял дольше срока платежа, и на первый вопрос касса не ответила. Оплаченный платёж не истекает: сверка спрашивает
// снова и зачисляет его, как только касса ответит. «Счёт истёк» абонент не получает.
func TestReconcileAfterDowntimeKeepsPaidOnGatewayError(t *testing.T) {
	ctx := context.Background()
	e, g := newWrongSumEnv(t, 30000)
	p, _, err := e.c.CreatePayment(ctx, e.user.ID, "fake", 30000)
	if err != nil {
		t.Fatal(err)
	}
	g.down = true
	e.clock.Add(30 * time.Hour)
	for range 3 {
		if n, err := e.c.ReconcilePayments(ctx); err != nil || n != 0 {
			t.Fatalf("касса молчит: зачислено %d (%v)", n, err)
		}
		if st := e.st.Payment(p.ID).Status; st != core.PayPending {
			t.Fatalf("касса молчит, а платёж %s", st)
		}
		e.clock.Add(time.Hour)
	}
	g.down = false
	if n, err := e.c.ReconcilePayments(ctx); err != nil || n != 1 || e.balance(t) != 30000 {
		t.Fatalf("касса ответила: зачислено %d, баланс %d (%v)", n, e.balance(t), err)
	}
	if _, _, expired := payNotes(t, e); expired != 0 {
		t.Fatalf("сообщений «счёт истёк» %d", expired)
	}
}

// Касса не отвечает совсем (нет ключа для проверки, адрес закрыт): лишние сутки после срока платежа вышли,
// и он истекает, а не опрашивается вечно.
func TestReconcileGatewayNeverAnswers(t *testing.T) {
	ctx := context.Background()
	e, g := newWrongSumEnv(t, 30000)
	p, _, err := e.c.CreatePayment(ctx, e.user.ID, "fake", 30000)
	if err != nil {
		t.Fatal(err)
	}
	g.down = true
	e.clock.Add(24*time.Hour + time.Minute)
	for _, step := range []struct {
		wait time.Duration
		want core.PayStatus
	}{{0, core.PayPending}, {24*time.Hour - time.Minute, core.PayPending}, {2 * time.Minute, core.PayExpired}} {
		e.clock.Add(step.wait)
		if _, err := e.c.ReconcilePayments(ctx); err != nil {
			t.Fatal(err)
		}
		if st := e.st.Payment(p.ID).Status; st != step.want {
			t.Fatalf("через %v платёж %s, ждали %s", step.wait, st, step.want)
		}
	}
	if _, _, expired := payNotes(t, e); expired != 1 {
		t.Fatalf("сообщений «счёт истёк» %d, ждали одно", expired)
	}
}
