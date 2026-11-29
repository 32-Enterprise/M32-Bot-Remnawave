package gatewaytest

import (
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
	})
}
