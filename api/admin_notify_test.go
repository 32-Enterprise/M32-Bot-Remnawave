package api

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestAdminNotifications(t *testing.T) {
	e := newAdminEnv(t)
	rec := e.get(e.owner, "/api/admin/notifications")
	var n AdminNotify
	if err := json.Unmarshal(rec.Body.Bytes(), &n); err != nil || n.Bound || len(n.Topics) != 7 {
		t.Fatalf("до привязки: %+v %s", n, rec.Body)
	}

	rec = e.post(e.owner, "/api/admin/notifications/code", `{}`)
	var code AdminChatCode
	if err := json.Unmarshal(rec.Body.Bytes(), &code); err != nil || len(code.Code) < 8 {
		t.Fatalf("код: %s", rec.Body)
	}
	// Ссылка подключения в один клик: Telegram предлагает выбрать группу и сразу просит права на темы, удаление и закреп.
	if want := "https://t.me/test_bot?startgroup=" + code.Code + "&admin=manage_topics+delete_messages+pin_messages"; code.Link != want {
		t.Errorf("ссылка: %q, ждали %q", code.Link, want)
	}
	// Владелец прислал код в группу: бот зовёт BindChat.
	if err := e.c.BindChat(contextBG, e.c.ConsoleActor(), -100500, code.Code); err != nil {
		t.Fatal(err)
	}
	rec = e.get(e.owner, "/api/admin/notifications")
	golden(t, "admin_notifications", rec.Body.Bytes())
	if err := json.Unmarshal(rec.Body.Bytes(), &n); err != nil || !n.Bound || len(n.Topics) != 7 {
		t.Fatalf("после привязки: %+v", n)
	}
	for _, tp := range n.Topics {
		if tp.ID == "security" && (!tp.Locked || !tp.Enabled) {
			t.Errorf("тема безопасности: %+v", tp)
		}
		if tp.ID != "security" && tp.Locked {
			t.Errorf("у темы %s не должно быть замка", tp.ID)
		}
	}

	// Тему включают и выключают настройкой, безопасность выключить нельзя.
	if rec = e.post(e.owner, "/api/admin/settings/set", `{"key":"notify.payments","value":"false"}`); rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if !strings.Contains(e.get(e.owner, "/api/admin/notifications").Body.String(), `"id":"payments","title":"ru:topic.payments","enabled":false`) {
		t.Errorf("тема не выключилась")
	}
	if rec = e.post(e.owner, "/api/admin/settings/set", `{"key":"notify.security","value":"false"}`); rec.Code != 400 {
		t.Errorf("безопасность выключилась: %d", rec.Code)
	}
}

func TestAdminMaintenance(t *testing.T) {
	e := newAdminEnv(t)
	rec := e.post(e.owner, "/api/admin/maintenance", `{"on":true,"text":"Работы до 15:00"}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"on":true`) || !strings.Contains(rec.Body.String(), `"pending":true`) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	// Текст о работах видят все абоненты: он меняется после «Да» владельца.
	var out AdminMaintenance
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || out.ConfirmID == 0 || out.Text == "Работы до 15:00" {
		t.Fatalf("текст без «Да»: %+v %v", out, err)
	}
	if err := e.c.AnswerConfirm(t.Context(), out.ConfirmID, adminOwner, true); err != nil {
		t.Fatal(err)
	}
	golden(t, "admin_maintenance", e.get(e.owner, "/api/admin/maintenance").Body.Bytes())
	if !e.c.Maintenance() {
		t.Error("ядро не знает о техработах")
	}
	if rec = e.post(e.owner, "/api/admin/maintenance", `{"on":false,"text":""}`); !strings.Contains(rec.Body.String(), `"on":false`) {
		t.Errorf("%s", rec.Body)
	}
}

// Состояние группы: группа, темы с номерами и права бота; «Проверить» тему не чаще раза в 5 секунд,
// «Пересоздать темы» и «Отвязать».
func TestAdminNotifyGroup(t *testing.T) {
	e := newAdminEnv(t)
	code, err := e.c.NewChatCode(contextBG, e.c.ConsoleActor())
	if err != nil {
		t.Fatal(err)
	}
	if err := e.c.BindChat(contextBG, e.c.ConsoleActor(), -100500, code); err != nil {
		t.Fatal(err)
	}
	if err := e.c.SetChatTopics(contextBG, map[string]int64{"payments": 11, "trials": 12}); err != nil {
		t.Fatal(err)
	}
	rec := e.get(e.owner, "/api/admin/notifications")
	golden(t, "admin_notify_group", rec.Body.Bytes())
	var n AdminNotify
	if err := json.Unmarshal(rec.Body.Bytes(), &n); err != nil || n.Group == nil || n.Group.ID != -100500 || n.Group.Title != "Админы" ||
		!n.Group.Rights.ManageTopics || n.Topics[0].Thread != 11 {
		t.Fatalf("группа: %s", rec.Body)
	}

	check := func(topic string) (int, AdminTopicCheck) {
		rec := e.post(e.owner, "/api/admin/notifications/check", `{"topic":"`+topic+`"}`)
		var out AdminTopicCheck
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return rec.Code, out
	}
	if code, out := check("payments"); code != 200 || !out.Delivered || e.group.probes != 1 {
		t.Fatalf("проверка: %d %+v", code, out)
	}
	if code, _ := check("payments"); code != 429 {
		t.Errorf("вторая проверка сразу: %d", code)
	}
	e.clock.Add(5 * time.Second)
	e.group.gone[11] = true
	if code, out := check("payments"); code != 200 || out.Delivered {
		t.Errorf("удалённая тема: %d %+v", code, out)
	}
	e.clock.Add(5 * time.Second)
	if code, _ := check("nope"); code != 400 {
		t.Errorf("чужая тема: %d", code)
	}

	rec = e.post(e.owner, "/api/admin/notifications/topics", `{}`)
	// Удалённая «Платежи» создаётся заново, живая «Пробные» (12) остаётся, несозданные создаются.
	if err := json.Unmarshal(rec.Body.Bytes(), &n); err != nil || rec.Code != 200 || n.Topics[0].Thread != 201 ||
		n.Topics[1].Thread != 12 || n.Topics[6].Thread != 206 {
		t.Fatalf("пересоздать темы: %d %s", rec.Code, rec.Body)
	}

	rec = e.post(e.owner, "/api/admin/notifications/unbind", `{}`)
	if err := json.Unmarshal(rec.Body.Bytes(), &n); err != nil || rec.Code != 200 || n.Bound || n.Group != nil {
		t.Fatalf("отвязать: %d %s", rec.Code, rec.Body)
	}
	if rec = e.post(e.owner, "/api/admin/notifications/unbind", `{}`); rec.Code != 404 {
		t.Errorf("отвязать без группы: %d", rec.Code)
	}
}
