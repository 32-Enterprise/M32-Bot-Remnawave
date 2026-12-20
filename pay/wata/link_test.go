package wata

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/pay"
	"github.com/32-Enterprise/worker/pay/gatewaytest"
)

func newLinkAPI(t *testing.T) (*fakeAPI, *Gateway) {
	t.Helper()
	api := &fakeAPI{t: t}
	api.key.Store(newKey(t))
	srv := httptest.NewServer(api)
	t.Cleanup(srv.Close)
	return api, New(cfg{"wata.token": "tok3n"}, srv.URL, srv.Client())
}

func setString(p interface{ Store(*string) }, s string) { p.Store(&s) }

// Оплата под нашим номером заказа, но по другой платёжной ссылке, к платежу не относится: сверка её не засчитывает.
// Оплата по нашей ссылке засчитывается, даже если в ответе есть и оплата по другой.
func TestStatusOtherLink(t *testing.T) {
	api, g := newLinkAPI(t)
	api.paid.Store(5)
	api.amount.Store(30000)
	setString(&api.link, "old-link")
	ev, err := g.Status(t.Context(), core.Payment{ID: 5, ExternalID: "link-5", ExtAmount: 30000})
	if ev.Status == core.PayPaid || !errors.Is(err, pay.ErrOtherInvoice) {
		t.Fatalf("оплата по другой ссылке засчитана: %+v %v", ev, err)
	}
	setString(&api.txFile, "transactions_two_links.json")
	setString(&api.link, "link-5")
	ev, err = g.Status(t.Context(), core.Payment{ID: 5, ExternalID: "link-5", ExtAmount: 30000})
	if err != nil || ev.Status != core.PayPaid || ev.ExternalID != "link-5" || ev.ExtAmount != 30000 {
		t.Fatalf("оплата по нашей ссылке рядом с другой: %+v %v", ev, err)
	}
}

// Ядро со сверкой, проверкой из кабинета и вебхуком: оплата другой ссылки с тем же номером заказа не пополняет
// баланс, платёж ждёт и в срок истекает. Оплата по ссылке самого платежа зачисляется.
func TestCoreOtherLink(t *testing.T) {
	ctx := t.Context()
	api, g := newLinkAPI(t)
	e := gatewaytest.NewEnv(t, g)
	p, _, err := e.Core.CreatePayment(ctx, e.User.ID, "wata", 30000)
	if err != nil {
		t.Fatal(err)
	}
	api.paid.Store(p.ID)
	api.amount.Store(30000)
	setString(&api.link, "old-link")
	if _, err := e.Core.MyPayment(ctx, e.User.ID, p.ID); err != nil {
		t.Fatal(err)
	}
	e.Clock.Add(2 * time.Minute)
	if _, err := e.Core.ReconcilePayments(ctx); err != nil {
		t.Fatal(err)
	}
	body := sample(t, "webhook_paid.json", p.ID, 30000) // вебхук без номера ссылки
	if code := e.Post(hookReq(body, sign(t, api.key.Load(), body))).Code; code == http.StatusOK {
		t.Fatalf("вебхук без ссылки принят по оплате другой ссылки: код %d", code)
	}
	if b, st := e.Balance(t), e.Store.Payment(p.ID).Status; b != 0 || st != core.PayPending {
		t.Fatalf("оплата другой ссылки: баланс %d, платёж %s", b, st)
	}
	if slices.Contains(e.NotifyKeys(t), "notify.topup") {
		t.Fatalf("абоненту ушло «Баланс пополнен»: %v", e.NotifyKeys(t))
	}
	e.Clock.Add(25 * time.Hour)
	if _, err := e.Core.ReconcilePayments(ctx); err != nil {
		t.Fatal(err)
	}
	if st := e.Store.Payment(p.ID).Status; st != core.PayExpired {
		t.Fatalf("неоплаченный счёт не истёк: %s", st)
	}

	q, _, err := e.Core.CreatePayment(ctx, e.User.ID, "wata", 30000)
	if err != nil {
		t.Fatal(err)
	}
	api.paid.Store(q.ID)
	setString(&api.txFile, "transactions_two_links.json")
	setString(&api.link, e.Store.Payment(q.ID).ExternalID)
	body = strings.Replace(sample(t, "webhook_paid.json", q.ID, 30000), `"orderId"`,
		`"paymentLinkId":"`+e.Store.Payment(q.ID).ExternalID+`","orderId"`, 1)
	if code := e.Post(hookReq(body, sign(t, api.key.Load(), body))).Code; code != http.StatusOK {
		t.Fatalf("вебхук по ссылке платежа: код %d", code)
	}
	if b := e.Balance(t); b != 30000 {
		t.Fatalf("оплата по ссылке платежа: баланс %d, ждали 30000", b)
	}
}
