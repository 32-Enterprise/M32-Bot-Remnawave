package bot

import (
	"context"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/store"
	"github.com/32-Enterprise/worker/tg"
)

func recEnv(t *testing.T) (*env, core.Tariff) {
	t.Helper()
	e := newEnv(t)
	e.set(t, "fake.enabled", "true", "fake.title", "Карта", "recurring.enabled", "true")
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
	e.start(t)
	return e, tr
}

// payRecurring подтверждает последний ожидающий платёж вебхуком кассы с сохранённым способом оплаты.
func (e *env) payRecurring(t *testing.T, method string) core.Payment {
	t.Helper()
	ctx := context.Background()
	list, err := store.NewCoreStore(e.db).PendingPayments(ctx, e.clock.Now().Add(time.Hour))
	if err != nil || len(list) == 0 {
		t.Fatalf("ожидающих платежей нет: %v", err)
	}
	p := list[len(list)-1]
	if err := e.c.Credit(ctx, "fake", core.GatewayEvent{PaymentID: p.ID, ExternalID: p.ExternalID, ExtAmount: p.ExtAmount, Status: core.PayPaid, Method: method}); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestAutopayScreensAndConsent(t *testing.T) {
	e, tr := recEnv(t)
	id := strconv.FormatInt(tr.ID, 10)
	e.press(t, userTg, 5, "bp:"+id+":30")
	e.api.take()
	e.press(t, userTg, 5, "tp:25000")
	golden(t, "autopay_gateways", e.api.take())
	e.press(t, userTg, 5, "tpc:fake:25000")
	golden(t, "autopay_consent", e.api.take())
	e.press(t, userTg, 5, "tpa:fake:25000:25000")
	golden(t, "autopay_link", e.api.take())

	// До оплаты согласия нет, после оплаты с сохранённым способом есть и подписка куплена.
	if _, err := e.c.LiveConsent(context.Background(), 1); err == nil {
		t.Fatal("согласие появилось до оплаты")
	}
	e.payRecurring(t, "pm-bot-1")
	e.sync(t)
	e.api.take()
	e.press(t, userTg, 5, "auto")
	if got := render(e.api.take()); !strings.Contains(got, "[Автоплатёж → rec]") {
		t.Fatalf("в автопродлении нет автоплатежа: %s", got)
	}
	e.press(t, userTg, 5, "rec")
	golden(t, "autopay_on", e.api.take())
	e.press(t, userTg, 5, "recoff")
	golden(t, "autopay_off", e.api.take())
	if got := e.rec.Revoked(); len(got) != 1 || got[0] != "pm-bot-1" {
		t.Fatalf("касса не получила отзыв: %v", got)
	}
}

func TestAutopayRowsOnlyWithChoice(t *testing.T) {
	e, _ := recEnv(t)
	e.press(t, userTg, 5, "tp:25000")
	if got := render(e.api.take()); strings.Contains(got, "автоплатежом") {
		t.Fatalf("автоплатёж предложен без выбора тарифа: %s", got)
	}
	e.set(t, "recurring.enabled", "false")
	e.press(t, userTg, 5, "tpc:fake:25000")
	if got := render(e.api.take()); !strings.Contains(got, "Код E1001") || strings.Contains(got, "Нажимая «Согласен") {
		t.Fatalf("условия показаны при выключенном автоплатеже: %s", got)
	}
}

func TestAutopayPausedConfirm(t *testing.T) {
	e, tr := recEnv(t)
	ctx := context.Background()
	id := strconv.FormatInt(tr.ID, 10)
	e.press(t, userTg, 5, "bp:"+id+":30")
	e.press(t, userTg, 5, "tpa:fake:25000:25000")
	e.payRecurring(t, "pm-bot-2")
	e.sync(t)
	if _, err := e.c.SaveTariff(ctx, e.c.ConsoleActor(), core.Tariff{ID: tr.ID, Version: tr.Version, Name: "Месяц", Active: true, TrafficBytes: 100 << 30, Devices: 3,
		Squads: []string{"a"}, Periods: []core.Period{{Days: 30, Price: 30000}}}); err != nil {
		t.Fatal(err)
	}
	e.clock.Add(29 * 24 * time.Hour)
	if _, err := e.c.ChargeDue(ctx); err != nil {
		t.Fatal(err)
	}
	e.sync(t)
	got := render(e.api.take())
	if !strings.Contains(got, "Цена тарифа «Месяц» теперь 300 ₽") || !strings.Contains(got, "Подтвердить автоплатёж → rec") {
		t.Fatalf("уведомление о новой цене: %s", got)
	}
	e.press(t, userTg, 5, "rec")
	golden(t, "autopay_paused_price", e.api.take())
	// Кнопка несёт показанные тариф и сумму: цену поменяли, пока экран открыт, подтверждение отказывает и показывает новый экран.
	e.press(t, userTg, 5, "rcf:"+id+":25000")
	if got := render(e.api.take()); !strings.Contains(got, "rcf:"+id+":30000") {
		t.Fatalf("после отказа нет экрана с новой суммой: %s", got)
	}
	e.press(t, userTg, 5, "rcf:"+id+":30000")
	if got := render(e.api.take()); !strings.Contains(got, "300 ₽ за 30 дней") {
		t.Fatalf("после подтверждения: %s", got)
	}
}

func TestPaidTrialFlow(t *testing.T) {
	e := newEnv(t)
	e.set(t, "fake.enabled", "true", "fake.title", "Карта", "recurring.enabled", "true", "trial.mode", "paid", "trial.price", "1000", "trial.paid_days", "3")
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
	u := e.start(t)
	id := strconv.FormatInt(tr.ID, 10)
	e.press(t, userTg, 5, "trial")
	golden(t, "trial_paid_tariffs", e.api.take())
	e.press(t, userTg, 5, "ptp:"+id)
	golden(t, "trial_paid_periods", e.api.take())
	e.press(t, userTg, 5, "ptc:"+id+":30")
	golden(t, "trial_paid_need", e.api.take())
	e.press(t, userTg, 5, "ptk:"+id+":30:1000") // денег нет: выбор запомнен, показаны кассы
	golden(t, "trial_paid_gateways", e.api.take())
	e.topup(t, u.ID, 1000)
	e.clock.Add(3 * time.Minute) // повторное нажатие той же кнопки спустя время это новое действие
	e.press(t, userTg, 5, "ptc:"+id+":30")
	golden(t, "trial_paid_confirm", e.api.take())
	e.press(t, userTg, 5, "ptk:"+id+":30:1000")
	e.sync(t)
	sub, err := e.c.Sub(context.Background(), u.ID)
	if err != nil || !sub.Trial || sub.PeriodDays != 3 || sub.AfterTariffID != tr.ID || sub.AfterDays != 30 {
		t.Fatalf("платный пробный: %+v %v", sub, err)
	}
	if got := render(e.api.take()); !strings.Contains(got, "Пробный период на 3 дня включён") {
		t.Fatalf("после покупки: %s", got)
	}
}

func TestTrialChoiceWhenBoth(t *testing.T) {
	e := newEnv(t)
	e.set(t, "trial.mode", "both", "trial.price", "1000", "trial.enabled", "true", "trial.days", "3")
	e.start(t)
	e.press(t, userTg, 5, "trial")
	got := render(e.api.take())
	if !strings.Contains(got, "Бесплатный пробный → trialf") || !strings.Contains(got, "Пробный за 10 ₽ → ptt") {
		t.Fatalf("выбор пробного: %s", got)
	}
}

func TestAutopayShowsStarsSub(t *testing.T) {
	e := payEnv(t)
	e.set(t, "stars.subscription", "true")
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 30000})
	id := strconv.FormatInt(tr.ID, 10)
	e.paid(t, userTg, &tg.SuccessfulPayment{Currency: "XTR", TotalAmount: 200, InvoicePayload: "s:" + id,
		TelegramPaymentChargeID: "rc-1", IsRecurring: true, IsFirstRecurring: true}, nil)
	e.sync(t)
	e.api.take()
	e.press(t, userTg, 5, "auto")
	if got := render(e.api.take()); !strings.Contains(got, "→ rec]") {
		t.Fatalf("на экране подписки нет автоплатежа при автоплатеже звёздами: %s", got)
	}
	e.press(t, userTg, 5, "rec")
	golden(t, "autopay_stars", e.api.take())
	e.press(t, userTg, 5, "recoff")
	golden(t, "autopay_stars_off", e.api.take())
	u, _ := e.c.UserByTg(context.Background(), userTg)
	if subs, err := e.c.LiveStarSubs(context.Background(), u.ID); err != nil || len(subs) != 0 {
		t.Fatalf("автоплатёж звёздами не отменён: %v %v", subs, err)
	}
}
