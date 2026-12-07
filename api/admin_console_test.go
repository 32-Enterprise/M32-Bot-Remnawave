package api

import (
	"encoding/json"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Меню владельца: три платежа ждут ответа кассы, один абонент с подпиской, кассы включены из всех.
// Помощник с правом абонентов получает только число абонентов, остальные пункты null.
func TestAdminMenuGolden(t *testing.T) {
	e := newAdminEnv(t)
	e.subscriber(2001, "ivan")
	for tg := int64(3001); tg <= 3003; tg++ {
		e.payment(tg, "manual", 25000)
	}
	rec := e.get(e.owner, "/api/admin/menu")
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	golden(t, "admin_menu", rec.Body.Bytes())
	var m AdminMenu
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil || m.PendingPayments == nil || *m.PendingPayments != 3 {
		t.Errorf("у «Деньги» ждали 3: %s (%v)", rec.Body, err)
	}

	cookie := e.helper(70, core.PermUsers)
	rec = e.get(cookie, "/api/admin/menu")
	if rec.Code != 200 {
		t.Fatalf("помощник: %d %s", rec.Code, rec.Body)
	}
	golden(t, "admin_menu_helper", rec.Body.Bytes())
}
