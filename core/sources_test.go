package core_test

import (
	"context"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Откуда пришли новые за период: по кампании, по приглашению и без метки, у каждого источника подключились
// и оплатили. Без метки идёт последним, даже если там больше всех; при равенстве кампания раньше приглашения.
func TestOverviewSources(t *testing.T) {
	ctx := context.Background()
	e := newConsoleEnv(t)
	tiktok, err := e.c.SaveCampaign(ctx, core.AsActor(owner), core.Campaign{Code: "tiktok", Name: "TikTok", Active: true})
	if err != nil {
		t.Fatal(err)
	}
	blog, err := e.c.SaveCampaign(ctx, core.AsActor(owner), core.Campaign{Code: "blog", Name: "Блог", Active: true})
	if err != nil {
		t.Fatal(err)
	}
	e.clock.Add(time.Hour)
	// ivan из окружения пришёл без метки, ещё двое без метки. По TikTok двое: один подключился и оплатил.
	// По блогу один, по приглашению ivan один.
	for tg, code := range map[int64]string{3001: "tiktok", 3002: "tiktok", 3003: "blog"} {
		if _, err := e.c.RegisterCampaign(ctx, tg, "u", "ru", code); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := e.c.RegisterRef(ctx, 3004, "u", "ru", e.user.RefCode); err != nil {
		t.Fatal(err)
	}
	e.userOf(t, 3005)
	e.userOf(t, 3006)
	_, ref := e.panelSub(t, 3001, t0.AddDate(0, 1, 0))
	e.panel.Connect(ref, e.clock.Now())
	if _, err := e.c.MarkConnected(ctx); err != nil {
		t.Fatal(err)
	}
	p := e.pending(t, 3001, 10000)
	if err := e.c.ConfirmManual(ctx, core.AsActor(owner), p.ID); err != nil {
		t.Fatal(err)
	}

	o, err := e.c.Overview(ctx, core.AsActor(owner), core.PeriodToday)
	if err != nil {
		t.Fatal(err)
	}
	want := []core.Source{
		{CampaignID: tiktok.ID, Name: "TikTok", New: 2, Connected: 1, Paid: 1},
		{CampaignID: blog.ID, Name: "Блог", New: 1},
		{Referral: true, New: 1},
		{New: 3},
	}
	if len(o.Sources) != len(want) {
		t.Fatalf("источники: %+v", o.Sources)
	}
	for i := range want {
		if o.Sources[i] != want[i] {
			t.Errorf("источник %d: %+v, ждали %+v", i, o.Sources[i], want[i])
		}
	}
	// Назавтра никто не пришёл: источников нет, а не нулевые строки.
	e.clock.Add(24 * time.Hour)
	o, err = e.c.Overview(ctx, core.AsActor(owner), core.PeriodToday)
	if err != nil || len(o.Sources) != 0 {
		t.Errorf("пустой день: %+v %v", o.Sources, err)
	}
}
