package core_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// sealer шифрует способы ключом настроек, пока broken не включён: так ведёт себя испорченный ключ.
type sealer struct {
	core.MethodSealer
	broken bool
}

func (s *sealer) SealMethod(plain string) (string, error) {
	if s.broken {
		return "", errors.New("ключ шифрования испорчен")
	}
	return s.MethodSealer.SealMethod(plain)
}

// strayCheck сверяет итог списаний подписки, по которой нет живого согласия: деньги на балансе, автоплатёж
// не включён, подписка отменена у кассы, админы и абонент получили по сообщению на каждое списание.
func (e *subEnv) strayCheck(t *testing.T, sub string, balance int64, alerts, alertsRef, notices int) {
	t.Helper()
	if err := moneyOK(t, e.st); err != nil {
		t.Fatal(err)
	}
	if got := e.balance(t); got != balance {
		t.Fatalf("баланс %d, ждали %d", got, balance)
	}
	if _, err := e.c.LiveConsent(context.Background(), e.user.ID); !errors.Is(err, core.ErrNoConsent) {
		t.Fatalf("автоплатёж включён: %v", err)
	}
	if !slices.Contains(e.sg.Revoked(), sub) {
		t.Fatal("подписка не отменена у кассы")
	}
	if got, ref := len(e.adminSent("admin.sub_stray")), e.adminSent("admin.sub_stray_ref"); got != alerts || len(ref) != alertsRef {
		t.Fatalf("тревог админам %d и с номером подписки %d, ждали %d и %d", got, len(ref), alerts, alertsRef)
	}
	for _, a := range e.adminSent("admin.sub_stray_ref") {
		if a.Vars["ref"] != sub {
			t.Fatal("в тревоге без сохранённого номера нет номера подписки")
		}
	}
	if got := e.sent("notify.recurring_sub_stray"); got != notices {
		t.Fatalf("сообщений абоненту %d, ждали %d", got, notices)
	}
}

// Предложение согласия закрыто за сутки без списания, а касса списала позже: первое списание зачисляется на баланс,
// следующее тоже, подписка отменяется у кассы. Повтор уведомления не зачисляет второй раз.
func TestSubscriptionOfferDroppedKeepsCharges(t *testing.T) {
	e := newSubEnv(t)
	p, sub := e.firstSub(t)
	e.clock.Add(25 * time.Hour)
	if _, err := e.c.ReconcilePayments(context.Background()); err != nil {
		t.Fatal(err)
	}
	e.charge(t)
	if err := e.hookCharge(sub, "charge-1", price); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	e.clock.Add(month)
	for range 2 {
		if err := e.hookCharge(sub, "charge-2", price); err != nil {
			t.Fatal(err)
		}
	}
	e.process(t)
	e.strayCheck(t, sub, 2*price, 2, 0, 2)
	if got := e.st.Payment(p.ID); got.Status != core.PayPaid || topups(e.st, p.ID) != 1 {
		t.Fatalf("первое списание: %s, зачислений %d", got.Status, topups(e.st, p.ID))
	}
}

// Номер подписки не зашифровался при первом списании: тариф куплен, автоплатёж не включён, подписка отменяется
// у кассы сразу, админы получают её номер. Следующее списание той же подписки идёт на баланс.
func TestSubscriptionNotSealedCancels(t *testing.T) {
	e := newSubEnv(t)
	seal := &sealer{MethodSealer: e.cfg}
	e.c = core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner,
		Gateways: []core.Gateway{e.sg}, Methods: seal})
	_, sub := e.firstSub(t)
	seal.broken = true
	if err := e.hookCharge(sub, "charge-1", price); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	if e.sub(t).Status != core.SubActive || e.sent("notify.recurring_not_saved") != 1 {
		t.Fatalf("тариф из выбора: %s, сообщений «не подключился» %d", e.sub(t).Status, e.sent("notify.recurring_not_saved"))
	}
	e.strayCheck(t, sub, 0, 0, 1, 0)
	e.clock.Add(month)
	if err := e.hookCharge(sub, "charge-2", price); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	e.strayCheck(t, sub, price, 0, 2, 1)
}

// Подписку отменили у кассы до первого списания, а списание всё же пришло: тариф из выбора куплен, автоплатёж
// не включён, отмена у кассы повторяется. Следующее списание идёт на баланс.
func TestSubscriptionCancelledThenCharged(t *testing.T) {
	e := newSubEnv(t)
	_, sub := e.firstSub(t)
	if err := e.hookState(sub, "cancelled"); err != nil {
		t.Fatal(err)
	}
	if err := e.hookCharge(sub, "charge-1", price); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	if e.sub(t).Status != core.SubActive {
		t.Fatal("тариф из выбора не куплен")
	}
	e.strayCheck(t, sub, 0, 1, 0, 1)
	e.clock.Add(month)
	if err := e.hookCharge(sub, "charge-2", price); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	e.strayCheck(t, sub, price, 2, 0, 2)
}

// Абонент отключил автоплатёж, касса отменила подписку, а потом списала по ней: деньги на балансе, отмена у кассы
// повторяется, тариф не продлён.
func TestSubscriptionChargeAfterDisable(t *testing.T) {
	e := newSubEnv(t)
	e.subscribe(t)
	if err := e.c.DisableRecurring(context.Background(), e.user.ID); err != nil {
		t.Fatal(err)
	}
	end := e.sub(t).ExpiresAt
	e.clock.Add(end.Sub(e.clock.Now()))
	if err := e.renewal("charge-2", price); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	if got := e.sg.Revoked(); len(got) != 2 || got[1] != subRef {
		t.Fatalf("отмены у кассы: %d", len(got))
	}
	if !e.sub(t).ExpiresAt.Equal(end) {
		t.Fatal("тариф продлён без автоплатежа")
	}
	e.strayCheck(t, subRef, price, 1, 0, 1)
}
