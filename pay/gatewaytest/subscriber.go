package gatewaytest

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"

	"github.com/32-Enterprise/worker/core"
)

// FakeSubscriber это фейковая касса, у которой автоплатёж это подписка на стороне кассы: она сама списывает раз в период.
type FakeSubscriber struct {
	*Fake
	mu       sync.Mutex
	created  []int // периоды оформленных подписок
	revoked  []string
	RevokeOK bool
	// Limit это пределы подписки кассы (core.SubscriptionLimits): какой срок и сумму она оформит. nil: любые.
	Limit func(days int, amount int64) bool
}

func (f *FakeSubscriber) Subscribes(days int, amount int64) bool {
	return f.Limit == nil || f.Limit(days, amount)
}

// NewFakeSubscriber собирает кассу с ключом вебхука secret.
func NewFakeSubscriber(secret string) *FakeSubscriber {
	return &FakeSubscriber{Fake: &Fake{Secret: secret, Paid: map[string]bool{}}, RevokeOK: true}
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
	body, _ := json.Marshal(fakeHook{PaymentID: paymentID, ID: chargeID, Amount: amount, Status: "paid", Method: ref, Subscription: ref})
	r := httptest.NewRequest(http.MethodPost, "/pay/fake", strings.NewReader(string(body)))
	r.Header.Set("X-Signature", f.sign(body))
	return r
}
