package yoomoney

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/pay/gatewaytest"
)

// В истории операций amount это сумма на кошельке, то есть за вычетом комиссии. Сверка, как и уведомление,
// сверяет сумму, которую заплатил абонент: сумма счёта засчитывается, если пришедшее меньше неё
// не дальше комиссии ЮMoney. Иначе сверяется пришедшее как есть.
func TestStatusAmountBeforeFee(t *testing.T) {
	p := core.Payment{ID: 5, ExternalID: "worker-5", ExtAmount: 30000,
		CreatedAt: time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)}
	for _, tc := range []struct {
		name, amount string
		want         int64
		byFee        bool
	}{
		{"комиссия 0,5%", "298.50", 30000, true},
		{"комиссия 3%", "291.00", 30000, true},
		{"без комиссии", "300.00", 30000, false},
		{"меньше счёта больше чем на комиссию", "280.00", 28000, false},
		{"больше счёта", "310.00", 31000, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv, set := historyAPI(t)
			set(op{5, "2026-11-20T13:01:00.000+03:00", tc.amount})
			ev, err := New(full, srv.URL, srv.Client()).Status(t.Context(), p)
			if err != nil || ev.Status != core.PayPaid || ev.ExtAmount != tc.want || ev.FeeInferred != tc.byFee {
				t.Fatalf("событие %+v %v, ждали оплату на %d, по комиссии %v", ev, err, tc.want, tc.byFee)
			}
		})
	}
}

// Ядро со сверкой: оплата картой, которая пришла на кошелёк за вычетом комиссии, зачисляется без тревоги
// о сумме, а уведомление о ней потом ничего не добавляет.
func TestCoreCardFeeNoMismatch(t *testing.T) {
	ctx := t.Context()
	srv, set := historyAPI(t)
	e := gatewaytest.NewEnv(t, New(full, srv.URL, srv.Client()))
	p, _, err := e.Core.CreatePayment(ctx, e.User.ID, "yoomoney", 30000)
	if err != nil {
		t.Fatal(err)
	}
	set(op{p.ID, e.Clock.Now().Add(time.Minute).Format(time.RFC3339), "298.50"})
	got, err := e.Core.MyPayment(ctx, e.User.ID, p.ID)
	if err != nil || got.Status != core.PayPaid || e.Balance(t) != 30000 {
		t.Fatalf("сверка: платёж %s, ошибка %v, баланс %d", got.Status, err, e.Balance(t))
	}
	if keys := e.AdminKeys(t); slices.Contains(keys, "admin.amount_mismatch") {
		t.Fatalf("админам ушла тревога о сумме: %v", keys)
	}
	if keys := e.NotifyKeys(t); slices.Contains(keys, "notify.pay_review") {
		t.Fatalf("абоненту ушло «Платёж на проверке»: %v", keys)
	}
	if w := e.Post(hook(labelOf(p.ID), 30000, testSecret, nil)); w.Code != http.StatusOK || e.Balance(t) != 30000 {
		t.Fatalf("уведомление после сверки: код %d, баланс %d", w.Code, e.Balance(t))
	}
}

// Уведомление кассы уже сообщило другую сумму (абонент заплатил 290 ₽ по счёту на 300 ₽): сверка не засчитывает
// сумму счёта по комиссии и второй тревоги не шлёт, платёж ждёт админа.
func TestCoreFeeAfterMismatchNotice(t *testing.T) {
	ctx := t.Context()
	srv, set := historyAPI(t)
	e := gatewaytest.NewEnv(t, New(full, srv.URL, srv.Client()))
	p, _, err := e.Core.CreatePayment(ctx, e.User.ID, "yoomoney", 30000)
	if err != nil {
		t.Fatal(err)
	}
	if w := e.Post(hook(labelOf(p.ID), 29000, testSecret, nil)); w.Code == http.StatusOK || e.Balance(t) != 0 {
		t.Fatalf("уведомление на 290 ₽: код %d, баланс %d", w.Code, e.Balance(t))
	}
	set(op{p.ID, e.Clock.Now().Add(time.Minute).Format(time.RFC3339), rubles(29000 - 29000/200)})
	_, _ = e.Core.MyPayment(ctx, e.User.ID, p.ID)
	e.Clock.Add(2 * time.Minute)
	if _, err := e.Core.ReconcilePayments(ctx); err != nil {
		t.Fatal(err)
	}
	if b, st := e.Balance(t), e.Store.Payment(p.ID).Status; b != 0 || st != core.PayPending {
		t.Fatalf("сверка после уведомления о другой сумме: баланс %d, платёж %s", b, st)
	}
	alerts := 0
	for _, k := range e.AdminKeys(t) {
		if k == "admin.amount_mismatch" {
			alerts++
		}
	}
	if alerts != 1 {
		t.Fatalf("тревог о сумме %d, ждали одну: %v", alerts, e.AdminKeys(t))
	}
}
