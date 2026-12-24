package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

func TestAdminUsersListGolden(t *testing.T) {
	e := newAdminEnv(t)
	e.subscriber(2001, "ivan")
	if _, err := e.c.Register(contextBG, 2002, "petr", "ru"); err != nil {
		t.Fatal(err)
	}
	rec := e.get(e.owner, "/api/admin/users")
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	golden(t, "admin_users_list", rec.Body.Bytes())

	rec = e.get(e.owner, "/api/admin/users?q=@iv&filter=active")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"ivan"`) || strings.Contains(rec.Body.String(), `"petr"`) {
		t.Errorf("поиск: %s", rec.Body)
	}
	rec = e.get(e.owner, "/api/admin/users?q=@zz")
	if !strings.Contains(rec.Body.String(), `"items":[]`) {
		t.Errorf("пустой список должен быть [], а не null: %s", rec.Body)
	}
	if rec = e.get(e.owner, "/api/admin/users?filter=чужой"); rec.Code != 400 {
		t.Errorf("неверный фильтр: %d", rec.Code)
	}
	if rec = e.get(e.owner, "/api/admin/users?cursor=abc"); rec.Code != 400 {
		t.Errorf("неверный курсор: %d", rec.Code)
	}
}

// Карточка пришедшего по ссылке кампании отдаёт её номер и название.
func TestAdminUserCardCampaign(t *testing.T) {
	e := newAdminEnv(t)
	if rec := e.post(e.owner, "/api/admin/campaigns", campaignBody); rec.Code != 200 {
		t.Fatalf("кампания: %d %s", rec.Code, rec.Body)
	}
	u, err := e.c.RegisterCampaign(contextBG, 2002, "petr", "ru", "blog1")
	if err != nil {
		t.Fatal(err)
	}
	rec := e.get(e.owner, fmt.Sprintf("/api/admin/users/%d", u.ID))
	var card AdminUserCard
	if err := json.Unmarshal(rec.Body.Bytes(), &card); err != nil || rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if card.CampaignID == 0 || card.Campaign != "Блог про VPN" {
		t.Errorf("кампания в карточке: %s", rec.Body)
	}
}

func TestAdminUserCardGolden(t *testing.T) {
	e := newAdminEnv(t)
	u := e.subscriber(2001, "ivan")
	rec := e.get(e.owner, fmt.Sprintf("/api/admin/users/%d", u.ID))
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	golden(t, "admin_user_card", rec.Body.Bytes())
	for _, leak := range []string{"sub_url", "panel_uuid", "ref_code", "pass"} {
		if strings.Contains(rec.Body.String(), leak) {
			t.Errorf("в карточке лишнее поле %q", leak)
		}
	}
	e.panel.SetDown(true)
	rec = e.get(e.owner, fmt.Sprintf("/api/admin/users/%d", u.ID))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"devices_ok":false`) {
		t.Errorf("панель лежит: %d %s", rec.Code, rec.Body)
	}
	if rec = e.get(e.owner, "/api/admin/users/9999"); rec.Code != 404 {
		t.Errorf("нет абонента: %d", rec.Code)
	}
	if rec = e.get(e.owner, "/api/admin/users/abc"); rec.Code != 400 {
		t.Errorf("плохой id: %d", rec.Code)
	}
}

func TestAdminUserActions(t *testing.T) {
	e := newAdminEnv(t)
	u := e.subscriber(2001, "ivan")
	base := fmt.Sprintf("/api/admin/users/%d", u.ID)
	before, _ := e.c.User(contextBG, u.ID)

	rec := e.post(e.owner, base+"/balance", `{"amount":10000,"comment":"компенсация","key":"adm-key-000000000001"}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), fmt.Sprintf(`"balance":%d`, before.Balance+10000)) {
		t.Fatalf("начисление: %d %s", rec.Code, rec.Body)
	}
	rec = e.post(e.owner, base+"/balance", `{"amount":10000,"comment":"","key":"adm-key-000000000002"}`)
	if rec.Code != 400 || errCode(t, rec) != core.ErrNeedComment.Code {
		t.Errorf("без комментария: %d %s", rec.Code, rec.Body)
	}
	if after, _ := e.c.User(contextBG, u.ID); after.Balance != before.Balance+10000 {
		t.Errorf("баланс изменился без комментария: %d", after.Balance)
	}
	rec = e.post(e.owner, base+"/balance", `{"amount":-99999999,"comment":"много","key":"adm-key-000000000003"}`)
	if rec.Code != 402 {
		t.Errorf("списание ниже нуля: %d", rec.Code)
	}

	subBefore, _ := e.c.Sub(contextBG, u.ID)
	rec = e.post(e.owner, base+"/days", `{"days":30,"key":"adm-key-000000000004"}`)
	subAfter, _ := e.c.Sub(contextBG, u.ID)
	if rec.Code != 200 || subAfter.ExpiresAt.Sub(subBefore.ExpiresAt) != 30*24*60*60*1e9 {
		t.Errorf("дни: %d %s", rec.Code, rec.Body)
	}
	if rec = e.post(e.owner, base+"/days", `{"days":0,"key":"adm-key-000000000005"}`); rec.Code != 400 {
		t.Errorf("ноль дней: %d", rec.Code)
	}

	if rec = e.post(e.owner, base+"/ban", `{"comment":"спам"}`); rec.Code != 200 {
		t.Errorf("бан: %d %s", rec.Code, rec.Body)
	}
	if b, _ := e.c.User(contextBG, u.ID); b.BannedAt.IsZero() {
		t.Errorf("не забанен")
	}
	if rec = e.post(e.owner, base+"/unban", `{"comment":"ошибка"}`); rec.Code != 200 {
		t.Errorf("разбан: %d", rec.Code)
	}

	if rec = e.post(e.owner, base+"/message", `{"text":"Проверили, всё работает"}`); rec.Code != 200 {
		t.Errorf("сообщение: %d %s", rec.Code, rec.Body)
	}
	if rec = e.post(e.owner, base+"/devices/reset", `{}`); rec.Code != 200 {
		t.Errorf("сброс устройств: %d %s", rec.Code, rec.Body)
	}
	if rec = e.post(e.owner, base+"/link/revoke", `{}`); rec.Code != 200 {
		t.Errorf("перевыпуск ссылки: %d %s", rec.Code, rec.Body)
	}
	if rec = e.post(e.owner, base+"/balance", `{"amount":1,"comment":"x","key":"adm-key-000000000006","лишнее":1}`); rec.Code != 400 {
		t.Errorf("неизвестное поле тела: %d", rec.Code)
	}
}

// Повтор запроса админки с тем же ключом не начисляет второй раз, без ключа запрос не проходит.
func TestAdminUserActionsRepeatKey(t *testing.T) {
	e := newAdminEnv(t)
	u := e.subscriber(2001, "ivan")
	base := fmt.Sprintf("/api/admin/users/%d", u.ID)
	before, _ := e.c.User(contextBG, u.ID)
	subBefore, _ := e.c.Sub(contextBG, u.ID)
	for range 2 {
		if rec := e.post(e.owner, base+"/balance", `{"amount":10000,"comment":"компенсация","key":"adm-repeat-00000001"}`); rec.Code != 200 {
			t.Fatalf("начисление: %d %s", rec.Code, rec.Body)
		}
		if rec := e.post(e.owner, base+"/days", `{"days":30,"key":"adm-repeat-00000002"}`); rec.Code != 200 {
			t.Fatalf("дни: %d %s", rec.Code, rec.Body)
		}
	}
	if after, _ := e.c.User(contextBG, u.ID); after.Balance != before.Balance+10000 {
		t.Errorf("повтор начислил второй раз: было %d, стало %d", before.Balance, after.Balance)
	}
	if subAfter, _ := e.c.Sub(contextBG, u.ID); subAfter.ExpiresAt.Sub(subBefore.ExpiresAt) != 30*24*time.Hour {
		t.Errorf("повтор выдал дни второй раз: %v", subAfter.ExpiresAt.Sub(subBefore.ExpiresAt))
	}
	for path, body := range map[string]string{"/balance": `{"amount":1,"comment":"x"}`, "/days": `{"days":1}`} {
		if rec := e.post(e.owner, base+path, body); rec.Code != 400 {
			t.Errorf("%s без ключа: %d %s", path, rec.Code, rec.Body)
		}
	}
}

// Форма с чужого сайта несёт cookie, но не X-Worker: изменение отклоняется.
func TestAdminUserActionNeedsOrigin(t *testing.T) {
	e := newAdminEnv(t)
	u := e.subscriber(2001, "ivan")
	before, _ := e.c.User(contextBG, u.ID)
	req := httpReq(e, http.MethodPost, fmt.Sprintf("/api/admin/users/%d/balance", u.ID), `amount=1000&comment=x`, e.owner)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := serve(e, req)
	if rec.Code != 403 {
		t.Fatalf("чужая форма: %d %s", rec.Code, rec.Body)
	}
	if after, _ := e.c.User(contextBG, u.ID); after.Balance != before.Balance {
		t.Errorf("баланс изменился")
	}
}

// Карточка показывает ждущую смену тарифа, докупленное и перенесённую из панели подписку.
func TestAdminUserCardExtrasGolden(t *testing.T) {
	e := newAdminEnv(t)
	u := e.subscriber(2001, "ivan")
	tr2, err := e.c.SaveTariff(contextBG, e.c.ConsoleActor(), core.Tariff{Name: "Год", Active: true, Squads: []string{"a"},
		Periods: []core.Period{{Days: 365, Price: 150000}}})

	if err != nil {
		t.Fatal(err)
	}
	sub, _ := e.c.Sub(contextBG, u.ID)
	sub.NextTariffID, sub.NextDays, sub.NextPrice = tr2.ID, 365, 150000
	sub.ExtraTrafficBytes, sub.ExtraTrafficUntil, sub.ExtraDevices = 10<<30, sub.ExpiresAt, 2
	e.st.SetSub(sub)
	rec := e.get(e.owner, fmt.Sprintf("/api/admin/users/%d", u.ID))
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	golden(t, "admin_user_card_extras", rec.Body.Bytes())
	var card AdminUserCard
	if err := json.Unmarshal(rec.Body.Bytes(), &card); err != nil || card.Sub == nil || card.Sub.NextTariff != "Год" || card.Sub.ExtraDevices != 2 || card.Sub.Imported {
		t.Errorf("%+v %v", card.Sub, err)
	}

	// Перенесённая подписка: пометка и лимиты из панели, даже без нашего тарифа.
	imp, err := e.c.Register(contextBG, 2002, "moved", "ru")
	if err != nil {
		t.Fatal(err)
	}
	e.st.SetSub(core.Subscription{UserID: imp.ID, Status: core.SubActive, PeriodDays: 30, ExpiresAt: adminT0.AddDate(0, 1, 0), CreatedAt: adminT0, UpdatedAt: adminT0,
		Imported: true, Own: core.PanelLimits{Username: "old_moved", TrafficBytes: 50 << 30, Devices: 3, Reset: "MONTH"}})
	rec = e.get(e.owner, fmt.Sprintf("/api/admin/users/%d", imp.ID))
	golden(t, "admin_user_card_imported", rec.Body.Bytes())
	if err := json.Unmarshal(rec.Body.Bytes(), &card); err != nil || !card.Sub.Imported || card.Sub.Own == nil ||
		card.Sub.TrafficBytes != 50<<30 || card.Sub.DeviceLimit != 3 || card.Sub.Own.Username != "old_moved" {
		t.Errorf("перенесённая: %+v %v", card.Sub, err)
	}
}

func TestAdminRecurringConsentAndDisable(t *testing.T) {
	e := newAdminEnv(t)
	u := e.subscriber(2001, "ivan")
	rec := e.get(e.owner, fmt.Sprintf("/api/admin/users/%d", u.ID))
	if !strings.Contains(rec.Body.String(), `"consents":[]`) {
		t.Fatalf("согласий нет, а в карточке не пустой список: %s", rec.Body)
	}
	if rec = e.do(e.owner, "POST", fmt.Sprintf("/api/admin/users/%d/recurring/off", u.ID), `{}`); rec.Code != 404 && rec.Code < 400 {
		t.Fatalf("отключение без согласия: %d %s", rec.Code, rec.Body)
	}
	e.consent(u.ID, "pm-admin-1")
	rec = e.get(e.owner, fmt.Sprintf("/api/admin/users/%d", u.ID))
	var card AdminUserCard
	if err := json.Unmarshal(rec.Body.Bytes(), &card); err != nil || len(card.Consents) != 1 {
		t.Fatalf("карточка: %v %s", err, rec.Body)
	}
	cv := card.Consents[0]
	if cv.Status != "active" || cv.Amount != 20000 || cv.Terms == "" || strings.Contains(rec.Body.String(), "pm-admin-1") || strings.Contains(rec.Body.String(), "enc1:") {
		t.Fatalf("согласие в карточке: %+v", cv)
	}
	golden(t, "admin_user_consent", mustJSON(t, cv))
	if rec = e.do(e.owner, "POST", fmt.Sprintf("/api/admin/users/%d/recurring/off", u.ID), `{}`); rec.Code != 200 {
		t.Fatalf("отключение: %d %s", rec.Code, rec.Body)
	}
	if got := e.rec.Revoked(); len(got) != 1 || got[0] != "pm-admin-1" {
		t.Fatalf("касса не получила отзыв: %v", got)
	}
	rec = e.get(e.owner, fmt.Sprintf("/api/admin/users/%d", u.ID))
	if !strings.Contains(rec.Body.String(), `"status":"revoked"`) || !strings.Contains(rec.Body.String(), "recurring.disable") {
		t.Fatalf("журнал согласий и действий: %s", rec.Body)
	}
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
