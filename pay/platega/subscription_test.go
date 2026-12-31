package platega

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/pay"
	"github.com/32-Enterprise/worker/pay/gatewaytest"
	"github.com/32-Enterprise/worker/settings"
)

// tgBuyer это покупатель из спеки: Telegram ID 5512345678, номер у нас 42.
var tgBuyer = core.PayBuyer{Email: "5512345678@telegram.org", UserRef: "42"}

// subDesc это описание подписки, которое ядро кладёт в платёж: текст по ключу с названием тарифа.
const subDesc = "Подписка «Месяц»"

// Месячный тариф за 299 ₽: касса получает подписку способом 6 на 299 рублей раз в 30 дней с описанием от ядра
// и покупателем в metadata, абонент получает ссылку на форму, номер подписки становится номером платежа в кассе.
// Эталон запроса: testdata/subscription_request.json (go test ./pay/platega -update, дифф глазами).
func TestCreateSubscription(t *testing.T) {
	api, g := newAPI(t)
	inv, err := g.CreateSubscription(t.Context(), core.Payment{ID: 7, Amount: 29900, Buyer: tgBuyer, Description: subDesc}, 30)
	if err != nil {
		t.Fatal(err)
	}
	golden(t, "subscription_request", api.lastBody())
	if inv.ExternalID != "sub-a" || inv.URL != "https://pay.test/subscription/sub-a" || inv.ExtAmount != 29900 || inv.ExtCurrency != "RUB" {
		t.Fatalf("счёт подписки: %+v", inv)
	}
}

// Ответ из документации: transactionId это номер подписки, redirect ссылка на форму. Описание касса требует, а своих
// слов у неё нет: платёж без описания от ядра в кассу не уходит.
func TestSubscriptionDocResponse(t *testing.T) {
	api, g := newAPI(t)
	api.created = fixture(t, "subscription_response.json")
	if _, err := g.CreateSubscription(t.Context(), core.Payment{ID: 7, Amount: 50000, Buyer: tgBuyer}, 30); err == nil || api.posts() != 0 {
		t.Fatalf("подписка без описания: %v, запросов %d", err, api.posts())
	}
	inv, err := g.CreateSubscription(t.Context(), core.Payment{ID: 7, Amount: 50000, Buyer: tgBuyer, Description: subDesc}, 30)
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
			_, err := g.CreateSubscription(t.Context(), core.Payment{ID: 7, Amount: tc.amount, Buyer: tgBuyer, Description: subDesc}, tc.days)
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
// Без подтверждения отмены (подписка кассе неизвестна, сбой API, чужой ответ) по живой подписке это ошибка: ядро
// повторит отмену. В тексте ошибки нет ни номера подписки, ни ключей.
func TestRevokeSubscription(t *testing.T) {
	api, g := newAPI(t)
	inv, err := g.CreateSubscription(t.Context(), core.Payment{ID: 7, Amount: 29900, Buyer: tgBuyer, Description: subDesc}, 30)
	if err != nil {
		t.Fatal(err)
	}
	live, err := g.CreateSubscription(t.Context(), core.Payment{ID: 8, Amount: 29900, Buyer: tgBuyer, Description: subDesc}, 30)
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
		{"ответ без статуса отмены", http.StatusOK, `{"subscriptionId":"` + live.ExternalID + `","status":"Active"}`},
		{"чужой ответ", http.StatusOK, `<html>ok</html>`},
	}
	for _, f := range failures {
		api.cancelCode, api.cancelBody = f.code, f.body
		err := g.Revoke(t.Context(), live.ExternalID)
		if err == nil {
			t.Fatalf("%s: отмена считается сделанной", f.name)
		}
		for _, s := range []string{live.ExternalID, "s3cret", "shop"} {
			if strings.Contains(err.Error(), s) {
				t.Fatalf("%s: в ошибке отмены номер подписки или ключ", f.name)
			}
		}
	}
}

// Касса не подтвердила отмену, а подписка у неё не оформилась или уже отменена: по ней касса не спишет, отмена
// сделана, и ядро её больше не повторяет. Подписка ждёт подтверждения, идёт или просрочена, или прочитать её
// не вышло: ошибка, ядро повторит. В тексте ошибки нет ни номера подписки, ни ключей.
func TestRevokeEndedSubscription(t *testing.T) {
	api, g := newAPI(t)
	inv, err := g.CreateSubscription(t.Context(), core.Payment{ID: 7, Amount: 29900, Buyer: tgBuyer, Description: subDesc}, 30)
	if err != nil {
		t.Fatal(err)
	}
	ref := inv.ExternalID
	api.mu.Lock()
	api.cancelCode = http.StatusBadRequest
	api.mu.Unlock()
	cases := []struct {
		status string
		done   bool
	}{{"Failed", true}, {"Cancelled", true}, {"CANCELED", true}, {"Pending", false}, {"Active", false}, {"PastDue", false}}
	for _, tc := range cases {
		api.mu.Lock()
		api.subs[ref]["status"] = tc.status
		api.mu.Unlock()
		if err := g.Revoke(t.Context(), ref); (err == nil) != tc.done {
			t.Fatalf("подписка %s, отмена не подтверждена: %v", tc.status, err)
		}
	}
	api.mu.Lock()
	delete(api.subs, ref)
	api.mu.Unlock()
	err = g.Revoke(t.Context(), ref)
	if err == nil {
		t.Fatal("подписку не прочитать, а отмена считается сделанной")
	}
	for _, s := range []string{ref, "s3cret", "shop"} {
		if strings.Contains(err.Error(), s) {
			t.Fatal("в ошибке отмены номер подписки или ключ")
		}
	}
}

// Номера из примеров уведомлений в testdata.
const (
	docSub    = "11111111-1111-1111-1111-111111111111"
	docCharge = "33333333-3333-3333-3333-333333333333"
)

// signedCallback это уведомление Platega с верными заголовками мерчанта.
func signedCallback(body []byte) *http.Request {
	r := httptest.NewRequest(http.MethodPost, "/pay/platega", bytes.NewReader(body))
	r.Header.Set("X-MerchantId", "shop")
	r.Header.Set("X-Secret", "s3cret")
	return r
}

// callback собирает подписанное уведомление из примера testdata/name, заменив поля из set (nil убирает поле).
func callback(t *testing.T, name string, set map[string]any) *http.Request {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(fixture(t, name), &m); err != nil {
		t.Fatal(err)
	}
	for k, v := range set {
		if v == nil {
			delete(m, k)
			continue
		}
		m[k] = v
	}
	body, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return signedCallback(body)
}

// Уведомления по подписке (примеры документации в testdata, у CANCELED ключи с большой буквы, как в ней).
// Списание: номер списания, номер подписки и сумма, подтверждённая API; нашего номера платежа нет, payload списания
// не читается. Статус подписки: номер подписки и состояние, без статуса платежа и номера списания, оплатой он
// не становится. Незнакомый статус доходит до ядра очищенным словом.
func TestVerifySubscriptionCallbacks(t *testing.T) {
	charge := core.GatewayEvent{ExternalID: docCharge, Subscription: docSub, Status: core.PayPaid, ExtAmount: 29900}
	state := func(s core.SubState) core.GatewayEvent { return core.GatewayEvent{Subscription: docSub, SubState: s} }
	cases := []struct {
		name string
		file string
		set  map[string]any
		want core.GatewayEvent
		err  bool
	}{
		{"списание", "callback_charge.json", nil, charge, false},
		{"списание с нашим payload", "callback_charge.json", map[string]any{"payload": "worker:7"}, charge, false},
		{"списание без даты следующего", "callback_charge.json", map[string]any{"nextChargeAt": nil}, charge, false},
		{"списание не прошло", "callback_charge.json", map[string]any{"status": "CANCELED"},
			core.GatewayEvent{ExternalID: docCharge, Subscription: docSub, Status: core.PayFailed, ExtAmount: 29900}, false},
		{"списание не прошло, ключи с большой буквы", "callback_charge_failed.json", nil,
			core.GatewayEvent{ExternalID: docCharge, Subscription: docSub, Status: core.PayFailed, ExtAmount: 10000}, false},
		{"подписка отменена", "callback_subscription.json", nil, state(core.SubStateCancelled), false},
		{"отменена, CANCELED", "callback_subscription.json", map[string]any{"status": "SUBSCRIPTION_CANCELED"},
			state(core.SubStateCancelled), false},
		{"привязка не удалась", "callback_subscription.json", map[string]any{"status": "SUBSCRIPTION_FAILED"},
			state(core.SubStateFailed), false},
		{"списание просрочено", "callback_subscription.json", map[string]any{"status": "SUBSCRIPTION_PAST_DUE"},
			state(core.SubStatePastDue), false},
		{"подписка активна", "callback_subscription.json", map[string]any{"status": "SUBSCRIPTION_ACTIVATED"},
			state(core.SubStateActivated), false},
		{"номер подписки только в id", "callback_subscription.json", map[string]any{"subscriptionId": nil},
			state(core.SubStateCancelled), false},
		{"незнакомый статус", "callback_subscription.json", map[string]any{"status": "SUBSCRIPTION_PAUSED"},
			state("paused"), false},
		{"статус с мусором", "callback_subscription.json", map[string]any{"status": "SUBSCRIPTION_Paused\n\"x=1\""},
			state("pausedx1"), false},
		{"пустой статус подписки", "callback_subscription.json", map[string]any{"status": "SUBSCRIPTION_"},
			state("unknown"), false},
		{"номера подписки разные", "callback_subscription.json", map[string]any{"subscriptionId": docCharge},
			core.GatewayEvent{}, true},
		{"без номера подписки", "callback_subscription.json", map[string]any{"id": nil, "subscriptionId": nil},
			core.GatewayEvent{}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			api, g := newAPI(t)
			api.confirm(docCharge, 29900)
			api.confirm(docSub, 29900) // статус подписки оплатой не становится, даже если API знает такой номер
			ev, err := g.Verify(callback(t, tc.file, tc.set))
			if (err != nil) != tc.err {
				t.Fatalf("ошибка: %v", err)
			}
			if !tc.err && ev != tc.want {
				t.Fatalf("событие %+v, ждали %+v", ev, tc.want)
			}
		})
	}
}

// Списание по подписке верится только API. API не знает списания: ошибка. API знает другую сумму: сумма -1,
// ядро отклонит её, какую бы сумму ни ждало: платежа под списание подписки у нас заранее нет, сверять не с чем.
func TestVerifySubscriptionChargeConfirmed(t *testing.T) {
	api, g := newAPI(t)
	if _, err := g.Verify(callback(t, "callback_charge.json", nil)); err == nil {
		t.Fatal("списание принято без подтверждения API")
	}
	api.confirm(docCharge, 100)
	ev, err := g.Verify(callback(t, "callback_charge.json", nil))
	if err != nil || ev.ExtAmount != -1 || ev.Status != core.PayPaid {
		t.Fatalf("сумма уведомления 299 ₽, в API 1 ₽: %+v (%v)", ev, err)
	}
}

// Сверка платежа подписки спрашивает GET /subscription/{id}: оплатой она не становится никогда. Видно только, что
// подписка не оформилась (Failed, отмена без списаний) или что списание было, а уведомления о нём нет.
func TestSubscriptionStatus(t *testing.T) {
	cases := []struct {
		name    string
		status  any
		success int
		want    core.PayStatus
		unseen  bool
	}{
		{"ждёт подтверждения", "PendingAgreement", 0, core.PayPending, false},
		{"активна без списаний", "Active", 0, core.PayPending, false},
		{"списание было", "Active", 1, core.PayPending, true},
		{"не оформилась", "Failed", 0, core.PayFailed, false},
		{"отменена до списания", "Cancelled", 0, core.PayFailed, false},
		{"отменена, Canceled", "Canceled", 0, core.PayFailed, false},
		{"отменена после списания", "Cancelled", 1, core.PayPending, true},
		{"просрочена после списания", "PastDue", 1, core.PayPending, true},
		{"незнакомый статус", "Paused", 0, core.PayPending, false},
		{"статус числом", 3, 0, core.PayPending, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			api, g := newAPI(t)
			api.subs["sub-x"] = map[string]any{"id": "sub-x", "status": tc.status, "customerEmail": "payer@example.com",
				"chargeMetrics": map[string]any{"chargesTotal": tc.success, "chargesSuccess": tc.success}}
			ev, err := g.Status(t.Context(), core.Payment{ID: 7, ExternalID: "sub-x", Amount: 29900, Recurring: true})
			if err != nil {
				t.Fatal(err)
			}
			want := core.GatewayEvent{ExternalID: "sub-x", Status: tc.want, ChargedUnseen: tc.unseen}
			if ev != want {
				t.Fatalf("сверка %+v, ждали %+v", ev, want)
			}
		})
	}
}

// Ответ из документации (testdata/subscription_get.json): одно успешное списание, уведомления не было.
// Подписки нет у кассы: ошибка, ядро спросит снова. Обычный платёж той же кассы сверяется по транзакции.
func TestSubscriptionStatusDoc(t *testing.T) {
	api, g := newAPI(t)
	var doc map[string]any
	if err := json.Unmarshal(fixture(t, "subscription_get.json"), &doc); err != nil {
		t.Fatal(err)
	}
	api.subs[docSub] = doc
	ev, err := g.Status(t.Context(), core.Payment{ID: 7, ExternalID: docSub, Recurring: true})
	if err != nil || !ev.ChargedUnseen || ev.Status != core.PayPending {
		t.Fatalf("сверка по примеру документации: %+v (%v)", ev, err)
	}
	if _, err := g.Status(t.Context(), core.Payment{ID: 8, ExternalID: "sub-unknown", Recurring: true}); err == nil {
		t.Fatal("сверка неизвестной подписки без ошибки")
	}
	api.confirm(docSub, 29900)
	if ev, err := g.Status(t.Context(), core.Payment{ID: 9, ExternalID: docSub}); err != nil || ev.Status != core.PayPaid {
		t.Fatalf("обычный платёж: %+v (%v)", ev, err)
	}
}

// Platega проходит общий набор кассы-подписки через настоящее ядро и обработчик вебхуков.
func TestSubscriberSuite(t *testing.T) {
	api, g := newAPI(t)
	hook := func(m map[string]any) *http.Request {
		body, _ := json.Marshal(m)
		return signedCallback(body)
	}
	gatewaytest.RunSubscriber(t, gatewaytest.SubCase{Gateway: g, Amount: 29900, Revoked: api.cancels,
		Charged: func(sub, charge string, ext int64) *http.Request {
			api.confirm(charge, ext)
			return hook(map[string]any{"id": charge, "amount": json.Number(pay.Rubles(ext)), "currency": "RUB",
				"status": "CONFIRMED", "paymentMethod": 6, "payload": "", "subscriptionId": sub})
		},
		Cancelled: func(sub string) *http.Request {
			return hook(map[string]any{"id": sub, "amount": 299, "currency": "RUB", "status": "SUBSCRIPTION_CANCELLED",
				"payload": "", "subscriptionId": sub})
		},
	})
}

// stateRe это вид состояния подписки, которое разбор отдаёт ядру.
var stateRe = regexp.MustCompile(`^[a-z0-9_]{1,32}$`)

// Подписанное уведомление любой формы не роняет разбор, а принятое событие держит правила: без подтверждения API
// (этот API пуст) нет ни оплаты, ни возврата; состояние подписки идёт с номером подписки и словом из [a-z0-9_],
// без статуса платежа и номеров; уведомление с номером подписки не несёт нашего номера платежа.
func FuzzVerifySigned(f *testing.F) {
	for _, name := range []string{"callback_charge.json", "callback_charge_failed.json", "callback_subscription.json"} {
		b, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			f.Fatal(err)
		}
		f.Add(b)
	}
	for _, s := range []string{`{"id":"x","status":"SUBSCRIPTION_","subscriptionId":"y"}`,
		`{"id":"x","status":"CONFIRMED","payload":"worker:7","subscriptionId":"s"}`,
		`{"id":"x","amount":"1e400","status":"CANCELED"}`, `{"status":"subscription_cancelled","id":"s"}`, `[]`, ``} {
		f.Add([]byte(s))
	}
	api := &fakeAPI{txs: map[string]map[string]any{}, subs: map[string]map[string]any{}}
	g := New(cfg{"platega.merchant_id": "shop", "platega.secret": "s3cret"}, "http://platega.test",
		&http.Client{Transport: inMemory{api}})
	f.Fuzz(func(t *testing.T, body []byte) {
		ev, err := g.Verify(signedCallback(body))
		switch {
		case err != nil:
		case ev.Status == core.PayPaid || ev.Status == core.PayRefunded:
			t.Fatalf("оплата или возврат без подтверждения API: %+v", ev)
		case ev.SubState != "" && (ev.Status != "" || ev.ExternalID != "" || ev.PaymentID != 0 || ev.Subscription == "" ||
			!stateRe.MatchString(string(ev.SubState))):
			t.Fatalf("состояние подписки не то: %+v", ev)
		case ev.SubState == "" && ev.Status == "":
			t.Fatalf("событие без статуса и без состояния подписки: %+v", ev)
		case ev.Subscription != "" && ev.PaymentID != 0:
			t.Fatalf("уведомление подписки с нашим номером платежа: %+v", ev)
		}
	})
}

// inMemory отдаёт ответы фейкового API без сети: fuzz шлёт сотни тысяч запросов, сокетов на них не хватит.
type inMemory struct{ h http.Handler }

func (m inMemory) RoundTrip(r *http.Request) (*http.Response, error) {
	w := httptest.NewRecorder()
	m.h.ServeHTTP(w, r)
	return w.Result(), nil
}

// Подписки Platega включаются настройкой platega.subscriptions: магазину их включает менеджер Platega, поэтому
// по умолчанию выключено, меняется через «Да» владельца и правится на экране касс, подсказка говорит про менеджера
// и пределы. Выключено: касса не оформляет подписку и запрос в неё не уходит; уже оформленные подписки по-прежнему
// отменяются и присылают списания.
func TestSubscriptionsSetting(t *testing.T) {
	var def settings.Def
	for _, d := range settings.Registry() {
		if d.Key == "platega.subscriptions" {
			def = d
		}
	}
	if def.Key == "" || def.Kind != settings.KindBool || def.Default != "false" || def.Group != "pay.platega" || def.Screen != settings.ScreenGateways {
		t.Fatalf("настройка подписок: %+v", def)
	}
	if !settings.NeedsConfirm(def.Key) {
		t.Fatal("подписки включаются без «Да» владельца")
	}
	for _, want := range []string{"менеджер Platega", "31 дня", "целыми рублями", "recurring.enabled"} {
		if !strings.Contains(def.Desc, want) {
			t.Errorf("в подсказке нет «%s»: %s", want, def.Desc)
		}
	}

	api, on := newAPI(t)
	inv, err := on.CreateSubscription(t.Context(), core.Payment{ID: 7, Amount: 29900, Buyer: tgBuyer, Description: subDesc}, 30)
	if err != nil {
		t.Fatal(err)
	}
	off := New(cfg{"platega.merchant_id": "shop", "platega.secret": "s3cret"}, api.url, nil)
	if off.Subscribes(30, 29900) {
		t.Fatal("подписка оформляется при выключенной настройке")
	}
	before := api.posts()
	if _, err := off.CreateSubscription(t.Context(), core.Payment{ID: 8, Amount: 29900, Buyer: tgBuyer, Description: subDesc}, 30); err == nil || api.posts() != before {
		t.Fatal("подписка ушла в кассу при выключенной настройке")
	}
	if err := off.Revoke(t.Context(), inv.ExternalID); err != nil {
		t.Fatalf("отмена оформленной подписки при выключенной настройке: %v", err)
	}
	api.confirm(docCharge, 29900)
	if ev, err := off.Verify(callback(t, "callback_charge.json", nil)); err != nil || ev.Status != core.PayPaid {
		t.Fatalf("списание по оформленной подписке при выключенной настройке: %+v (%v)", ev, err)
	}
}
