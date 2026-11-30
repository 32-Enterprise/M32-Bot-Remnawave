package gatewaytest

import (
	"context"
	"net/http"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Набор должен проходить на фейковой кассе: так мы проверяем сам набор.
func TestRecurringSuiteOnFake(t *testing.T) {
	f := NewFakeRecurrer("s")
	f.Decline["declined-method"] = true
	RunRecurring(t, RecurCase{
		Gateway: f, Amount: 25000, Method: "pm-1", Declined: "declined-method",
		Saved: func(p core.Payment, ext int64, method string) *http.Request { return f.HookMethod(p, ext, method) },
		Charged: func(p core.Payment, ext int64) *http.Request {
			return f.Hook(p, ext, false)
		},
		Charges: func() int { return len(f.Charges()) },
	})
}

// careless это касса, которая не спрашивает ядро: списывает всегда, как будто проверки разрешили.
type careless struct{ *FakeRecurrer }

func (c careless) Charge(ctx context.Context, method string, p core.Payment, key string, _ core.ChargeHooks) (core.ChargeResult, error) {
	if key == "" {
		key = "careless"
	}
	return c.FakeRecurrer.Charge(ctx, method, p, key, Allow)
}

// Набор ловит кассу, которая списывает без разрешения ядра: каждая проверка без разрешения падает.
func TestChargeGuardsCatchCarelessGateway(t *testing.T) {
	f := NewFakeRecurrer("s")
	tc := RecurCase{Gateway: careless{f}, Amount: 25000, Method: "pm-1", NoIdempotency: true,
		Charges: func() int { return len(f.Charges()) }}
	for _, c := range chargeGuardCases(tc) {
		if c.run(tc) == "" {
			t.Errorf("%s: касса без проверки ядра прошла набор", c.name)
		}
	}
}
