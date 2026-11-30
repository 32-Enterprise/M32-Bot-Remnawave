package gatewaytest

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/32-Enterprise/worker/core"
)

// Charge это одно списание, которое приняла фейковая касса.
type Charge struct {
	Method    string
	PaymentID int64
	Amount    int64
	Key       string
}

// FakeRecurrer это фейковая касса с автоплатежом: списывает по способу, помнит ключи идемпотентности и отзывы.
// Она нужна тестам ядра и общему набору для касс с автоплатежом.
type FakeRecurrer struct {
	*Fake
	mu       sync.Mutex
	charges  []Charge
	byKey    map[string]core.ChargeResult
	Decline  map[string]bool // способы, по которым касса отказывает
	Down     bool            // касса не отвечает на списание
	revoked  []string
	RevokeOK bool // false: Revoke возвращает ошибку
	// LoseResponse: касса списывает, но ответ теряется (таймаут): номер платежа и ошибка.
	LoseResponse bool
	// NoDedupe: касса не помнит ключи и спишет заново на каждый вызов.
	NoDedupe bool
	calls    int
}

// NewFakeRecurrer собирает кассу с ключом вебхука secret.
func NewFakeRecurrer(secret string) *FakeRecurrer {
	return &FakeRecurrer{Fake: &Fake{Secret: secret, Paid: map[string]bool{}}, byKey: map[string]core.ChargeResult{},
		Decline: map[string]bool{}, RevokeOK: true}
}

func (f *FakeRecurrer) CreateSaving(ctx context.Context, p core.Payment) (core.Invoice, error) {
	return f.Create(ctx, p)
}

// Allow это проверки ядра, которые разрешают списание: для тестов касс без ядра.
var Allow = core.ChargeHooks{
	Allowed:   func() (bool, error) { return true, nil },
	RecordExt: func(string) error { return nil },
}

func (f *FakeRecurrer) Charge(_ context.Context, method string, p core.Payment, key string, hooks core.ChargeHooks) (core.ChargeResult, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Down {
		return core.ChargeResult{}, errors.New("касса недоступна")
	}
	if method == "" || key == "" {
		return core.ChargeResult{}, errors.New("нет способа оплаты или ключа списания")
	}
	if allowed, err := hooks.Allow(); err != nil {
		return core.ChargeResult{}, err
	} else if !allowed {
		return core.ChargeResult{Declined: true, Reason: core.ConsentOff}, nil
	}
	key0 := key
	key += "|" + method
	f.calls++
	if res, ok := f.byKey[key]; ok && !f.NoDedupe {
		return res, nil // повтор с тем же ключом не списывает второй раз
	}
	res := core.ChargeResult{ExternalID: fmt.Sprintf("fake-ch-%d", len(f.charges)+1)}
	if f.Decline[method] {
		res = core.ChargeResult{Declined: true, Reason: "insufficient_funds"}
	} else {
		f.charges = append(f.charges, Charge{Method: method, PaymentID: p.ID, Amount: p.Amount, Key: key0})
	}
	f.byKey[key] = res
	if f.LoseResponse {
		return core.ChargeResult{ExternalID: res.ExternalID}, errors.New("ответ потерян")
	}
	return res, nil
}

func (f *FakeRecurrer) Revoke(_ context.Context, method string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.RevokeOK {
		return errors.New("касса недоступна")
	}
	f.revoked = append(f.revoked, method)
	return nil
}

// Charges отдаёт принятые списания.
func (f *FakeRecurrer) Charges() []Charge {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]Charge(nil), f.charges...)
}

// Revoked отдаёт способы, отозванные у кассы.
func (f *FakeRecurrer) Revoked() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.revoked...)
}

// Calls отдаёт, сколько раз ядро обратилось к кассе за списанием, включая отказы и потерянные ответы.
func (f *FakeRecurrer) Calls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}
