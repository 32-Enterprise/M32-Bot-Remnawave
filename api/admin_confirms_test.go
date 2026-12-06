package api

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Действие, которое ждёт «Да», отдаёт номер и срок заявки из ядра. Админ видит свои заявки со статусом,
// после «Да» статус yes, чужих заявок не видит.
func TestAdminConfirms(t *testing.T) {
	e := newAdminEnv(t)
	rec := e.post(e.owner, "/api/admin/team/add", `{"tg_id":71,"password":"helper password 1","perms":["users"]}`)
	golden(t, "admin_pending", rec.Body.Bytes())
	var res AdminSettingResult
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil || rec.Code != 200 || res.ExpiresAt == nil {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	golden(t, "admin_confirms", e.get(e.owner, "/api/admin/confirms").Body.Bytes())
	if err := e.c.AnswerConfirm(context.Background(), res.ConfirmID, adminOwner, true); err != nil {
		t.Fatal(err)
	}
	var list AdminConfirmList
	if err := json.Unmarshal(e.get(e.owner, "/api/admin/confirms").Body.Bytes(), &list); err != nil ||
		len(list.Items) != 1 || list.Items[0].Status != core.ConfirmYes || list.Items[0].AnsweredAt == nil {
		t.Fatalf("после «Да»: %+v %v", list, err)
	}
	helper := e.helper(72, core.PermStats)
	if body := e.get(helper, "/api/admin/confirms").Body.String(); body != `{"items":[]}`+"\n" {
		t.Fatalf("помощник видит чужие заявки: %s", body)
	}
}
