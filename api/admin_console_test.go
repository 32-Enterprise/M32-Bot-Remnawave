package api

import (
	"encoding/json"
	"testing"
	"time"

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

// «Нужно внимание» владельца: два платежа ждут кассу дольше часа, группа уведомлений не привязана, идут техработы.
// Помощник с правом абонентов этих сигналов не видит: у него всё в порядке, пустой список.
func TestAdminAttentionGolden(t *testing.T) {
	e := newAdminEnv(t)
	e.payment(3001, "manual", 25000)
	e.payment(3002, "manual", 15000)
	e.clock.Add(time.Hour)
	if err := e.cfg.Set("maintenance.on", "true"); err != nil {
		t.Fatal(err)
	}
	rec := e.get(e.owner, "/api/admin/attention")
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	golden(t, "admin_attention", rec.Body.Bytes())
	var at AdminAttention
	if err := json.Unmarshal(rec.Body.Bytes(), &at); err != nil || len(at.Items) != 3 || at.Items[0].Count != 2 || at.Items[0].Amount != 40000 {
		t.Errorf("сигналы владельца: %s (%v)", rec.Body, err)
	}

	cookie := e.helper(70, core.PermUsers)
	rec = e.get(cookie, "/api/admin/attention")
	if rec.Code != 200 {
		t.Fatalf("помощник: %d %s", rec.Code, rec.Body)
	}
	golden(t, "admin_attention_ok", rec.Body.Bytes())
}
