package api

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Сводка за 7 дней: 250,50 ₽ против 100 ₽ прошлой недели дают +151%, абонент с подпиской, трое новых против одного.
func TestAdminOverviewGolden(t *testing.T) {
	e := newAdminEnv(t)
	pay := func(tg, amount int64) {
		p := e.payment(tg, "manual", amount)
		if err := e.c.ConfirmPayment(contextBG, e.c.ConsoleActor(), p.ID); err != nil {
			t.Fatal(err)
		}
	}
	e.clock.Add(-12 * 24 * time.Hour) // 20 декабря
	pay(3001, 10000)
	e.clock.Add(12 * 24 * time.Hour)
	pay(3002, 20000)
	pay(3003, 5050)
	e.subscriber(2001, "ivan")
	rec := e.get(e.owner, "/api/admin/overview?period=7d")
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	golden(t, "admin_overview", rec.Body.Bytes())
	var o AdminOverview
	if err := json.Unmarshal(rec.Body.Bytes(), &o); err != nil || o.RevenuePct == nil || *o.RevenuePct != 151 || o.Now.Revenue != 25050 ||
		o.From != "2025-12-26" || o.To != "2026-01-01" || o.PrevFrom != "2025-12-19" || o.PrevTo != "2025-12-25" || len(o.Days) != 7 {
		t.Errorf("сводка: %s (%v)", rec.Body, err)
	}
	for _, q := range []string{"", "?period=month"} {
		if rec := e.get(e.owner, "/api/admin/overview"+q); rec.Code != 400 || errCode(t, rec) != core.ErrInvalid.Code {
			t.Errorf("период %q: %d %s", q, rec.Code, rec.Body)
		}
	}
}

// Откуда пришли: кампания с названием, приглашение и без метки, без метки последним.
func TestAdminOverviewSources(t *testing.T) {
	e := newAdminEnv(t)
	if rec := e.post(e.owner, "/api/admin/campaigns", campaignBody); rec.Code != 200 {
		t.Fatalf("кампания: %d %s", rec.Code, rec.Body)
	}
	ivan := e.subscriber(2001, "ivan")
	if _, err := e.c.RegisterCampaign(contextBG, 2002, "petr", "ru", "blog1"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.RegisterRef(contextBG, 2003, "olga", "ru", ivan.RefCode); err != nil {
		t.Fatal(err)
	}
	rec := e.get(e.owner, "/api/admin/overview?period=today")
	var o AdminOverview
	if err := json.Unmarshal(rec.Body.Bytes(), &o); err != nil || rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	kinds := ""
	for _, s := range o.Sources {
		kinds += s.Kind + ":" + s.Name + " "
	}
	if kinds != "campaign:Блог про VPN referral: none: " || o.Sources[0].CampaignID == 0 || o.Sources[0].New != 1 {
		t.Errorf("источники: %s", rec.Body)
	}
}
