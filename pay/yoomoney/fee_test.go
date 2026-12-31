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
	}{
		{"комиссия 0,5%", "298.50", 30000},
		{"комиссия 3%", "291.00", 30000},
		{"без комиссии", "300.00", 30000},
		{"меньше счёта больше чем на комиссию", "280.00", 28000},
		{"больше счёта", "310.00", 31000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv, set := historyAPI(t)
			set(op{5, "2026-11-20T13:01:00.000+03:00", tc.amount})
			ev, err := New(full, srv.URL, srv.Client()).Status(t.Context(), p)
			if err != nil || ev.Status != core.PayPaid || ev.ExtAmount != tc.want {
				t.Fatalf("событие %+v %v, ждали оплату на %d", ev, err, tc.want)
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
