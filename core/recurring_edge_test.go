package core_test

import (
	"context"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/pay/manual"
)

// payments считает платежи абонента по статусам.
func (e *recEnv) payments() map[core.PayStatus]int {
	out := map[core.PayStatus]int{}
	for _, p := range e.st.AllPayments() {
		out[p.Status]++
	}
	return out
}

// Автоплатёж на границах: что списывается, что ждёт и что закрывается, и сколько денег у абонента после.
func TestRecurringEdges(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name string
		// do готовит согласие и прогоняет задачу списаний.
		do func(t *testing.T, e *recEnv)
		// charges это сколько списаний ушло в кассу, status и fails это согласие после.
		charges int
		status  core.ConsentStatus
		fails   int
		why     string
		balance int64
	}{
		{"подписка кончилась: согласие ждёт новой покупки", func(t *testing.T, e *recEnv) {
			e.subscribe(t, pmRef)
			e.clock.Add(31 * 24 * time.Hour)
			if _, err := e.c.ExpireDue(ctx); err != nil {
				t.Fatal(err)
			}
			e.charge(t)
		}, 0, core.ConsentActive, 0, "", 0},
		{"оплата прошла, покупки ещё нет: согласие не трогается первый час", func(t *testing.T, e *recEnv) {
			p, _, err := e.c.CreateSavingPayment(ctx, e.user.ID, "fake", price, "", e.req(true))
			if err != nil {
				t.Fatal(err)
			}
			e.paid(t, p, pmRef)
			e.charge(t)
		}, 0, core.ConsentActive, 0, "", price},
		{"покупки так и не было: согласие приостановлено", func(t *testing.T, e *recEnv) {
			p, _, err := e.c.CreateSavingPayment(ctx, e.user.ID, "fake", price, "", e.req(true))
			if err != nil {
				t.Fatal(err)
			}
			e.paid(t, p, pmRef)
			e.clock.Add(2 * time.Hour)
			e.charge(t)
		}, 0, core.ConsentPaused, 0, core.PauseTariff, price},
		{"бан мимо сценария бана: согласие отозвано, списания нет", func(t *testing.T, e *recEnv) {
			e.subscribe(t, pmRef)
			u, err := e.st.User(ctx, e.user.ID)
			if err != nil {
				t.Fatal(err)
			}
			u.BannedAt = e.clock.Now()
			e.st.SetUser(u)
			e.beforeEnd(t, 47)
			e.charge(t)
		}, 0, core.ConsentRevoked, 0, "", 0},
		{"ответ потерялся, касса ещё обрабатывает: попытка ждёт", func(t *testing.T, e *recEnv) {
			e.subscribe(t, pmRef)
			e.gw.LoseResponse = true
			e.beforeEnd(t, 47)
			e.charge(t)
			e.clock.Add(3 * time.Hour)
			e.charge(t)
			if got := e.payments()[core.PayPending]; got != 1 {
				t.Fatalf("ждущих платежей %d, ждали 1", got)
			}
		}, 1, core.ConsentActive, 0, "", 0},
		{"ответ потерялся, касса молчит дольше: попытка закрыта отказом", func(t *testing.T, e *recEnv) {
			e.subscribe(t, pmRef)
			e.gw.LoseResponse = true
			e.beforeEnd(t, 47)
			e.charge(t)
			e.clock.Add(5 * time.Hour)
			e.charge(t)
		}, 1, core.ConsentActive, 1, "", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newRecEnv(t)
			tc.do(t, e)
			cs, err := e.c.Consents(ctx, e.user.ID)
			if err != nil || len(cs) == 0 {
				t.Fatalf("согласия: %+v %v", cs, err)
			}
			last := cs[0]
			for _, c := range cs {
				if c.ID > last.ID {
					last = c
				}
			}
			if got := len(e.gw.Charges()); got != tc.charges {
				t.Errorf("списаний %d, ждали %d", got, tc.charges)
			}
			if last.Status != tc.status || last.Fails != tc.fails || (tc.why != "" && last.Why != tc.why) {
				t.Errorf("согласие %s/%s отказов %d, ждали %s/%s %d", last.Status, last.Why, last.Fails, tc.status, tc.why, tc.fails)
			}
			if b := e.balance(t); b != tc.balance {
				t.Errorf("баланс %d, ждали %d", b, tc.balance)
			}
		})
	}
}

// Касса автоплатежа пропала из настроек: попытка закрывается отказом, денег не берут, повтор через сутки.
func TestRecurringGatewayGone(t *testing.T) {
	e := newRecEnv(t)
	e.subscribe(t, pmRef)
	e.c = core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner,
		Gateways: []core.Gateway{manual.New(e.cfg)}, Methods: e.cfg})
	e.beforeEnd(t, 47)
	e.charge(t)
	if len(e.gw.Charges()) != 0 {
		t.Fatal("списали через кассу, которой нет")
	}
	if cs := e.consent(t); cs.Fails != 1 || cs.Status != core.ConsentActive {
		t.Fatalf("согласие после отказа: %+v", cs)
	}
	if got := e.payments()[core.PayFailed]; got != 1 {
		t.Fatalf("платёж попытки не закрыт: %+v", e.payments())
	}
}

// Списание оплачено, а продлить нельзя (тариф удалили): деньги остаются на балансе, абонент узнаёт об этом,
// повтор вебхука второго зачисления и второго сообщения не даёт.
func TestRecurringPaidButCannotRenew(t *testing.T) {
	e := newRecEnv(t)
	e.subscribe(t, pmRef)
	end := e.sub(t).ExpiresAt
	e.beforeEnd(t, 47)
	e.charge(t)
	e.st.DeleteTariff(e.plan.ID)
	e.confirmCharge(t)
	e.confirmCharge(t)
	e.process(t)
	if got := e.sub(t).ExpiresAt; !got.Equal(end) {
		t.Fatalf("удалённый тариф продлён: %v", got)
	}
	if b := e.balance(t); b != price {
		t.Fatalf("баланс %d, ждали %d: деньги списания должны остаться", b, price)
	}
	if n := e.sent("notify.recurring_failed"); n != 1 {
		t.Fatalf("сообщений о непродлении %d, ждали 1", n)
	}
}

// ChargeAllowed вне ядра пропускает списание, внутри отвечает проверкой, которую поставило ядро.
func TestChargeAllowed(t *testing.T) {
	ctx := context.Background()
	if !core.ChargeAllowed(ctx) {
		t.Fatal("без проверки списание запрещено")
	}
	for _, want := range []bool{true, false} {
		if got := core.ChargeAllowed(core.WithChargeGuard(ctx, func() bool { return want })); got != want {
			t.Fatalf("проверка %v, ответ %v", want, got)
		}
	}
	if err := core.RecordChargeExt(ctx, "ext-1"); err != nil {
		t.Fatalf("запись номера вне ядра: %v", err)
	}
}

// Кассы с автоплатежом показываются, только когда автоплатёж включён, и только те, что его умеют.
func TestRecurringGateways(t *testing.T) {
	e := newRecEnv(t)
	got := e.c.RecurringGateways()
	if len(got) != 1 || got[0].Name != "fake" {
		t.Fatalf("кассы автоплатежа: %+v", got)
	}
	if err := e.cfg.Set("recurring.enabled", "false"); err != nil {
		t.Fatal(err)
	}
	if got := e.c.RecurringGateways(); got != nil {
		t.Fatalf("автоплатёж выключен, а кассы есть: %+v", got)
	}
}
