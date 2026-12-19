package platega

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// tgBuyer это покупатель из спеки: Telegram ID 5512345678, номер у нас 42.
var tgBuyer = core.PayBuyer{Email: "5512345678@telegram.org", UserRef: "42"}

// Месячный тариф за 299 ₽: касса получает подписку способом 6 на 299 рублей раз в 30 дней с покупателем в metadata,
// абонент получает ссылку на форму, номер подписки становится номером платежа в кассе.
// Эталон запроса: testdata/subscription_request.json (go test ./pay/platega -update, дифф глазами).
func TestCreateSubscription(t *testing.T) {
	api, g := newAPI(t)
	inv, err := g.CreateSubscription(t.Context(), core.Payment{ID: 7, Amount: 29900, Buyer: tgBuyer}, 30)
	if err != nil {
		t.Fatal(err)
	}
	golden(t, "subscription_request", api.lastBody())
	if inv.ExternalID != "sub-a" || inv.URL != "https://pay.test/subscription/sub-a" || inv.ExtAmount != 29900 || inv.ExtCurrency != "RUB" {
		t.Fatalf("счёт подписки: %+v", inv)
	}
}

// Ответ из документации: transactionId это номер подписки, redirect ссылка на форму.
func TestSubscriptionDocResponse(t *testing.T) {
	api, g := newAPI(t)
	api.created = fixture(t, "subscription_response.json")
	inv, err := g.CreateSubscription(t.Context(), core.Payment{ID: 7, Amount: 50000, Buyer: tgBuyer}, 30)
	if err != nil {
		t.Fatal(err)
	}
	const id = "11111111-1111-1111-1111-111111111111"
	if inv.ExternalID != id || inv.URL != "https://pay.example/subscription/"+id {
		t.Fatalf("счёт подписки: %+v", inv)
	}
}

// Пределы подписки Platega: интервал «день» до 31, сумма целыми рублями. Вне пределов запрос в кассу не уходит.
func TestSubscribes(t *testing.T) {
	cases := []struct {
		name   string
		days   int
		amount int64
		ok     bool
	}{
		{"30 дней за 299 ₽", 30, 29900, true},
		{"1 день", 1, 10000, true},
		{"31 день", 31, 29900, true},
		{"32 дня", 32, 29900, false},
		{"90 дней", 90, 29900, false},
		{"без срока", 0, 29900, false},
		{"сумма с копейками", 30, 29950, false},
		{"нулевая сумма", 30, 0, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			api, g := newAPI(t)
			if got := g.Subscribes(tc.days, tc.amount); got != tc.ok {
				t.Fatalf("Subscribes %v, ждали %v", got, tc.ok)
			}
			_, err := g.CreateSubscription(t.Context(), core.Payment{ID: 7, Amount: tc.amount, Buyer: tgBuyer}, tc.days)
			if (err == nil) != tc.ok {
				t.Fatalf("оформление: %v", err)
			}
			if !tc.ok && api.lastBody() != nil {
				t.Fatal("подписка вне пределов ушла в кассу")
			}
		})
	}
}

// Отмена подписки идёт в POST /subscription/{id}/cancel, повтор касса подтверждает снова (эндпоинт идемпотентен).
// Без подтверждения отмены (подписка кассе неизвестна, сбой API, чужой ответ) это ошибка: ядро повторит отмену.
// В тексте ошибки нет ни номера подписки, ни ключей.
func TestRevokeSubscription(t *testing.T) {
	api, g := newAPI(t)
	inv, err := g.CreateSubscription(t.Context(), core.Payment{ID: 7, Amount: 29900, Buyer: tgBuyer}, 30)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := g.Revoke(t.Context(), inv.ExternalID); err != nil {
			t.Fatal(err)
		}
	}
	if got := api.cancels(); !slices.Equal(got, []string{inv.ExternalID, inv.ExternalID}) {
		t.Fatalf("отмены в кассе: %v", got)
	}
	if err := g.Revoke(t.Context(), ""); err == nil || len(api.cancels()) != 2 {
		t.Fatal("отмена без номера подписки принята или ушла в кассу")
	}
	failures := []struct {
		name string
		code int
		body string
	}{
		{"подписка кассе неизвестна", http.StatusNotFound, ""},
		{"сбой кассы", http.StatusInternalServerError, ""},
		{"ответ без статуса отмены", http.StatusOK, `{"subscriptionId":"` + inv.ExternalID + `","status":"Active"}`},
		{"чужой ответ", http.StatusOK, `<html>ok</html>`},
	}
	for _, f := range failures {
		api.cancelCode, api.cancelBody = f.code, f.body
		err := g.Revoke(t.Context(), inv.ExternalID)
		if err == nil {
			t.Fatalf("%s: отмена считается сделанной", f.name)
		}
		for _, s := range []string{inv.ExternalID, "s3cret", "shop"} {
			if strings.Contains(err.Error(), s) {
				t.Fatalf("%s: в ошибке отмены номер подписки или ключ", f.name)
			}
		}
	}
}
