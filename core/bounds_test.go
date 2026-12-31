package core_test

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

// Края, которые не держал ни один тест: их нашли мутационные тесты (make mutate).

// Сумма платежа на краях: ноль и минус отклоняются и без пределов кассы, сумма ровно на верхнем пределе проходит.
func TestPaymentAmountEdges(t *testing.T) {
	cases := []struct {
		name     string
		min, max string
		amount   int64
		ok       bool
	}{
		{"ноль без пределов", "0", "0", 0, false},
		{"минус копейка без пределов", "0", "0", -1, false},
		{"копейка без пределов", "0", "0", 1, true},
		{"ровно верхний предел", "10000", "500000", 500000, true},
		{"ровно нижний предел", "10000", "500000", 10000, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newPayEnv(t)
			for k, v := range map[string]string{"fake.min": tc.min, "fake.max": tc.max} {
				if err := e.cfg.Set(k, v); err != nil {
					t.Fatal(err)
				}
			}
			_, _, err := e.c.CreatePayment(context.Background(), e.user.ID, "fake", tc.amount)
			var lim *core.LimitError
			if tc.ok && err != nil || !tc.ok && !errors.As(err, &lim) {
				t.Fatalf("сумма %d: ждали ok=%v, получили %v", tc.amount, tc.ok, err)
			}
		})
	}
}

// Кассы с одинаковым порядком идут в порядке подключения, а не переставляются.
func TestGatewaysSameSortKeepOrder(t *testing.T) {
	e := newPayEnv(t)
	list := e.c.Gateways()
	if len(list) != 2 || list[0].Name != "fake" || list[1].Name != "manual" {
		t.Fatalf("кассы с равным порядком переставлены: %+v", list)
	}
}

// История отдаёт не больше запрошенного, а запрос больше сотни урезается до сотни.
func TestHistoryLimit(t *testing.T) {
	c, st, u := newCore(t)
	for i := range int64(101) {
		if err := moneyTx(st, core.Credit, topup(u.ID, 100, i+1)); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct{ limit, want int }{{1, 1}, {100, 100}, {1000, 100}, {0, 100}} {
		hist, err := c.History(context.Background(), u.ID, tc.limit)
		if err != nil {
			t.Fatal(err)
		}
		if len(hist) != tc.want {
			t.Errorf("предел %d: записей %d, ждали %d", tc.limit, len(hist), tc.want)
		}
	}
}

// Без владельца в окружении (OWNER_TG_ID пуст) никто не владелец, и вызов с нулевым Telegram ID тоже.
func TestNoOwnerZeroIDIsNotOwner(t *testing.T) {
	st := newStore(t)
	c := core.New(core.Deps{Store: st, Clock: coretest.NewClock(t0), Config: coretest.NewConfig(t)})
	u, err := c.Register(context.Background(), 1001, "ivan", "ru")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.AdminAdjust(context.Background(), core.AsActor(0), u.ID, 100, "тест"); !errors.Is(err, core.ErrForbidden) {
		t.Fatalf("нулевой ID без владельца: ждали ErrForbidden, получили %v", err)
	}
}

// Сверка не трогает платёж моложе минуты (вебхук ещё может прийти) и считает зачисленные: оплаченный один раз,
// повтор ничего не зачисляет.
func TestReconcileWaitsMinuteAndCounts(t *testing.T) {
	e := newPayEnv(t)
	ctx := context.Background()
	p, _, err := e.c.CreatePayment(ctx, e.user.ID, "fake", 30000)
	if err != nil {
		t.Fatal(err)
	}
	e.fake.Paid[p.ExternalID] = true
	for _, step := range []struct {
		wait    time.Duration
		want    int
		balance int64
	}{{30 * time.Second, 0, 0}, {time.Minute, 1, 30000}, {time.Minute, 0, 30000}} {
		e.clock.Add(step.wait)
		n, err := e.c.ReconcilePayments(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if n != step.want || e.balance(t) != step.balance {
			t.Fatalf("через %s: зачислено %d, баланс %d, ждали %d и %d", step.wait, n, e.balance(t), step.want, step.balance)
		}
	}
}

// Платёж без записанной суммы кассы не зачисляется даже вебхуком с нулём: сверять не с чем.
func TestCreditNoExtAmount(t *testing.T) {
	e := newPayEnv(t)
	var id int64
	if err := e.st.Tx(context.Background(), func(tx core.Tx) error {
		var err error
		id, err = tx.CreatePayment(core.Payment{UserID: e.user.ID, Gateway: "fake", Amount: 5000, Status: core.PayPending,
			CreatedAt: e.clock.Now()})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	err := e.c.Credit(context.Background(), "fake", core.GatewayEvent{PaymentID: id, Status: core.PayPaid})
	if !errors.Is(err, core.ErrAmountMismatch) || e.balance(t) != 0 {
		t.Fatalf("ждали ErrAmountMismatch без денег, получили %v и баланс %d", err, e.balance(t))
	}
}

// Платёж истекает строго после pay.pending_hours: ровно на сроке он ещё ждёт. Срок 0 значит «не истекает».
func TestPendingExpiryEdge(t *testing.T) {
	cases := []struct {
		name  string
		hours string
		wait  time.Duration
		want  core.PayStatus
	}{
		{"ровно на сроке", "24", 24 * time.Hour, core.PayPending},
		{"секундой позже", "24", 24*time.Hour + time.Second, core.PayExpired},
		{"срок 0", "0", 48 * time.Hour, core.PayPending},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newPayEnv(t)
			if err := e.cfg.Set("pay.pending_hours", tc.hours); err != nil {
				t.Fatal(err)
			}
			p, _, err := e.c.CreatePayment(context.Background(), e.user.ID, "fake", 30000)
			if err != nil {
				t.Fatal(err)
			}
			e.clock.Add(tc.wait)
			if _, err := e.c.ReconcilePayments(context.Background()); err != nil {
				t.Fatal(err)
			}
			if got := e.st.Payment(p.ID).Status; got != tc.want {
				t.Fatalf("статус %s, ждали %s", got, tc.want)
			}
		})
	}
}

// Ручное подтверждение платежа пишет в журнал номер платежа и сумму и покупает выбор из корзины, как пополнение кассой.
func TestConfirmPaymentAuditAndCart(t *testing.T) {
	ctx := context.Background()
	e, c := manualEnv(t)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 15000})
	if err := c.RememberBuy(ctx, e.user.ID, tr.ID, 30, 15000); err != nil {
		t.Fatal(err)
	}
	p, _, err := c.CreatePayment(ctx, e.user.ID, "manual", 15000)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.ConfirmPayment(ctx, core.AsActor(owner), p.ID); err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, a := range e.st.Audit() {
		if a.Action == "payment.confirm" {
			found = a.Target == strconv.FormatInt(p.ID, 10) && a.Details["amount"] == "15000"
		}
	}
	if !found {
		t.Fatalf("в журнале нет подтверждения с номером и суммой: %+v", e.st.Audit())
	}
	if sub, err := c.Sub(ctx, e.user.ID); err != nil || sub.Status != core.SubActive || e.balance(t) != 0 {
		t.Fatalf("корзина после подтверждения не купила: %+v (%v), баланс %d", sub, err, e.balance(t))
	}
}
