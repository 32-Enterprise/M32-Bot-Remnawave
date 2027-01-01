package core_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// setDevices даёт тарифу предел устройств и докупает их подписке в обход ядра: цена продления растёт на их стоимость.
func (e *recEnv) setDevices(t *testing.T, n int) {
	t.Helper()
	if err := e.cfg.Set("addons.device_month", "3000"); err != nil {
		t.Fatal(err)
	}
	if err := e.st.Tx(context.Background(), func(tx core.Tx) error {
		tr, err := tx.Tariff(e.plan.ID)
		if err != nil {
			return err
		}
		tr.Devices = 3
		if _, err := tx.SaveTariff(tr); err != nil {
			return err
		}
		s, err := tx.SubByUser(e.user.ID)
		if err != nil {
			return err
		}
		s.ExtraDevices = n
		_, err = tx.SaveSub(s)
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

func (e *recEnv) lastNote(key string) map[string]string {
	var vars map[string]string
	for _, m := range e.notes.ToUsers {
		if m.Key == key {
			vars = m.Vars
		}
	}
	return vars
}

// Находка 1: цена продления с докупленными устройствами это цена согласия и списания.
func TestChargeWithDevicesRenews(t *testing.T) {
	e := newRecEnv(t)
	e.subscribe(t, pmRef)
	e.setDevices(t, 2)
	e.beforeEnd(t, 47)
	if n := e.charge(t); n != 0 {
		t.Fatal("списали по старой сумме, хотя цена продления выросла на устройства")
	}
	if cs := e.consent(t); cs.Status != core.ConsentPaused || cs.Why != core.PausePrice {
		t.Fatalf("согласие не приостановлено: %+v", cs)
	}
	if v := e.lastNote("notify.recurring_paused_price"); v["amount"] != "31000" {
		t.Fatalf("в уведомлении новая сумма: %v", v)
	}
	cs, err := e.c.ConfirmConsent(context.Background(), e.user.ID, e.plan.ID, 31000)
	if err != nil || cs.Amount != 31000 {
		t.Fatalf("подтверждение: %+v %v", cs, err)
	}
	end := e.sub(t).ExpiresAt
	e.charge(t)
	if ch := e.gw.Charges(); len(ch) != 1 || ch[0].Amount != 31000 {
		t.Fatalf("списание: %+v", ch)
	}
	e.confirmCharge(t)
	if got := e.sub(t).ExpiresAt; !got.Equal(end.Add(month)) {
		t.Fatalf("подписка с устройствами не продлена: %v", got)
	}
	// Условия до оплаты показывают полную сумму.
	if _, amount, err := e.c.ConsentTerms(context.Background(), e.user.ID, e.plan.ID, 30); err != nil || amount != 31000 {
		t.Fatalf("условия: %d %v", amount, err)
	}
}

// Находка 2: забаненному не списываем, способ отозван, разбан согласие не возвращает.
func TestBanRevokesConsent(t *testing.T) {
	e := newRecEnv(t)
	e.subscribe(t, pmRef)
	ctx := context.Background()
	if err := e.c.Ban(ctx, core.AsActor(owner), e.user.ID, "тест"); err != nil {
		t.Fatal(err)
	}
	if got := e.gw.Revoked(); len(got) != 1 || got[0] != pmRef {
		t.Fatalf("касса не получила отзыв: %v", got)
	}
	if err := e.c.Unban(ctx, core.AsActor(owner), e.user.ID, "тест"); err != nil {
		t.Fatal(err)
	}
	e.beforeEnd(t, 40)
	if n := e.charge(t); n != 0 || len(e.gw.Charges()) != 0 {
		t.Fatal("после бана и разбана списание пошло по старому согласию")
	}
	if _, err := e.c.LiveConsent(ctx, e.user.ID); !errors.Is(err, core.ErrNoConsent) {
		t.Fatalf("согласие живо: %v", err)
	}
}

// Находка 3: ответ кассы потерян, второго списания нет.
func TestLostResponseNoSecondCharge(t *testing.T) {
	for name, dedupe := range map[string]bool{"касса помнит ключ": true, "касса не помнит ключ": false} {
		t.Run(name, func(t *testing.T) {
			e := newRecEnv(t)
			e.subscribe(t, pmRef)
			e.gw.LoseResponse, e.gw.NoDedupe = true, !dedupe
			e.beforeEnd(t, 47)
			e.charge(t)
			e.clock.Add(5 * time.Minute)
			e.charge(t)
			e.clock.Add(5 * time.Minute)
			e.charge(t)
			if got := len(e.gw.Charges()); got != 1 {
				t.Fatalf("списаний %d: после таймаута ядро списало второй раз", got)
			}
			if p := e.st.Payment(e.gw.Charges()[0].PaymentID); p.ExternalID == "" {
				t.Fatal("номер платежа кассы не записан до подтверждения")
			}
			if cs := e.consent(t); cs.Fails != 0 {
				t.Fatal("потерянный ответ засчитан отказом")
			}
			end := e.sub(t).ExpiresAt
			e.confirmCharge(t)
			if got := e.sub(t).ExpiresAt; !got.Equal(end.Add(month)) {
				t.Fatalf("подтверждённое списание не продлило подписку: %v", got)
			}
		})
	}
}

// Ответа нет совсем (касса недоступна): повтор идёт с тем же ключом и списывает один раз.
func TestDownThenResendSameKey(t *testing.T) {
	e := newRecEnv(t)
	e.subscribe(t, pmRef)
	e.gw.Down = true
	e.beforeEnd(t, 47)
	e.charge(t)
	e.gw.Down = false
	e.clock.Add(2 * time.Minute)
	e.charge(t)
	e.clock.Add(2 * time.Minute)
	e.charge(t)
	ch := e.gw.Charges()
	if len(ch) != 1 || !strings.HasSuffix(ch[0].Key, ":1") {
		t.Fatalf("повтор не тот: %+v", ch)
	}
}

// Находка 8: пока попытка ждёт повтора, согласие отключили: списания нет, попытка закрыта без отказа.
func TestDisabledBeforeResend(t *testing.T) {
	e := newRecEnv(t)
	e.subscribe(t, pmRef)
	e.gw.Down = true
	e.gw.RevokeOK = false // способ остаётся у нас зашифрованным: списание остановит только перечитанное согласие
	e.beforeEnd(t, 47)
	e.charge(t)
	if err := e.c.DisableRecurring(context.Background(), e.user.ID); err != nil {
		t.Fatal(err)
	}
	e.gw.Down = false
	e.clock.Add(2 * time.Minute)
	e.charge(t)
	if len(e.gw.Charges()) != 0 {
		t.Fatal("списали по отключённому согласию")
	}
	for id := int64(1); id < 40; id++ {
		if p := e.st.Payment(id); p.ID != 0 && p.Status == core.PayPending {
			t.Fatalf("платёж остался ждать: %+v", p)
		}
	}
}

// Находка 7: зависшая попытка, платёж по которой оплачен у кассы, отказом не закрывается.
func TestStaleAttemptPaidAtGateway(t *testing.T) {
	e := newRecEnv(t)
	e.subscribe(t, pmRef)
	end := e.sub(t).ExpiresAt
	e.beforeEnd(t, 47)
	e.charge(t)
	p := e.st.Payment(e.gw.Charges()[0].PaymentID)
	e.gw.Paid[p.ExternalID] = true // касса оплатила, вебхук потерялся
	e.clock.Add(3 * time.Hour)
	e.charge(t)
	if cs := e.consent(t); cs.Fails != 0 || cs.Status != core.ConsentActive {
		t.Fatalf("оплаченная попытка закрыта отказом: %+v", cs)
	}
	if got := e.sub(t).ExpiresAt; !got.Equal(end.Add(month)) {
		t.Fatalf("подписка не продлена по сверке: %v", got)
	}
}

// Находка 4: после первого отказа повтор не успевает до окончания: продление с баланса разрешено.
func TestBalanceWhenRetryTooLate(t *testing.T) {
	e := newRecEnv(t)
	e.subscribe(t, pmRef)
	ctx := context.Background()
	if err := e.c.SetAutoRenew(ctx, e.user.ID, true); err != nil {
		t.Fatal(err)
	}
	if err := e.cfg.Set("autorenew.days_before", "1"); err != nil {
		t.Fatal(err)
	}
	e.topup(t, 100000)
	end := e.sub(t).ExpiresAt
	e.gw.Decline[pmRef] = true
	e.beforeEnd(t, 10) // первая попытка поздно: повтор через сутки уже после окончания
	e.charge(t)
	if n, _ := e.c.AutoRenewDue(ctx); n != 1 || !e.sub(t).ExpiresAt.Equal(end.Add(month)) {
		t.Fatal("баланс не продлил подписку, хотя повтор автоплатежа не успевает")
	}
}

func TestShortPeriodNoAutopay(t *testing.T) {
	e := newRecEnv(t)
	short := e.tariff(t, "Два дня", core.Period{Days: 2, Price: 5000})
	if _, _, err := e.c.ConsentTerms(context.Background(), e.user.ID, short.ID, 2); !errors.Is(err, core.ErrRecurringShort) {
		t.Fatalf("короткий срок: %v", err)
	}
	if _, _, err := e.c.CreateSavingPayment(context.Background(), e.user.ID, "fake", 5000, "",
		core.ConsentRequest{TariffID: short.ID, Days: 2, Agree: true, Amount: 5000}); !errors.Is(err, core.ErrRecurringShort) {
		t.Fatalf("оплата с согласием на короткий срок: %v", err)
	}
}

// Находки 5 и 6: показанная сумма сверяется с текущей, текст в журнале тот, что показали.
func TestShownAmountMustMatch(t *testing.T) {
	e := newRecEnv(t)
	ctx := context.Background()
	if _, _, err := e.c.CreateSavingPayment(ctx, e.user.ID, "fake", price, "",
		core.ConsentRequest{TariffID: e.plan.ID, Days: 30, Agree: true, Amount: price - 1}); !errors.Is(err, core.ErrConsentChanged) {
		t.Fatalf("оплата с чужой суммой условий: %v", err)
	}
	e.subscribe(t, pmRef)
	if _, err := e.c.SaveTariff(ctx, core.AsActor(owner), core.Tariff{ID: e.plan.ID, Name: "Месяц", Active: true,
		Periods: []core.Period{{Days: 30, Price: 30000}}, Squads: []string{"a", "b"}, Version: tariffVersion(t, e.c, e.plan.ID)}); err != nil {
		t.Fatal(err)
	}
	e.beforeEnd(t, 40)
	e.charge(t)
	if v := e.lastNote("notify.recurring_paused_price"); v["amount"] != "30000" || v["tariff"] != "Месяц" {
		t.Fatalf("уведомление не несёт новые условия: %v", v)
	}
	if _, err := e.c.ConfirmConsent(ctx, e.user.ID, e.plan.ID, price); !errors.Is(err, core.ErrConsentChanged) {
		t.Fatalf("подтверждение старой суммы: %v", err)
	}
	if _, err := e.c.ConfirmConsent(ctx, e.user.ID, e.plan.ID+99, 30000); !errors.Is(err, core.ErrConsentChanged) {
		t.Fatalf("подтверждение чужого тарифа: %v", err)
	}
	cs, err := e.c.ConfirmConsent(ctx, e.user.ID, e.plan.ID, 30000)
	if err != nil || !strings.Contains(cs.Terms, "300") {
		t.Fatalf("подтверждение: %+v %v", cs, err)
	}
}

// Находка 10: способ оплаты пришёл после зачисления сверкой.
func TestLateMethodCreatesConsent(t *testing.T) {
	e := newRecEnv(t)
	ctx := context.Background()
	p, _, err := e.c.CreateSavingPayment(ctx, e.user.ID, "fake", price, "", e.req(true))
	if err != nil {
		t.Fatal(err)
	}
	e.paid(t, p, "") // сверка зачислила без способа
	if _, err := e.c.LiveConsent(ctx, e.user.ID); err == nil {
		t.Fatal("согласие создано без способа")
	}
	e.paid(t, p, pmRef) // вебхук со способом пришёл следом
	if cs := e.consent(t); cs.Status != core.ConsentActive {
		t.Fatalf("согласие: %+v", cs)
	}
	if e.balance(t) != price {
		t.Fatalf("баланс %d: повторное событие зачислило ещё раз", e.balance(t))
	}
}

// Находка 9: платный пробный.
func TestAfterTrialWaitsForPendingCharge(t *testing.T) {
	e := newTrialEnv(t, "paid")
	ctx := context.Background()
	p, _, err := e.c.CreateSavingPayment(ctx, e.user.ID, "fake", trialPrice, "", core.ConsentRequest{TariffID: e.plan.ID, Days: 30, Agree: true, Amount: price, Trial: true})
	if err != nil {
		t.Fatal(err)
	}
	e.paid(t, p, pmRef)
	if _, err := e.buyTrial(t, "trial-key-00000100"); err != nil {
		t.Fatal(err)
	}
	e.topup(t, price)
	e.gw.LoseResponse = true
	e.beforeEnd(t, 30)
	e.charge(t)
	e.clock.Add(31 * time.Hour) // пробный кончился, ответ кассы так и не пришёл
	if n, _ := e.c.ExpireDue(ctx); n != 0 || !e.sub(t).Trial {
		t.Fatal("пробный закончили или купили тариф с баланса, пока списание ждёт ответа")
	}
	e.confirmCharge(t)
	if s := e.sub(t); s.Trial || s.TariffID != e.plan.ID {
		t.Fatalf("после подтверждения кассы: %+v", s)
	}
	if e.balance(t) != price {
		t.Fatalf("баланс %d: деньги автоплатежа должны уйти на тариф, баланс остаётся нетронутым", e.balance(t))
	}
}

func TestAfterTrialHiddenTariffNotCharged(t *testing.T) {
	e := newTrialEnv(t, "paid")
	ctx := context.Background()
	e.topup(t, trialPrice+price)
	if _, err := e.buyTrial(t, "trial-key-00000101"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.SaveTariff(ctx, core.AsActor(owner), core.Tariff{ID: e.plan.ID, Name: "Месяц", Active: false,
		Periods: []core.Period{{Days: 30, Price: price}}, Squads: []string{"a", "b"}, Version: tariffVersion(t, e.c, e.plan.ID)}); err != nil {
		t.Fatal(err)
	}
	e.clock.Add(3*24*time.Hour + time.Minute)
	if n, _ := e.c.ExpireDue(ctx); n != 1 {
		t.Fatal("пробный не закончился")
	}
	e.process(t)
	if e.balance(t) != price || e.sent("notify.after_trial_unavailable") != 1 {
		t.Fatalf("тариф скрыт: баланс %d, сообщение %d", e.balance(t), e.sent("notify.after_trial_unavailable"))
	}
}

func TestConfirmForTrialSub(t *testing.T) {
	e := newTrialEnv(t, "paid")
	ctx := context.Background()
	p, _, err := e.c.CreateSavingPayment(ctx, e.user.ID, "fake", trialPrice, "", core.ConsentRequest{TariffID: e.plan.ID, Days: 30, Agree: true, Amount: price, Trial: true})
	if err != nil {
		t.Fatal(err)
	}
	e.paid(t, p, pmRef)
	if _, err := e.buyTrial(t, "trial-key-00000102"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.SaveTariff(ctx, core.AsActor(owner), core.Tariff{ID: e.plan.ID, Name: "Месяц", Active: true,
		Periods: []core.Period{{Days: 30, Price: 30000}}, Squads: []string{"a", "b"}, Version: tariffVersion(t, e.c, e.plan.ID)}); err != nil {
		t.Fatal(err)
	}
	e.beforeEnd(t, 30)
	e.charge(t)
	if cs := e.consent(t); cs.Status != core.ConsentPaused {
		t.Fatalf("согласие не приостановлено: %+v", cs)
	}
	pr, err := e.c.ConsentProposal(ctx, e.user.ID)
	if err != nil || pr.TariffID != e.plan.ID || pr.Amount != 30000 {
		t.Fatalf("условия для пробной подписки: %+v %v", pr, err)
	}
	if cs, err := e.c.ConfirmConsent(ctx, e.user.ID, pr.TariffID, pr.Amount); err != nil || cs.Amount != 30000 {
		t.Fatalf("подтверждение: %+v %v", cs, err)
	}
}

// Согласие, данное при оплате тарифа, который встал ждущей сменой, подходит: паузы нет, до смены списаний нет
// (следующий срок оплачен сменой), после смены автоплатёж списывает цену нового тарифа в конце его срока.
func TestAutopayConsentForQueuedSwitch(t *testing.T) {
	e := newRecEnv(t)
	ctx := context.Background()
	e.subscribe(t, pmRef)
	pro := e.tariff(t, "Про", core.Period{Days: 30, Price: 40000})
	if err := e.c.RememberBuy(ctx, e.user.ID, pro.ID, 30, 40000); err != nil {
		t.Fatal(err)
	}
	p, _, err := e.c.CreateSavingPayment(ctx, e.user.ID, "fake", 40000, "", core.ConsentRequest{TariffID: pro.ID, Days: 30, Agree: true, Amount: 40000})
	if err != nil {
		t.Fatal(err)
	}
	e.paid(t, p, pmOther)
	if got := e.sub(t).NextTariffID; got != pro.ID {
		t.Fatalf("«Про» не встал сменой: %d", got)
	}
	e.clock.Add(2 * time.Hour)
	e.charge(t)
	if cs := e.consent(t); cs.Status != core.ConsentActive || cs.TariffID != pro.ID || e.sent("notify.recurring_paused_tariff") != 0 {
		t.Fatalf("согласие на ждущую смену: %s, тариф %d, сообщений о паузе %d", cs.Status, cs.TariffID, e.sent("notify.recurring_paused_tariff"))
	}
	e.beforeEnd(t, 47)
	if n := e.charge(t); n != 0 {
		t.Fatal("списали до смены, хотя следующий срок оплачен сменой")
	}
	e.clock.Add(e.sub(t).ExpiresAt.Sub(e.clock.Now()) + time.Minute)
	if _, err := e.c.ExpireDue(ctx); err != nil {
		t.Fatal(err)
	}
	if sub := e.sub(t); sub.TariffID != pro.ID || sub.Status != core.SubActive {
		t.Fatalf("смена не включилась: %+v", sub)
	}
	e.beforeEnd(t, 47)
	if n := e.charge(t); n != 1 {
		t.Fatalf("списаний в конце срока «Про» %d", n)
	}
	if got := e.gw.Charges(); len(got) != 1 || got[0].Amount != 40000 {
		t.Fatalf("списания у кассы: %+v", got)
	}
}

// Согласие на «Месяц», а «Про» куплен с баланса и встал сменой: согласие встаёт на паузу, а подтвердить автоплатёж
// для «Про» можно и до дня смены. Подтверждённое согласие до смены не списывает.
func TestConfirmConsentForQueuedSwitch(t *testing.T) {
	e := newRecEnv(t)
	ctx := context.Background()
	e.subscribe(t, pmRef)
	pro := e.tariff(t, "Про", core.Period{Days: 30, Price: 40000})
	e.topup(t, 40000)
	if _, err := e.c.Buy(ctx, e.user.ID, pro.ID, 30); err != nil {
		t.Fatal(err)
	}
	e.beforeEnd(t, 40)
	e.charge(t)
	if cs := e.consent(t); cs.Status != core.ConsentPaused || cs.Why != core.PauseTariff {
		t.Fatalf("согласие на прежний тариф не на паузе: %+v", cs)
	}
	if got := e.lastNote("notify.recurring_paused_tariff")["tariff"]; got != "Месяц" {
		t.Fatalf("сообщение о паузе называет %q", got)
	}
	pr, err := e.c.ConsentProposal(ctx, e.user.ID)
	if err != nil || pr.TariffID != pro.ID || pr.Days != 30 || pr.Amount != 40000 {
		t.Fatalf("условия для подтверждения: %+v %v", pr, err)
	}
	cs, err := e.c.ConfirmConsent(ctx, e.user.ID, pro.ID, 40000)
	if err != nil || cs.TariffID != pro.ID || cs.Status != core.ConsentActive {
		t.Fatalf("подтверждение до дня смены: %+v %v", cs, err)
	}
	if n := e.charge(t); n != 0 || e.consent(t).Status != core.ConsentActive {
		t.Fatalf("до смены: списаний %d, согласие %s", n, e.consent(t).Status)
	}
}

// Повтор списания оплачен, а подписку к этому времени продлили с баланса: способ оплаты работает, счётчик отказов
// сбрасывается, и первый отказ следующего срока даёт повтор через сутки, а не паузу.
func TestRetryPaidAfterRenewalResetsFails(t *testing.T) {
	e := newRecEnv(t)
	ctx := context.Background()
	e.subscribe(t, pmRef)
	e.gw.Decline[pmRef] = true
	e.beforeEnd(t, 47)
	e.charge(t)
	if cs := e.consent(t); cs.Fails != 1 {
		t.Fatalf("после отказа: %+v", cs)
	}
	e.gw.Decline[pmRef] = false
	e.clock.Add(25 * time.Hour)
	if n := e.charge(t); n != 1 {
		t.Fatalf("повтор не отправлен: %d", n)
	}
	e.topup(t, price)
	if _, err := e.c.Buy(ctx, e.user.ID, e.plan.ID, 30); err != nil {
		t.Fatal(err)
	}
	e.confirmCharge(t)
	if cs := e.consent(t); cs.Status != core.ConsentActive || cs.Fails != 0 {
		t.Fatalf("после оплаченного повтора: %s, отказов %d", cs.Status, cs.Fails)
	}
	e.gw.Decline[pmRef] = true
	e.beforeEnd(t, 47)
	e.charge(t)
	if cs := e.consent(t); cs.Status != core.ConsentActive || e.sent("notify.recurring_paused_fails") != 0 {
		t.Fatalf("первый отказ нового срока: %s, пауз %d", cs.Status, e.sent("notify.recurring_paused_fails"))
	}
}
