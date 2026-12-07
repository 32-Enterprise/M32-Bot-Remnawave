package api

import (
	"context"
	"encoding/json"
	"fmt"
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

// Действие после «Да» не выполнилось: заявка отдаётся со статусом failed, кодом и текстом ошибки, без подробностей.
func TestAdminConfirmFailed(t *testing.T) {
	e := newAdminEnv(t)
	got := confirmOf(core.ConfirmState{ID: 5, Kind: "bot_token", Status: core.ConfirmFailed,
		Err: fmt.Errorf("вебхук: %w", core.ErrBadToken)}, e.s.deps.Text)
	if got.Status != core.ConfirmFailed || got.Error == nil || got.Error.Code != core.ErrBadToken.Code || got.Error.Text == "" {
		t.Fatalf("сбой не виден: %+v", got)
	}
	if ok := confirmOf(core.ConfirmState{ID: 6, Status: core.ConfirmYes}, e.s.deps.Text); ok.Error != nil {
		t.Fatalf("у удачной заявки ошибка: %+v", ok.Error)
	}
}
