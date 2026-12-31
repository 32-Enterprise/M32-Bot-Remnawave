package core_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/pay/gatewaytest"
)

const subRef = "sub-ref-777"

type subEnv struct {
	*recEnv
	sg *gatewaytest.FakeSubscriber
}

// newSubEnv это ядро с кассой, у которой автоплатёж ведёт сама касса.
func newSubEnv(t *testing.T) *subEnv {
	t.Helper()
	e := newRecEnv(t)
	sg := gatewaytest.NewFakeSubscriber("s")
	e.c = core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner,
		Gateways: []core.Gateway{sg}, Methods: e.cfg})
	return &subEnv{recEnv: e, sg: sg}
}

// subscribe оформляет подписку кассы: оплата первого периода уведомлением с номером подписки и покупка тарифа.
func (e *subEnv) subscribe(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	p, _, err := e.c.CreateSavingPayment(ctx, e.user.ID, "fake", price, "", e.req(true))
	if err != nil {
		t.Fatal(err)
	}
	saved := e.st.Payment(p.ID)
	if err := e.c.Credit(ctx, "fake", core.GatewayEvent{PaymentID: p.ID, ExternalID: saved.ExternalID, ExtAmount: price,
		Status: core.PayPaid, Method: subRef, Subscription: subRef}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.Buy(ctx, e.user.ID, e.plan.ID, 30); err != nil {
		t.Fatal(err)
	}
	e.process(t)
}

// renewal это уведомление кассы о списании очередного периода.
func (e *subEnv) renewal(chargeID string, amount int64) error {
	return e.c.Credit(context.Background(), "fake", core.GatewayEvent{ExternalID: chargeID, ExtAmount: amount,
		Status: core.PayPaid, Method: subRef, Subscription: subRef})
}

func TestSubscriptionCreatedAndRenewed(t *testing.T) {
	e := newSubEnv(t)
	e.subscribe(t)
	if got := e.sg.Created(); len(got) != 1 || got[0] != 30 {
		t.Fatalf("подписка у кассы: %v", got)
	}
	cs := e.consent(t)
	if !cs.Scheduled || cs.RefHash == "" || cs.RefHash == subRef {
		t.Fatalf("согласие подписки кассы: %+v", cs)
	}
	e.beforeEnd(t, 40)
	if n := e.charge(t); n != 0 {
		t.Fatal("ядро само списывает по подписке, которую ведёт касса")
	}
	end := e.sub(t).ExpiresAt
	e.clock.Add(end.Sub(e.clock.Now()))
	if err := e.renewal("charge-2", price); err != nil {
		t.Fatal(err)
	}
	if got := e.sub(t).ExpiresAt; !got.Equal(end.Add(month)) {
		t.Fatalf("срок после списания %v", got)
	}
	e.process(t)
	if e.sent("notify.recurring_ok") != 1 || e.balance(t) != 0 {
		t.Fatalf("уведомление %d, баланс %d", e.sent("notify.recurring_ok"), e.balance(t))
	}
	if err := e.renewal("charge-2", price); err != nil { // повтор уведомления
		t.Fatal(err)
	}
	if got := e.sub(t).ExpiresAt; !got.Equal(end.Add(month)) {
		t.Fatalf("повтор уведомления продлил второй раз: %v", got)
	}
}

func TestSubscriptionWrongAmountAndUnknown(t *testing.T) {
	e := newSubEnv(t)
	e.subscribe(t)
	end := e.sub(t).ExpiresAt
	if err := e.renewal("charge-3", price-1); !errors.Is(err, core.ErrAmountMismatch) {
		t.Fatalf("неверная сумма: %v", err)
	}
	if !e.sub(t).ExpiresAt.Equal(end) || e.balance(t) != 0 {
		t.Fatal("списание на другую сумму зачислено")
	}
	err := e.c.Credit(context.Background(), "fake", core.GatewayEvent{ExternalID: "charge-4", ExtAmount: price,
		Status: core.PayPaid, Subscription: "чужая-подписка"})
	if !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("чужая подписка: %v", err)
	}
}

// Цена выросла: подписка у кассы отменяется, абонента просят оформить заново.
func TestSubscriptionCancelledOnPriceChange(t *testing.T) {
	e := newSubEnv(t)
	e.subscribe(t)
	if _, err := e.c.SaveTariff(context.Background(), core.AsActor(owner), core.Tariff{ID: e.plan.ID, Name: "Месяц", Active: true,
		Periods: []core.Period{{Days: 30, Price: 30000}}, Squads: []string{"a", "b"}, Version: tariffVersion(t, e.c, e.plan.ID)}); err != nil {
		t.Fatal(err)
	}
	e.beforeEnd(t, 40)
	e.charge(t)
	if got := e.sg.Revoked(); len(got) != 1 || got[0] != subRef {
		t.Fatalf("подписка у кассы не отменена: %v", got)
	}
	if e.sent("notify.recurring_resubscribe") != 1 {
		t.Fatal("абонент не получил просьбу оформить заново")
	}
	if _, err := e.c.LiveConsent(context.Background(), e.user.ID); !errors.Is(err, core.ErrNoConsent) {
		t.Fatal("согласие живо после отмены подписки")
	}
	// Списание, которое касса успела провести: деньги на балансе, подписка не продлена, админы знают.
	end := e.sub(t).ExpiresAt
	if err := e.renewal("charge-5", price); err != nil {
		t.Fatal(err)
	}
	if !e.sub(t).ExpiresAt.Equal(end) || e.balance(t) != price {
		t.Fatalf("после отмены: срок %v, баланс %d", e.sub(t).ExpiresAt, e.balance(t))
	}
}

func TestSubscriptionRenewalFailsKeepsMoney(t *testing.T) {
	e := newSubEnv(t)
	e.subscribe(t)
	if _, err := e.c.SaveTariff(context.Background(), core.AsActor(owner), core.Tariff{ID: e.plan.ID, Name: "Месяц", Active: false,
		Periods: []core.Period{{Days: 30, Price: price}}, Squads: []string{"a", "b"}, Version: tariffVersion(t, e.c, e.plan.ID)}); err != nil {
		t.Fatal(err)
	}
	// Тариф скрыт, но у абонента он уже есть: продление идёт. Отключаем тариф полностью другим способом: бан.
	if err := e.c.Ban(context.Background(), core.AsActor(owner), e.user.ID, "тест"); err != nil {
		t.Fatal(err)
	}
	end := e.sub(t).ExpiresAt
	if got := e.sg.Revoked(); len(got) != 1 {
		t.Fatalf("бан не отменил подписку у кассы: %v", got)
	}
	if err := e.renewal("charge-6", price); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	if !e.sub(t).ExpiresAt.Equal(end) || e.balance(t) != price {
		t.Fatalf("забаненному продлили: срок %v, баланс %d", e.sub(t).ExpiresAt, e.balance(t))
	}
}

// Сбой базы при продлении после зачисления: согласие и подписка у кассы остаются, касса получает ошибку и присылает
// уведомление снова, повтор продлевает подписку один раз.
func TestSubscriptionRenewalStoreFailureRetried(t *testing.T) {
	f := &fault{}
	faults.Store(t, f)
	t.Cleanup(func() { faults.Delete(t) })
	e := newSubEnv(t)
	e.subscribe(t)
	end := e.sub(t).ExpiresAt
	e.clock.Add(end.Sub(e.clock.Now()))
	f.armName("Tx.SaveSub", 0)
	if err := e.renewal("charge-2", price); !errors.Is(err, errFault) {
		t.Fatalf("сбой продления не дошёл до кассы: %v", err)
	}
	f.arm(0)
	if e.balance(t) != price || !e.sub(t).ExpiresAt.Equal(end) {
		t.Fatalf("после сбоя: баланс %d, срок %v", e.balance(t), e.sub(t).ExpiresAt)
	}
	if _, err := e.c.LiveConsent(context.Background(), e.user.ID); err != nil || len(e.sg.Revoked()) != 0 {
		t.Fatalf("сбой базы отключил автоплатёж: согласие %v, отмен у кассы %d", err, len(e.sg.Revoked()))
	}
	for range 2 { // повтор доводит продление, следующий ничего не меняет
		if err := e.renewal("charge-2", price); err != nil {
			t.Fatal(err)
		}
	}
	e.process(t)
	if got := e.sub(t).ExpiresAt; !got.Equal(end.Add(month)) || e.balance(t) != 0 {
		t.Fatalf("после повтора: срок %v, баланс %d", got, e.balance(t))
	}
	if e.sent("notify.recurring_ok") != 1 || e.sent("notify.recurring_failed") != 0 {
		t.Fatalf("уведомления: продлено %d, не продлено %d", e.sent("notify.recurring_ok"), e.sent("notify.recurring_failed"))
	}
}

// Цена выросла, а касса списала старую сумму раньше, чем ядро отменило подписку: продлить нельзя (не хватает денег),
// деньги на балансе, согласие отозвано, подписка у кассы отменена, абонент и админы знают.
func TestSubscriptionRenewalRefusedRevokes(t *testing.T) {
	e := newSubEnv(t)
	e.subscribe(t)
	if _, err := e.c.SaveTariff(context.Background(), core.AsActor(owner), core.Tariff{ID: e.plan.ID, Name: "Месяц", Active: true,
		Periods: []core.Period{{Days: 30, Price: 30000}}, Squads: []string{"a", "b"}, Version: tariffVersion(t, e.c, e.plan.ID)}); err != nil {
		t.Fatal(err)
	}
	end := e.sub(t).ExpiresAt
	e.clock.Add(end.Sub(e.clock.Now()))
	if err := e.renewal("charge-2", price); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	if !e.sub(t).ExpiresAt.Equal(end) || e.balance(t) != price {
		t.Fatalf("срок %v, баланс %d", e.sub(t).ExpiresAt, e.balance(t))
	}
	if _, err := e.c.LiveConsent(context.Background(), e.user.ID); !errors.Is(err, core.ErrNoConsent) {
		t.Fatalf("согласие после отказа продления: %v", err)
	}
	if got := e.sg.Revoked(); len(got) != 1 || got[0] != subRef {
		t.Fatalf("подписка у кассы не отменена: %v", got)
	}
	if e.sent("notify.recurring_failed") != 1 || len(e.adminSent("admin.sub_failed")) != 1 {
		t.Fatalf("сообщения: абоненту %d, админам %d", e.sent("notify.recurring_failed"), len(e.adminSent("admin.sub_failed")))
	}
}

// Абонент оформил вторую подписку, а касса прислала списание по первой: деньги на балансе, отменяется только
// первая подписка, новое согласие и его подписка остаются.
func TestSubscriptionLateChargeOldConsent(t *testing.T) {
	e := newSubEnv(t)
	e.subscribe(t)
	old := e.consent(t)
	_, sub2 := e.firstSub(t)
	if err := e.hookCharge(sub2, "c-2", price); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	cur := e.consent(t)
	if cur.ID == old.ID {
		t.Fatal("вторая подписка не создала нового согласия")
	}
	balance := e.balance(t)
	if err := e.renewal("c-old", price); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	if got := e.consent(t); got.ID != cur.ID || got.Status != core.ConsentActive {
		t.Fatalf("после списания по первой подписке живое согласие %d (%s), ждали %d", got.ID, got.Status, cur.ID)
	}
	revoked := e.sg.Revoked()
	if slices.Contains(revoked, sub2) || !slices.Contains(revoked, subRef) {
		t.Fatalf("отменены у кассы %d подписок, новая среди них: %v, первая: %v", len(revoked),
			slices.Contains(revoked, sub2), slices.Contains(revoked, subRef))
	}
	if got := e.balance(t); got != balance+price {
		t.Fatalf("баланс %d, ждали %d", got, balance+price)
	}
}

func TestSubscriptionDisableCancelsAtGateway(t *testing.T) {
	e := newSubEnv(t)
	e.subscribe(t)
	if err := e.c.DisableRecurring(context.Background(), e.user.ID); err != nil {
		t.Fatal(err)
	}
	if got := e.sg.Revoked(); len(got) != 1 || got[0] != subRef {
		t.Fatalf("отмена у кассы: %v", got)
	}
}

// Списание подписки кассы сразу идёт на продление, поэтому «Баланс пополнен» абоненту не приходит. О деньгах
// говорит одно сообщение: подписка продлена, срок уже оплачен самим абонентом, продлить нельзя или автоплатёж
// отключён. Повтор уведомления после сбоя базы продлевает подписку один раз.
func TestSubscriptionChargeMessages(t *testing.T) {
	cases := []struct {
		name    string
		prep    func(t *testing.T, e *subEnv)
		retry   bool // первое уведомление падает на сбое базы, касса присылает его снова
		want    string
		renewed bool
		balance int64 // на балансе после списания
	}{
		{name: "продлено", want: "notify.recurring_ok", renewed: true},
		{name: "повтор после сбоя базы", retry: true, want: "notify.recurring_ok", renewed: true},
		{name: "срок уже оплачен абонентом", prep: func(t *testing.T, e *subEnv) {
			e.clock.Add(time.Minute)
			if err := e.hookState(subRef, "past_due"); err != nil {
				t.Fatal(err)
			}
			e.topup(t, price)
			if _, err := e.c.Buy(context.Background(), e.user.ID, e.plan.ID, 30); err != nil {
				t.Fatal(err)
			}
			e.clock.Add(48 * time.Hour)
		}, want: "notify.recurring_sub_covered", balance: price},
		{name: "продлить нельзя", prep: func(t *testing.T, e *subEnv) {
			if _, err := e.c.SaveTariff(context.Background(), core.AsActor(owner), core.Tariff{ID: e.plan.ID, Name: "Месяц",
				Active: true, Periods: []core.Period{{Days: 30, Price: 30000}}, Squads: []string{"a", "b"}, Version: tariffVersion(t, e.c, e.plan.ID)}); err != nil {
				t.Fatal(err)
			}
		}, want: "notify.recurring_failed", balance: price},
		{name: "автоплатёж отключён", prep: func(t *testing.T, e *subEnv) {
			if err := e.c.DisableRecurring(context.Background(), e.user.ID); err != nil {
				t.Fatal(err)
			}
		}, want: "notify.recurring_sub_stray", balance: price},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := &fault{}
			faults.Store(t, f)
			t.Cleanup(func() { faults.Delete(t) })
			e := newSubEnv(t)
			e.subscribe(t)
			e.clock.Add(e.sub(t).ExpiresAt.Sub(e.clock.Now()))
			if tc.prep != nil {
				tc.prep(t, e)
			}
			e.process(t)
			e.notes.ToUsers = nil
			before := e.sub(t).ExpiresAt
			if tc.retry {
				f.armName("Tx.SaveSub", 0)
				if err := e.renewal("charge-2", price); !errors.Is(err, errFault) {
					t.Fatalf("сбой продления не дошёл до кассы: %v", err)
				}
				f.arm(0)
			}
			if err := e.renewal("charge-2", price); err != nil {
				t.Fatal(err)
			}
			e.process(t)
			if err := moneyOK(t, e.st); err != nil {
				t.Fatal(err)
			}
			var keys []string
			for _, n := range e.notes.ToUsers {
				keys = append(keys, n.Key)
			}
			if !slices.Equal(keys, []string{tc.want}) {
				t.Fatalf("сообщения после списания: %v, ждали %s", keys, tc.want)
			}
			want := before
			if tc.renewed {
				want = before.Add(month)
			}
			if got := e.sub(t).ExpiresAt; !got.Equal(want) || e.balance(t) != tc.balance {
				t.Fatalf("срок %v, ждали %v; баланс %d, ждали %d", got, want, e.balance(t), tc.balance)
			}
		})
	}
}
