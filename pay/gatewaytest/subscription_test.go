package gatewaytest

import (
	"net/http"
	"testing"
)

// Набор кассы-подписки должен проходить на фейковой кассе: так мы проверяем сам набор.
func TestSubscriberSuiteOnFake(t *testing.T) {
	f := NewFakeSubscriber("s")
	RunSubscriber(t, SubCase{Gateway: f, Amount: 29900, Revoked: f.Revoked,
		Charged:   func(sub, charge string, ext int64) *http.Request { return f.HookCharge(0, charge, sub, ext) },
		Cancelled: func(sub string) *http.Request { return f.HookState(sub, "cancelled") },
	})
}
