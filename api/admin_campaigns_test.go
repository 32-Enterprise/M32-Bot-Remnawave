package api

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

const campaignBody = `{"code":"blog1","name":"Блог про VPN","partner_percent":20}`

func TestAdminCampaignsGolden(t *testing.T) {
	e := newAdminEnv(t)
	rec := e.post(e.owner, "/api/admin/campaigns", campaignBody)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"link":"https://t.me/test_bot?start=c_blog1"`) {
		t.Fatalf("создание: %d %s", rec.Code, rec.Body)
	}
	rec = e.get(e.owner, "/api/admin/campaigns")
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	golden(t, "admin_campaigns", rec.Body.Bytes())
	var list AdminCampaignList
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil || len(list.Items) != 1 {
		t.Fatal(err, rec.Body)
	}
	// Правка меняет имя, долю и признак, код остаётся.
	path := fmt.Sprintf("/api/admin/campaigns/%d", list.Items[0].ID)
	rec = e.post(e.owner, path, `{"code":"zzz","name":"Блог 2","partner_percent":30,"active":false}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"code":"blog1"`) || !strings.Contains(rec.Body.String(), `"partner_percent":30`) ||
		!strings.Contains(rec.Body.String(), `"active":false`) {
		t.Fatalf("правка: %d %s", rec.Code, rec.Body)
	}
	if rec = e.post(e.owner, "/api/admin/campaigns", campaignBody); rec.Code != 409 || errCode(t, rec) != core.ErrCampaignCode.Code {
		t.Errorf("дубль кода: %d %s", rec.Code, rec.Body)
	}
	if rec = e.post(e.owner, "/api/admin/campaigns", `{"code":"bad code","name":"x"}`); rec.Code != 400 {
		t.Errorf("плохой код: %d %s", rec.Code, rec.Body)
	}
}

func TestAdminCampaignReportGolden(t *testing.T) {
	e := newAdminEnv(t)
	rec := e.post(e.owner, "/api/admin/campaigns", campaignBody)
	if rec.Code != 200 {
		t.Fatal(rec.Body)
	}
	var camp AdminCampaign
	if err := json.Unmarshal(rec.Body.Bytes(), &camp); err != nil {
		t.Fatal(err)
	}
	// Абонент пришёл по ссылке и оплатил 10 000 ₽.
	u, err := e.c.RegisterCampaign(contextBG, 4001, "blogger_fan", "ru", "blog1")
	if err != nil {
		t.Fatal(err)
	}
	p, _, err := e.c.CreatePayment(contextBG, u.ID, "manual", 1000000)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.c.ConfirmPayment(contextBG, e.c.ConsoleActor(), p.ID); err != nil {
		t.Fatal(err)
	}
	rec = e.get(e.owner, fmt.Sprintf("/api/admin/campaigns/%d/report?from=2026-01-01&to=2026-01-07", camp.ID))
	if rec.Code != 200 {
		t.Fatalf("отчёт: %d %s", rec.Code, rec.Body)
	}
	golden(t, "admin_campaign_report", rec.Body.Bytes())
	for _, bad := range []string{"?from=вчера", "?from=2026-01-01&to=2026-06-01", "?from=2026-01-05&to=2026-01-01"} {
		rec = e.get(e.owner, fmt.Sprintf("/api/admin/campaigns/%d/report%s", camp.ID, bad))
		if rec.Code != 400 {
			t.Errorf("%s: %d %s", bad, rec.Code, rec.Body)
		}
	}
	if rec = e.get(e.owner, "/api/admin/campaigns/999/report"); rec.Code != 404 {
		t.Errorf("нет кампании: %d", rec.Code)
	}
}

func TestAdminCampaignPerms(t *testing.T) {
	e := newAdminEnv(t)
	viewer := e.helper(70, core.PermStats)
	editor := e.helper(71, core.PermPromo)
	if rec := e.get(viewer, "/api/admin/campaigns"); rec.Code != 200 {
		t.Errorf("статистика видит список: %d", rec.Code)
	}
	if rec := e.post(viewer, "/api/admin/campaigns", campaignBody); rec.Code != 403 {
		t.Errorf("статистика создаёт: %d", rec.Code)
	}
	if rec := e.post(editor, "/api/admin/campaigns", campaignBody); rec.Code != 200 {
		t.Errorf("промокоды создают: %d %s", rec.Code, rec.Body)
	}
	if rec := e.get(editor, "/api/admin/campaigns"); rec.Code != 403 {
		t.Errorf("промокоды видят отчёты: %d", rec.Code)
	}
}
