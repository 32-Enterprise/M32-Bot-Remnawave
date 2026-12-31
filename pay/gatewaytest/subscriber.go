package gatewaytest

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// FakeSubscriber это фейковая касса, у которой автоплатёж это подписка на стороне кассы: она сама списывает раз в период.
type FakeSubscriber struct {
	*Fake
	mu       sync.Mutex
	created  []int // периоды оформленных подписок
	revoked  []string
	asked    []time.Time // моменты, с которых ядро спрашивало о списаниях (ChargedSince)
	RevokeOK bool
	// CheckDown: касса не отвечает на вопрос о списаниях по подписке (ChargedSince отдаёт ошибку).
	CheckDown bool
	// Limit это пределы подписки кассы (core.SubscriptionLimits): какой срок и сумму она оформит. nil: любые.
	Limit func(days int, amount int64) bool
	// Sub это ответ сверки платежа подписки по номеру подписки, как у кассы, которая на сверку отдаёт состояние
	// подписки, а не платежа. Номера нет: сверка как у Fake.
	Sub map[string]core.GatewayEvent
}

func (f *FakeSubscriber) Subscribes(days int, amount int64) bool {
	return f.Limit == nil || f.Limit(days, amount)
}

// NewFakeSubscriber собирает кассу с ключом вебхука secret.
func NewFakeSubscriber(secret string) *FakeSubscriber {
	return &FakeSubscriber{Fake: &Fake{Secret: secret, Paid: map[string]bool{}}, RevokeOK: true, Sub: map[string]core.GatewayEvent{}}
}

// Status отвечает на сверку платежа подписки из Sub, остальных платежей как Fake.
func (f *FakeSubscriber) Status(ctx context.Context, p core.Payment) (core.GatewayEvent, error) {
	if ev, ok := f.Sub[p.ExternalID]; ok {
		ev.ExternalID = p.ExternalID
		return ev, nil
	}
	return f.Fake.Status(ctx, p)
}

func (f *FakeSubscriber) CreateSubscription(ctx context.Context, p core.Payment, days int) (core.Invoice, error) {
	f.mu.Lock()
	f.created = append(f.created, days)
	f.mu.Unlock()
	return f.Create(ctx, p)
}

func (f *FakeSubscriber) Revoke(_ context.Context, ref string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.RevokeOK {
		return fmt.Errorf("касса недоступна")
	}
	f.revoked = append(f.revoked, ref)
	return nil
}

// ChargedSince отвечает из Sub: списание без уведомления (ChargedUnseen или оплачено) значит «да», момент since
// не сравнивается, а запоминается (Asked). С CheckDown отвечает ошибкой.
func (f *FakeSubscriber) ChargedSince(_ context.Context, ref string, since time.Time) (bool, error) {
	f.mu.Lock()
	f.asked = append(f.asked, since)
	down := f.CheckDown
	f.mu.Unlock()
	if down {
		return false, fmt.Errorf("касса недоступна")
	}
	ev := f.Sub[ref]
	return ev.ChargedUnseen || ev.Status == core.PayPaid, nil
}

// Asked отдаёт моменты, с которых ядро спрашивало о списаниях по подпискам.
func (f *FakeSubscriber) Asked() []time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]time.Time(nil), f.asked...)
}

// Revoked отдаёт отменённые подписки.
func (f *FakeSubscriber) Revoked() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.revoked...)
}

// Created отдаёт периоды оформленных подписок.
func (f *FakeSubscriber) Created() []int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]int(nil), f.created...)
}

// HookCharge собирает подписанный вебхук списания по подписке: номер списания, номер подписки и сумма.
// paymentID 0 значит списание без нашего платежа: очередной период или первый, если номер подписки это номер платежа
// в кассе (касса выдала его при оформлении).
func (f *FakeSubscriber) HookCharge(paymentID int64, chargeID, ref string, amount int64) *http.Request {
	return f.signed(fakeHook{PaymentID: paymentID, ID: chargeID, Amount: amount, Status: "paid", Method: ref, Subscription: ref})
}

// HookState собирает подписанный вебхук о перемене у подписки ref (state: cancelled, failed, past_due, activated
// или незнакомое кассе слово). Номеров платежа и списания в нём нет.
func (f *FakeSubscriber) HookState(ref, state string) *http.Request {
	return f.signed(fakeHook{Subscription: ref, SubState: state})
}

func (f *FakeSubscriber) signed(h fakeHook) *http.Request {
	body, _ := json.Marshal(h)
	r := httptest.NewRequest(http.MethodPost, "/pay/fake", strings.NewReader(string(body)))
	r.Header.Set("X-Signature", f.sign(body))
	return r
}
