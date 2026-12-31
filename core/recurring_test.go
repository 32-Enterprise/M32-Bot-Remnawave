package core_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/pay/gatewaytest"
	"github.com/32-Enterprise/worker/pay/manual"
)

const (
	month   = 30 * 24 * time.Hour
	price   = int64(25000)
	pmRef   = "pm-secret-ref-1"
	pmOther = "pm-secret-ref-2"
)

type recEnv struct {
	*env
	gw   *gatewaytest.FakeRecurrer
	plan core.Tariff
}

// newRecEnv собирает ядро с фейковой кассой автоплатежа, включённым автоплатежом и тарифом «Месяц» за 250 ₽.
func newRecEnv(t *testing.T) *recEnv {
	t.Helper()
	e := newEnv(t)
	gw := gatewaytest.NewFakeRecurrer("s")
	for k, v := range map[string]string{"fake.enabled": "true", "manual.enabled": "true", "manual.details": "x",
		"recurring.enabled": "true", "legal.offer_url": ""} {
		if err := e.cfg.Set(k, v); err != nil {
			t.Fatal(err)
		}
	}
	e.c = core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner,
		Gateways: []core.Gateway{gw, manual.New(e.cfg)}, Methods: e.cfg})
	return &recEnv{env: e, gw: gw, plan: e.tariff(t, "Месяц", core.Period{Days: 30, Price: price})}
}

func (e *recEnv) req(agree bool) core.ConsentRequest {
	return core.ConsentRequest{TariffID: e.plan.ID, Days: 30, Agree: agree, Amount: price}
}

// paid проводит платёж как вебхук кассы: оплата подтверждена, способ сохранён (method пустой: не сохранён).
func (e *recEnv) paid(t *testing.T, p core.Payment, method string) {
	t.Helper()
	ctx := context.Background()
	saved := e.st.Payment(p.ID)
	err := e.c.Credit(ctx, "fake", core.GatewayEvent{PaymentID: p.ID, ExternalID: saved.ExternalID, ExtAmount: saved.ExtAmount,
		Status: core.PayPaid, Method: method})
	if err != nil {
		t.Fatal(err)
	}
}

// subscribe оплачивает «Месяц» с согласием и покупает его: у абонента подписка и живое согласие.
func (e *recEnv) subscribe(t *testing.T, method string) {
	t.Helper()
	ctx := context.Background()
	p, _, err := e.c.CreateSavingPayment(ctx, e.user.ID, "fake", price, "", e.req(true))
	if err != nil {
		t.Fatal(err)
	}
	e.paid(t, p, method)
	if _, err := e.c.Buy(ctx, e.user.ID, e.plan.ID, 30); err != nil {
		t.Fatal(err)
	}
	e.process(t)
}

func (e *recEnv) sub(t *testing.T) core.Subscription {
	t.Helper()
	s, err := e.c.Sub(context.Background(), e.user.ID)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func (e *recEnv) consent(t *testing.T) core.Consent {
	t.Helper()
	cs, err := e.c.LiveConsent(context.Background(), e.user.ID)
	if err != nil {
		t.Fatal(err)
	}
	return cs
}

// charge прогоняет задачу списаний и очередь уведомлений.
func (e *recEnv) charge(t *testing.T) int {
	t.Helper()
	n, err := e.c.ChargeDue(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	e.process(t)
	return n
}

// confirmCharge это вебхук кассы о последнем списании.
func (e *recEnv) confirmCharge(t *testing.T) core.Payment {
	t.Helper()
	list := e.gw.Charges()
	if len(list) == 0 {
		t.Fatal("касса не получила списания")
	}
	last := list[len(list)-1]
	p := e.st.Payment(last.PaymentID)
	e.paid(t, p, "")
	return p
}

func (e *recEnv) sent(key string) int {
	n := 0
	for _, m := range e.notes.ToUsers {
		if m.Key == key {
			n++
		}
	}
	return n
}

// beforeEnd двигает часы на h часов до окончания подписки.
func (e *recEnv) beforeEnd(t *testing.T, h int) {
	t.Helper()
	target := e.sub(t).ExpiresAt.Add(-time.Duration(h) * time.Hour)
	e.clock.Add(target.Sub(e.clock.Now()))
}

func TestConsentNeedsTick(t *testing.T) {
	e := newRecEnv(t)
	ctx := context.Background()
	if _, _, err := e.c.CreateSavingPayment(ctx, e.user.ID, "fake", price, "", e.req(false)); !errors.Is(err, core.ErrConsentRequired) {
		t.Fatalf("без галки: %v", err)
	}
	if _, _, err := e.c.CreateSavingPayment(ctx, e.user.ID, "manual", price, "", e.req(true)); !errors.Is(err, core.ErrNotRecurring) {
		t.Fatalf("касса без автоплатежа: %v", err)
	}
	if err := e.cfg.Set("recurring.enabled", "false"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := e.c.CreateSavingPayment(ctx, e.user.ID, "fake", price, "", e.req(true)); !errors.Is(err, core.ErrRecurringOff) {
		t.Fatalf("автоплатёж выключен: %v", err)
	}
}

func TestConsentOnlyAfterPayment(t *testing.T) {
	e := newRecEnv(t)
	ctx := context.Background()
	p, _, err := e.c.CreateSavingPayment(ctx, e.user.ID, "fake", price, "", e.req(true))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.LiveConsent(ctx, e.user.ID); !errors.Is(err, core.ErrNoConsent) {
		t.Fatalf("согласие появилось до оплаты: %v", err)
	}
	e.paid(t, p, pmRef)
	cs := e.consent(t)
	if cs.Status != core.ConsentActive || cs.Amount != price || cs.Days != 30 || cs.TariffID != e.plan.ID || cs.Gateway != "fake" {
		t.Fatalf("согласие не то: %+v", cs)
	}
	if !strings.Contains(cs.Terms, "Месяц") || !strings.Contains(cs.Terms, "250") || !strings.Contains(cs.Terms, "30") {
		t.Fatalf("в журнале нет условий: %q", cs.Terms)
	}
	if cs.MethodEnc == "" || strings.Contains(cs.MethodEnc, pmRef) {
		t.Fatal("способ оплаты хранится открытым или не хранится")
	}
	e.process(t)
	if e.sent("notify.recurring_on") != 1 {
		t.Fatal("абонент не узнал о подключении")
	}
}

func TestConsentNotSavedByGateway(t *testing.T) {
	e := newRecEnv(t)
	p, _, err := e.c.CreateSavingPayment(context.Background(), e.user.ID, "fake", price, "", e.req(true))
	if err != nil {
		t.Fatal(err)
	}
	e.paid(t, p, "")
	if _, err := e.c.LiveConsent(context.Background(), e.user.ID); !errors.Is(err, core.ErrNoConsent) {
		t.Fatal("согласие создано без способа оплаты")
	}
	if e.balance(t) != price {
		t.Fatal("деньги должны остаться на балансе")
	}
	// Способ может прийти позже: предложение живёт сутки, потом абонент узнаёт, что автоплатёж не подключился.
	e.process(t)
	if e.sent("notify.recurring_not_saved") != 0 {
		t.Fatal("сообщили раньше срока")
	}
	e.clock.Add(25 * time.Hour)
	e.charge(t)
	if e.sent("notify.recurring_not_saved") != 1 {
		t.Fatal("абонент не узнал, что способ не сохранён")
	}
}

func TestConsentReplacedByNewPayment(t *testing.T) {
	e := newRecEnv(t)
	e.subscribe(t, pmRef)
	first := e.consent(t)
	p, _, err := e.c.CreateSavingPayment(context.Background(), e.user.ID, "fake", price, "", e.req(true))
	if err != nil {
		t.Fatal(err)
	}
	e.paid(t, p, pmOther)
	if cur := e.consent(t); cur.ID == first.ID {
		t.Fatal("новое согласие не заменило старое")
	}
	e.charge(t) // отзыв старого способа у кассы идёт фоновой задачей
	if got := e.gw.Revoked(); len(got) != 1 || got[0] != pmRef {
		t.Fatalf("у кассы отозван не старый способ: %v", got)
	}
}

func TestChargeBeforeEndAndRenew(t *testing.T) {
	e := newRecEnv(t)
	e.subscribe(t, pmRef)
	end := e.sub(t).ExpiresAt
	e.beforeEnd(t, 49)
	if n := e.charge(t); n != 0 {
		t.Fatal("списали раньше окна")
	}
	e.beforeEnd(t, 47)
	if n := e.charge(t); n != 1 {
		t.Fatalf("списаний %d, ждали 1", n)
	}
	if n := e.charge(t); n != 0 {
		t.Fatal("второй прогон списал повторно")
	}
	ch := e.gw.Charges()
	if len(ch) != 1 || ch[0].Method != pmRef || ch[0].Amount != price || !strings.HasPrefix(ch[0].Key, "recurring:") {
		t.Fatalf("списание не то: %+v", ch)
	}
	if !e.sub(t).ExpiresAt.Equal(end) {
		t.Fatal("подписка продлена до подтверждения кассы")
	}
	e.confirmCharge(t)
	if got := e.sub(t).ExpiresAt; !got.Equal(end.Add(month)) {
		t.Fatalf("срок после списания %v, ждали %v", got, end.Add(month))
	}
	e.process(t)
	if e.sent("notify.recurring_ok") != 1 {
		t.Fatal("абонент не узнал о списании")
	}
	if b := e.balance(t); b != 0 {
		t.Fatalf("баланс %d: деньги списания должны уйти на продление", b)
	}
	e.confirmCharge(t) // повтор вебхука
	if got := e.sub(t).ExpiresAt; !got.Equal(end.Add(month)) {
		t.Fatalf("повтор вебхука продлил второй раз: %v", got)
	}
}

func TestChargeAmountMismatchDoesNotRenew(t *testing.T) {
	e := newRecEnv(t)
	e.subscribe(t, pmRef)
	end := e.sub(t).ExpiresAt
	e.beforeEnd(t, 40)
	e.charge(t)
	p := e.st.Payment(e.gw.Charges()[0].PaymentID)
	err := e.c.Credit(context.Background(), "fake", core.GatewayEvent{PaymentID: p.ID, ExternalID: p.ExternalID,
		ExtAmount: p.ExtAmount - 1, Status: core.PayPaid})
	if !errors.Is(err, core.ErrAmountMismatch) || !e.sub(t).ExpiresAt.Equal(end) {
		t.Fatalf("неверная сумма: %v", err)
	}
}

func TestChargeDeclinedTwicePauses(t *testing.T) {
	e := newRecEnv(t)
	e.subscribe(t, pmRef)
	e.gw.Decline[pmRef] = true
	e.beforeEnd(t, 47)
	e.charge(t)
	if cs := e.consent(t); cs.Status != core.ConsentActive || cs.Fails != 1 {
		t.Fatalf("после первого отказа: %+v", cs)
	}
	if e.sent("notify.recurring_retry") != 1 {
		t.Fatal("нет сообщения о повторе")
	}
	e.clock.Add(23 * time.Hour)
	if n := e.charge(t); n != 0 {
		t.Fatal("повтор раньше чем через сутки")
	}
	e.clock.Add(2 * time.Hour)
	e.charge(t)
	cs := e.consent(t)
	if cs.Status != core.ConsentPaused || cs.Why != core.PauseFails {
		t.Fatalf("после второго отказа: %+v", cs)
	}
	if e.sent("notify.recurring_paused_fails") != 1 {
		t.Fatal("нет сообщения о приостановке")
	}
	e.clock.Add(time.Hour)
	if n := e.charge(t); n != 0 || len(e.gw.Charges()) != 0 {
		t.Fatal("приостановленное согласие списывает")
	}
}

func TestChargeKassaDownKeepsAttemptThenFails(t *testing.T) {
	e := newRecEnv(t)
	e.subscribe(t, pmRef)
	e.gw.Down = true
	e.beforeEnd(t, 47)
	e.charge(t)
	if cs := e.consent(t); cs.Fails != 0 {
		t.Fatal("недоступность кассы засчитана отказом сразу")
	}
	e.gw.Down = false
	if n := e.charge(t); n != 0 {
		t.Fatal("ждущая попытка списала повторно")
	}
	e.clock.Add(3 * time.Hour)
	e.charge(t)
	if cs := e.consent(t); cs.Fails != 1 {
		t.Fatalf("зависшая попытка не закрыта: %+v", cs)
	}
}

func TestPriceChangePausesConsent(t *testing.T) {
	e := newRecEnv(t)
	e.subscribe(t, pmRef)
	if _, err := e.c.SaveTariff(context.Background(), core.AsActor(owner), core.Tariff{ID: e.plan.ID, Name: "Месяц", Active: true,
		Periods: []core.Period{{Days: 30, Price: 30000}}, Squads: []string{"a", "b"}, Version: tariffVersion(t, e.c, e.plan.ID)}); err != nil {
		t.Fatal(err)
	}
	e.beforeEnd(t, 40)
	if n := e.charge(t); n != 0 || len(e.gw.Charges()) != 0 {
		t.Fatal("списали по старой цене")
	}
	if cs := e.consent(t); cs.Status != core.ConsentPaused || cs.Why != core.PausePrice {
		t.Fatalf("согласие не приостановлено: %+v", cs)
	}
	if e.sent("notify.recurring_paused_price") != 1 {
		t.Fatal("абонент не получил просьбу подтвердить сумму")
	}
	cs, err := e.c.ConfirmConsent(context.Background(), e.user.ID, e.plan.ID, 30000)
	if err != nil || cs.Amount != 30000 || cs.Status != core.ConsentActive {
		t.Fatalf("подтверждение: %+v (%v)", cs, err)
	}
	e.charge(t)
	if ch := e.gw.Charges(); len(ch) != 1 || ch[0].Amount != 30000 {
		t.Fatalf("после подтверждения списание не на новую сумму: %+v", ch)
	}
	if len(e.gw.Revoked()) != 0 {
		t.Fatal("способ отозван у кассы при подтверждении: он перешёл к новому согласию")
	}
}

func TestTariffChangePausesConsent(t *testing.T) {
	e := newRecEnv(t)
	e.subscribe(t, pmRef)
	other := e.tariff(t, "Годовой", core.Period{Days: 30, Price: 40000})
	e.topup(t, 40000)
	if _, err := e.c.Buy(context.Background(), e.user.ID, other.ID, 30); err != nil { // встаёт сменой на следующий период
		t.Fatal(err)
	}
	e.beforeEnd(t, 40)
	if n := e.charge(t); n != 0 {
		t.Fatal("списали по согласию на прежний тариф")
	}
	if cs := e.consent(t); cs.Status != core.ConsentPaused || cs.Why != core.PauseTariff {
		t.Fatalf("согласие не приостановлено: %+v", cs)
	}
}

// Согласие на «Месяц», подписка кончилась, абонент купил «Про», и он включился сразу: согласие встаёт на паузу,
// а сообщение называет тариф, на который был автоплатёж, а не новый.
func TestPausedTariffNamesOldTariff(t *testing.T) {
	e := newRecEnv(t)
	ctx := context.Background()
	e.subscribe(t, pmRef)
	e.clock.Add(31 * 24 * time.Hour)
	if _, err := e.c.ExpireDue(ctx); err != nil {
		t.Fatal(err)
	}
	pro := e.tariff(t, "Про", core.Period{Days: 30, Price: 40000})
	e.topup(t, 40000)
	if _, err := e.c.Buy(ctx, e.user.ID, pro.ID, 30); err != nil {
		t.Fatal(err)
	}
	e.charge(t)
	if cs := e.consent(t); cs.Status != core.ConsentPaused || cs.Why != core.PauseTariff {
		t.Fatalf("согласие не приостановлено: %+v", cs)
	}
	if got := e.lastNote("notify.recurring_paused_tariff")["tariff"]; got != "Месяц" {
		t.Fatalf("сообщение о паузе называет тариф %q, а автоплатёж был на «Месяц»", got)
	}
}

func TestAutopayBeforeBalance(t *testing.T) {
	e := newRecEnv(t)
	e.subscribe(t, pmRef)
	ctx := context.Background()
	if err := e.c.SetAutoRenew(ctx, e.user.ID, true); err != nil {
		t.Fatal(err)
	}
	if err := e.cfg.Set("autorenew.days_before", "3"); err != nil {
		t.Fatal(err)
	}
	e.topup(t, 100000)
	end := e.sub(t).ExpiresAt
	e.beforeEnd(t, 47)
	if n, _ := e.c.AutoRenewDue(ctx); n != 0 {
		t.Fatal("с баланса продлили, хотя есть автоплатёж")
	}
	// Согласие приостановлено: продление идёт с баланса, как обычно.
	cs := e.consent(t)
	e.gw.Decline[pmRef] = true
	e.charge(t)
	e.clock.Add(25 * time.Hour)
	e.charge(t)
	if e.consent(t).Status != core.ConsentPaused {
		t.Fatalf("согласие должно быть приостановлено: %+v", cs)
	}
	if n, _ := e.c.AutoRenewDue(ctx); n != 1 || !e.sub(t).ExpiresAt.Equal(end.Add(month)) {
		t.Fatal("после приостановки продление с баланса не сработало")
	}
}

func TestNoDoubleRenewalRace(t *testing.T) {
	e := newRecEnv(t)
	e.subscribe(t, pmRef)
	ctx := context.Background()
	if err := e.c.SetAutoRenew(ctx, e.user.ID, true); err != nil {
		t.Fatal(err)
	}
	if err := e.cfg.Set("autorenew.days_before", "3"); err != nil {
		t.Fatal(err)
	}
	e.topup(t, 100000)
	end := e.sub(t).ExpiresAt
	e.beforeEnd(t, 40)
	e.charge(t)
	p := e.st.Payment(e.gw.Charges()[0].PaymentID)
	// Пока списание в пути, абонент продлевает сам с баланса.
	if _, err := e.c.Buy(ctx, e.user.ID, e.plan.ID, 30); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			_ = e.c.Credit(ctx, "fake", core.GatewayEvent{PaymentID: p.ID, ExternalID: p.ExternalID, ExtAmount: p.ExtAmount, Status: core.PayPaid})
		})
		wg.Go(func() { _, _ = e.c.AutoRenewDue(ctx) })
	}
	wg.Wait()
	if got := e.sub(t).ExpiresAt; !got.Equal(end.Add(month)) {
		t.Fatalf("подписка продлена не один раз: до %v, ждали %v", got, end.Add(month))
	}
	if e.balance(t) < price {
		t.Fatalf("деньги списания должны остаться на балансе, баланс %d", e.balance(t))
	}
}

func TestDisableRevokesAtGateway(t *testing.T) {
	e := newRecEnv(t)
	e.subscribe(t, pmRef)
	ctx := context.Background()
	if err := e.c.DisableRecurring(ctx, e.user.ID); err != nil {
		t.Fatal(err)
	}
	if got := e.gw.Revoked(); len(got) != 1 || got[0] != pmRef {
		t.Fatalf("касса не получила отзыв: %v", got)
	}
	if _, err := e.c.LiveConsent(ctx, e.user.ID); !errors.Is(err, core.ErrNoConsent) {
		t.Fatal("согласие живо после отключения")
	}
	e.beforeEnd(t, 40)
	if n := e.charge(t); n != 0 || len(e.gw.Charges()) != 0 {
		t.Fatal("списание после отключения")
	}
	if err := e.c.DisableRecurring(ctx, e.user.ID); !errors.Is(err, core.ErrNoConsent) {
		t.Fatalf("повторное отключение: %v", err)
	}
	list, _ := e.c.Consents(ctx, e.user.ID)
	if len(list) != 1 || list[0].MethodEnc != "" || list[0].Terms == "" {
		t.Fatalf("журнал согласий: %+v", list)
	}
}

func TestDisableWhenKassaDownRetries(t *testing.T) {
	e := newRecEnv(t)
	e.subscribe(t, pmRef)
	e.gw.RevokeOK = false
	if err := e.c.DisableRecurring(context.Background(), e.user.ID); err != nil {
		t.Fatalf("отключение зависит от кассы: %v", err)
	}
	if len(e.gw.Revoked()) != 0 {
		t.Fatal("касса недоступна, а отзыв прошёл")
	}
	e.gw.RevokeOK = true
	e.charge(t)
	if got := e.gw.Revoked(); len(got) != 1 || got[0] != pmRef {
		t.Fatalf("отзыв не доведён фоновой задачей: %v", got)
	}
	list, _ := e.c.Consents(context.Background(), e.user.ID)
	if list[0].MethodEnc != "" {
		t.Fatal("способ оплаты остался после отзыва")
	}
}
