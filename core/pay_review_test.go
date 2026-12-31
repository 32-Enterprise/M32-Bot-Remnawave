package core_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/pay/gatewaytest"
)

// wrongSumGateway это касса, которая на вопрос о платеже подтверждает оплату на got, а с down не отвечает.
type wrongSumGateway struct {
	gatewaytest.Fake
	got   int64
	down  bool
	asked int
}

func (g *wrongSumGateway) Status(_ context.Context, p core.Payment) (core.GatewayEvent, error) {
	g.asked++
	if g.down {
		return core.GatewayEvent{}, errors.New("касса недоступна")
	}
	return core.GatewayEvent{ExternalID: p.ExternalID, ExtAmount: g.got, Status: core.PayPaid}, nil
}

func newWrongSumEnv(t *testing.T, got int64) (*env, *wrongSumGateway) {
	t.Helper()
	e := newEnv(t)
	if err := e.cfg.Set("fake.enabled", "true"); err != nil {
		t.Fatal(err)
	}
	g := &wrongSumGateway{Fake: gatewaytest.Fake{Secret: "s"}, got: got}
	e.c = core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner,
		Gateways: []core.Gateway{g}})
	return e, g
}

// payNotes считает сообщения о платеже: тревоги админам о сумме, «на проверке» и «счёт истёк» абоненту.
func payNotes(t *testing.T, e *env) (alerts, review, expired int) {
	t.Helper()
	for _, a := range adminTasks(t, e) {
		if a.Key == "admin.amount_mismatch" || a.Key == "admin.amount_unconfirmed" {
			alerts++
		}
	}
	for _, task := range e.st.Tasks() {
		var n core.NotifyTask
		if task.Kind != core.KindNotifyUser || json.Unmarshal(task.Payload, &n) != nil {
			continue
		}
		switch n.Key {
		case "notify.pay_review":
			review++
		case "notify.pay_expired":
			expired++
		}
	}
	return alerts, review, expired
}

// Касса подтвердила оплату не на ту сумму: платёж уходит на проверку. Кассу о нём больше не спрашивают, он не истекает,
// деньги не зачисляются, админам и абоненту по одному сообщению, в «Платежах» у него свой статус.
func TestReconcilePaidWrongAmountToReview(t *testing.T) {
	ctx := context.Background()
	e, g := newWrongSumEnv(t, 9900)
	p, _, err := e.c.CreatePayment(ctx, e.user.ID, "fake", 10000)
	if err != nil {
		t.Fatal(err)
	}
	e.clock.Add(2 * time.Minute)
	if n, err := e.c.ReconcilePayments(ctx); err != nil || n != 0 || g.asked != 1 {
		t.Fatalf("первая сверка: зачислено %d, вопросов кассе %d (%v)", n, g.asked, err)
	}
	if st := e.st.Payment(p.ID).Status; st != core.PayReview {
		t.Fatalf("платёж %s, ждали %s", st, core.PayReview)
	}
	// Сутки прошли, касса сбоит: платёж остаётся на проверке.
	g.down = true
	e.clock.Add(25 * time.Hour)
	for range 3 {
		e.clock.Add(time.Minute)
		if _, err := e.c.ReconcilePayments(ctx); err != nil {
			t.Fatal(err)
		}
	}
	got, err := e.c.MyPayment(ctx, e.user.ID, p.ID)
	if err != nil || got.Status != core.PayReview || g.asked != 1 {
		t.Fatalf("проверка абонентом: %s, вопросов кассе %d (%v)", got.Status, g.asked, err)
	}
	if alerts, review, expired := payNotes(t, e); alerts != 1 || review != 1 || expired != 0 {
		t.Fatalf("тревог %d, «на проверке» %d, «истёк» %d; ждали 1, 1, 0", alerts, review, expired)
	}
	if b := e.balance(t); b != 0 {
		t.Fatalf("зачислено %d", b)
	}
	for _, tc := range []struct {
		status core.PayStatus
		want   int
	}{{core.PayReview, 1}, {core.PayPending, 0}, {core.PayFailed, 0}, {core.PayExpired, 0}, {"", 1}} {
		page, err := e.c.Payments(ctx, core.AsActor(owner), core.PaymentFilter{Status: tc.status}, 0)
		if err != nil || len(page.Items) != tc.want || page.Total.Count != tc.want {
			t.Fatalf("фильтр %q: строк %d, всего %d (%v), ждали %d", tc.status, len(page.Items), page.Total.Count, err, tc.want)
		}
		if tc.want == 1 && page.Items[0].Payment.Status != core.PayReview {
			t.Fatalf("фильтр %q: статус строки %s", tc.status, page.Items[0].Payment.Status)
		}
	}
	if w, err := e.st.PendingPays(ctx, e.clock.Now()); err != nil || w.Count != 0 {
		t.Fatalf("ждут ответа кассы: %+v (%v)", w, err)
	}
}

// Уведомление о другой сумме ставит на проверку и ждущий, и истёкший платёж, повтор уведомления второй раз не тревожит.
// Дальше платёж меняет только касса: верная сумма зачисляется один раз, возврат закрывает платёж без денег.
func TestReviewAfterHook(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name    string
		expired bool
		next    core.GatewayEvent
		want    core.PayStatus
		balance int64
	}{
		{"верная сумма", false, core.GatewayEvent{ExtAmount: 10000, Status: core.PayPaid}, core.PayPaid, 10000},
		{"верная сумма по истёкшему", true, core.GatewayEvent{ExtAmount: 10000, Status: core.PayPaid}, core.PayPaid, 10000},
		{"возврат", false, core.GatewayEvent{Status: core.PayRefunded}, core.PayRefunded, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newPayEnv(t)
			p, _, err := e.c.CreatePayment(ctx, e.user.ID, "fake", 10000)
			if err != nil {
				t.Fatal(err)
			}
			if tc.expired {
				e.clock.Add(25 * time.Hour)
				if _, err := e.c.ReconcilePayments(ctx); err != nil || e.st.Payment(p.ID).Status != core.PayExpired {
					t.Fatalf("платёж не истёк: %v", err)
				}
			}
			wrong := core.GatewayEvent{ExternalID: p.ExternalID, ExtAmount: 9900, Status: core.PayPaid}
			for range 2 {
				if err := e.c.Credit(ctx, "fake", wrong); !errors.Is(err, core.ErrAmountMismatch) {
					t.Fatalf("другая сумма: %v", err)
				}
			}
			if st := e.st.Payment(p.ID).Status; st != core.PayReview || e.balance(t) != 0 {
				t.Fatalf("после другой суммы: %s, баланс %d", st, e.balance(t))
			}
			if alerts, review, _ := payNotes(t, e.env); alerts != 1 || review != 1 {
				t.Fatalf("тревог %d, «на проверке» %d", alerts, review)
			}
			tc.next.ExternalID = p.ExternalID
			for range 2 {
				if err := e.c.Credit(ctx, "fake", tc.next); err != nil {
					t.Fatal(err)
				}
			}
			if st := e.st.Payment(p.ID).Status; st != tc.want || e.balance(t) != tc.balance {
				t.Fatalf("итог %s, баланс %d, ждали %s и %d", st, e.balance(t), tc.want, tc.balance)
			}
		})
	}
}

// Уведомление разошлось с API кассы (сумма -1): платёж ждёт, сверка спрашивает кассу и верит её сумме.
func TestUnconfirmedAmountAsksGateway(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name    string
		api     int64
		want    core.PayStatus
		balance int64
	}{
		{"у кассы сумма счёта", 10000, core.PayPaid, 10000},
		{"у кассы другая сумма", 9900, core.PayReview, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e, _ := newWrongSumEnv(t, tc.api)
			p, _, err := e.c.CreatePayment(ctx, e.user.ID, "fake", 10000)
			if err != nil {
				t.Fatal(err)
			}
			hook := core.GatewayEvent{ExternalID: p.ExternalID, ExtAmount: -1, Status: core.PayPaid}
			if err := e.c.Credit(ctx, "fake", hook); !errors.Is(err, core.ErrAmountMismatch) {
				t.Fatal(err)
			}
			if st := e.st.Payment(p.ID).Status; st != core.PayPending {
				t.Fatalf("после уведомления без суммы: %s", st)
			}
			e.clock.Add(2 * time.Minute)
			if _, err := e.c.ReconcilePayments(ctx); err != nil {
				t.Fatal(err)
			}
			if st, b := e.st.Payment(p.ID).Status, e.balance(t); st != tc.want || b != tc.balance {
				t.Fatalf("после сверки: %s, баланс %d", st, b)
			}
			if alerts, _, _ := payNotes(t, e); alerts != 1 {
				t.Fatalf("тревог %d, ждали одну", alerts)
			}
		})
	}
}

// Автоплатёж списан не на ту сумму: деньги у кассы уже взяты, поэтому второго списания в этом сроке нет, отказом
// оно не считается, а платёж ждёт проверки.
func TestRecurringWrongAmountNoSecondCharge(t *testing.T) {
	e := newTrialEnv(t, "paid")
	p, _, err := e.c.CreateSavingPayment(context.Background(), e.user.ID, "fake", trialPrice, "",
		core.ConsentRequest{TariffID: e.plan.ID, Days: 30, Agree: true, Amount: price, Trial: true})
	if err != nil {
		t.Fatal(err)
	}
	e.paid(t, p, pmRef)
	if _, err := e.buyTrial(t, "trial-key-00000417"); err != nil {
		t.Fatal(err)
	}
	e.gw.LoseResponse = true
	e.beforeEnd(t, 30)
	e.charge(t)
	ch := e.gw.Charges()
	if len(ch) != 1 {
		t.Fatalf("списаний %d", len(ch))
	}
	got := e.st.Payment(ch[0].PaymentID)
	wrong := core.GatewayEvent{PaymentID: got.ID, ExternalID: got.ExternalID, ExtAmount: price - 100, Status: core.PayPaid}
	if err := e.c.Credit(context.Background(), "fake", wrong); !errors.Is(err, core.ErrAmountMismatch) {
		t.Fatal(err)
	}
	for range 3 {
		e.clock.Add(9 * time.Hour)
		e.charge(t)
	}
	if n := len(e.gw.Charges()); n != 1 || e.sent("notify.recurring_retry") != 0 || e.sent("notify.recurring_paused_fails") != 0 {
		t.Fatalf("списаний %d, о повторе %d, о паузе %d", n, e.sent("notify.recurring_retry"), e.sent("notify.recurring_paused_fails"))
	}
	if st := e.st.Payment(got.ID).Status; st != core.PayReview {
		t.Fatalf("платёж списания %s", st)
	}
	if cs := e.consent(t); cs.Status != core.ConsentActive || cs.Fails != 0 {
		t.Fatalf("согласие: %+v", cs)
	}
}

// Первое списание подписки кассы пришло не на ту сумму: платёж на проверке, а подписка у кассы осталась. Через сутки
// ядро отменяет её, как у истёкшего платежа, иначе касса списывала бы дальше.
func TestReviewedFirstChargeCancelsSubscription(t *testing.T) {
	e := newSubEnv(t)
	p, sub := e.firstSub(t)
	if err := e.hookCharge(sub, "charge-1", price-100); !errors.Is(err, core.ErrAmountMismatch) {
		t.Fatal(err)
	}
	if st := e.st.Payment(p.ID).Status; st != core.PayReview {
		t.Fatalf("платёж %s", st)
	}
	e.clock.Add(25 * time.Hour)
	e.charge(t)
	if got := e.sg.Revoked(); len(got) != 1 || got[0] != sub {
		t.Fatalf("отмена у кассы: %v, ждали %q", got, sub)
	}
}
