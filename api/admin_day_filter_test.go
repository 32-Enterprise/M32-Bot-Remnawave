package api

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

// moscowNight ставит пояс сводки Europe/Moscow и часы на 1 января 22:30 UTC: в Москве уже 2 января, 01:30.
func (e *adminEnv) moscowNight() {
	e.t.Helper()
	if err := e.cfg.Set("summary.tz", "Europe/Moscow"); err != nil {
		e.t.Fatal(err)
	}
	e.clock.Add(10*time.Hour + 30*time.Minute) // adminT0 это 1 января 12:00 UTC
}

// Даты «с» и «по» в «Платежах» это дни в поясе сводки, как на «Сводке»: платёж в 01:30 по Москве 2 января входит
// во 2 января, а платёж в 01:30 3 января нет.
func TestAdminPaymentsDayInOwnerZone(t *testing.T) {
	e := newAdminEnv(t)
	e.moscowNight()
	e.payment(3001, "manual", 10000)
	e.clock.Add(24 * time.Hour)
	e.payment(3002, "manual", 20000)
	e.owner = e.session(adminOwner, ownerPass)
	rec := e.get(e.owner, "/api/admin/payments?from=2026-01-02&to=2026-01-02")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"user3001"`) || strings.Contains(rec.Body.String(), `"user3002"`) {
		t.Fatalf("за 2 января: %d %s", rec.Code, rec.Body)
	}
}

// Даты «с» и «по» в «Журнале» тоже дни в поясе сводки.
func TestAuditDayFilterInSummaryTZ(t *testing.T) {
	ctx := context.Background()
	e := newAdminEnv(t)
	u := e.subscriber(2001, "ivan")
	e.moscowNight()
	for i, days := range []int{1, 2} {
		if _, _, err := e.c.GrantDaysOnce(ctx, e.c.ConsoleActor(), u.ID, days, fmt.Sprintf("adm-day-key-%08d", i)); err != nil {
			t.Fatal(err)
		}
		e.clock.Add(24 * time.Hour)
	}
	e.owner = e.session(adminOwner, ownerPass)
	rec := e.get(e.owner, "/api/admin/audit?from=2026-01-02&to=2026-01-02&action=sub.grant_days")
	var list AdminAuditList
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil || len(list.Items) != 1 || list.Items[0].Details["days"] != "1" {
		t.Fatalf("за 2 января: %d %s", rec.Code, rec.Body)
	}
}
