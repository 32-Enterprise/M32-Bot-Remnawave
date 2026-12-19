package core_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

func newCampaign(t *testing.T, e *env, code string, percent int) core.Campaign {
	t.Helper()
	c, err := e.c.SaveCampaign(context.Background(), core.AsActor(owner), core.Campaign{Code: code, Name: "Кампания " + code, PartnerPercent: percent, Active: true})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestCampaignPinOnFirstEntry(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	blog := newCampaign(t, e, "blog1", 20)
	other := newCampaign(t, e, "tgads", 10)

	u, err := e.c.RegisterCampaign(ctx, 2002, "petr", "ru", "blog1")
	if err != nil || e.st.CampaignOf(u.ID) != blog.ID {
		t.Fatalf("новый абонент по c_blog1 закреплён за %d (%v), ждали %d", e.st.CampaignOf(u.ID), err, blog.ID)
	}
	// Повторный запуск по другой ссылке закрепление не меняет.
	if _, err := e.c.RegisterCampaign(ctx, 2002, "petr", "ru", "tgads"); err != nil {
		t.Fatal(err)
	}
	if e.st.CampaignOf(u.ID) != blog.ID {
		t.Fatalf("закрепление сменилось на %d", e.st.CampaignOf(u.ID))
	}
	// Старый абонент по ссылке кампании не закрепляется.
	if _, err := e.c.RegisterCampaign(ctx, e.user.TgID, "ivan", "ru", "blog1"); err != nil {
		t.Fatal(err)
	}
	if e.st.CampaignOf(e.user.ID) != 0 {
		t.Fatalf("старый абонент закреплён за %d", e.st.CampaignOf(e.user.ID))
	}
	_ = other
}

func TestCampaignCodeVariants(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	blog := newCampaign(t, e, "blog1", 20)
	off, err := e.c.SaveCampaign(ctx, core.AsActor(owner), core.Campaign{Code: "off", Name: "Выключена", Active: false})
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		tg   int64
		code string
		want int64
	}{
		{"регистр не важен", 3001, "BLOG1", blog.ID},
		{"неизвестный код", 3002, "nothing", 0},
		{"выключенная кампания", 3003, off.Code, 0},
		{"мусор", 3004, "<x>; DROP", 0},
		{"слишком длинный", 3005, "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", 0},
		{"пустой", 3006, "", 0},
	}
	for _, tc := range cases {
		u, err := e.c.RegisterCampaign(ctx, tc.tg, "u", "ru", tc.code)
		if err != nil || u.ID == 0 {
			t.Fatalf("%s: абонент не заведён: %v", tc.name, err)
		}
		if got := e.st.CampaignOf(u.ID); got != tc.want {
			t.Errorf("%s: закреплён за %d, ждали %d", tc.name, got, tc.want)
		}
	}
}

func TestCampaignReport(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	blog := newCampaign(t, e, "blog1", 20)
	// Два абонента кампании платят 6000 и 4000 рублей, чужой абонент платит мимо кампании.
	a, _ := e.c.RegisterCampaign(ctx, 2002, "a", "ru", "blog1")
	b, _ := e.c.RegisterCampaign(ctx, 2003, "b", "ru", "blog1")
	e.pay(t, a.ID, 600000)
	e.pay(t, b.ID, 400000)
	e.pay(t, e.user.ID, 900000)
	// Пробный период у одного из них.
	if _, err := e.c.Trial(ctx, a.ID); err != nil {
		t.Fatal(err)
	}
	// Ещё два запуска и один вход мимо кампании.
	_, _ = e.c.RegisterCampaign(ctx, 2002, "a", "ru", "blog1")
	_, _ = e.c.RegisterCampaign(ctx, 2002, "a", "ru", "")

	from := time.Date(2026, 1, 1, 0, 0, 0, 0, e.c.Location())
	rep, err := e.c.CampaignReport(ctx, core.AsActor(owner), blog.ID, from, from.AddDate(0, 0, 7))
	if err != nil {
		t.Fatal(err)
	}
	if rep.Hits != 3 || rep.New != 2 || rep.Trials != 1 || rep.Payments != 2 || rep.Revenue != 1000000 || rep.PartnerShare != 200000 {
		t.Fatalf("отчёт: %+v", rep)
	}
	// Период без этих событий пуст.
	later := from.AddDate(0, 0, 30)
	rep, err = e.c.CampaignReport(ctx, core.AsActor(owner), blog.ID, later, later.AddDate(0, 0, 7))
	if err != nil || rep.Hits+rep.New+rep.Trials+rep.Payments != 0 || rep.Revenue != 0 || rep.PartnerShare != 0 {
		t.Fatalf("пустой период: %+v %v", rep, err)
	}
}

// Запуск ночью по UTC попадает в день по часовому поясу сводки.
func TestCampaignHitsByLocalDay(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	blog := newCampaign(t, e, "blog1", 0)
	e.clock.Add(10*time.Hour + 30*time.Minute) // 22:30 UTC первого января это 01:30 второго по Москве
	if _, err := e.c.RegisterCampaign(ctx, 2002, "a", "ru", "blog1"); err != nil {
		t.Fatal(err)
	}
	loc := e.c.Location()
	first, second := time.Date(2026, 1, 1, 0, 0, 0, 0, loc), time.Date(2026, 1, 2, 0, 0, 0, 0, loc)
	r1, _ := e.c.CampaignReport(ctx, core.AsActor(owner), blog.ID, first, second)
	r2, _ := e.c.CampaignReport(ctx, core.AsActor(owner), blog.ID, second, second.AddDate(0, 0, 1))
	if r1.Hits != 0 || r2.Hits != 1 {
		t.Fatalf("первое января %d, второе %d запусков", r1.Hits, r2.Hits)
	}
}

// Период кончается после перехода на зимнее время: день конца периода считается по своему смещению, запуск
// следующего дня в отчёт не входит.
func TestCampaignHitsDST(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	if err := e.cfg.Set("summary.tz", "Europe/Berlin"); err != nil {
		t.Fatal(err)
	}
	blog := newCampaign(t, e, "blog1", 0)
	e.clock.Add(time.Date(2026, 10, 27, 10, 0, 0, 0, time.UTC).Sub(e.clock.Now()))
	if _, err := e.c.RegisterCampaign(ctx, 2002, "a", "ru", "blog1"); err != nil {
		t.Fatal(err)
	}
	from := time.Date(2026, 10, 20, 0, 0, 0, 0, e.c.Location())
	for i, want := range []int{0, 1} {
		start := from.AddDate(0, 0, i)
		rep, err := e.c.CampaignReport(ctx, core.AsActor(owner), blog.ID, start, start.AddDate(0, 0, 7))
		if err != nil || rep.Hits != want {
			t.Fatalf("с %s: %d запусков (%v), ждали %d", start.Format("02.01"), rep.Hits, err, want)
		}
	}
}

func TestCampaignPermissions(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	blog := newCampaign(t, e, "blog1", 20)
	helperWith(t, e, 50, core.PermUsers)
	helperWith(t, e, 51, core.PermStats)
	helperWith(t, e, 52, core.PermPromo)
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name string
		tg   int64
		read bool
		want error
	}{
		{"без прав: список", 50, true, core.ErrForbidden},
		{"статистика: список", 51, true, nil},
		{"чужой: список", 777, true, core.ErrForbidden},
		{"промокоды: создание", 52, false, nil},
		{"статистика: создание", 51, false, core.ErrForbidden},
		{"без прав: создание", 50, false, core.ErrForbidden},
	} {
		var err error
		if tc.read {
			_, err = e.c.Campaigns(ctx, core.AsActor(tc.tg))
			if err == nil {
				_, err = e.c.CampaignReport(ctx, core.AsActor(tc.tg), blog.ID, from, from.AddDate(0, 0, 1))
			}
		} else {
			_, err = e.c.SaveCampaign(ctx, core.AsActor(tc.tg), core.Campaign{Code: "x" + string(rune('a'+tc.tg%20)), Name: "Новая"})
		}
		if !errors.Is(err, tc.want) {
			t.Errorf("%s: %v, ждали %v", tc.name, err, tc.want)
		}
	}
}

func TestSaveCampaign(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	blog := newCampaign(t, e, "blog1", 20)
	if _, err := e.c.SaveCampaign(ctx, core.AsActor(owner), core.Campaign{Code: "BLOG1", Name: "Дубль"}); !errors.Is(err, core.ErrCampaignCode) {
		t.Errorf("дубль кода: %v", err)
	}
	for name, in := range map[string]core.Campaign{
		"пустое имя":     {Code: "ok1", Name: "  "},
		"доля больше":    {Code: "ok2", Name: "x", PartnerPercent: 101},
		"доля меньше":    {Code: "ok3", Name: "x", PartnerPercent: -1},
		"код с пробелом": {Code: "a b", Name: "x"},
		"код с _":        {Code: "a_b", Name: "x"},
		"пустой код":     {Name: "x"},
		"длинный код":    {Code: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", Name: "x"},
	} {
		if _, err := e.c.SaveCampaign(ctx, core.AsActor(owner), in); !errors.Is(err, core.ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
	// Правка меняет имя, долю и признак, но не код.
	got, err := e.c.SaveCampaign(ctx, core.AsActor(owner), core.Campaign{ID: blog.ID, Code: "changed", Name: "Новое имя", PartnerPercent: 35, Active: false})
	if err != nil || got.Code != "blog1" || got.Name != "Новое имя" || got.PartnerPercent != 35 || got.Active {
		t.Fatalf("после правки: %+v %v", got, err)
	}
	if _, err := e.c.SaveCampaign(ctx, core.AsActor(owner), core.Campaign{ID: 999, Name: "нет"}); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("чужой номер: %v", err)
	}
	// Выключенная кампания новых не закрепляет.
	u, _ := e.c.RegisterCampaign(ctx, 2002, "a", "ru", "blog1")
	if e.st.CampaignOf(u.ID) != 0 {
		t.Error("выключенная кампания закрепила абонента")
	}
	// Каждое сохранение пишется в журнал.
	var saved int
	for _, a := range e.st.Audit() {
		if a.Action == "campaign.save" {
			saved++
		}
	}
	if saved != 2 {
		t.Errorf("в журнале %d записей campaign.save, ждали 2", saved)
	}
}

func TestCampaignReportLimits(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	blog := newCampaign(t, e, "blog1", 20)
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if _, err := e.c.CampaignReport(ctx, core.AsActor(owner), blog.ID, from, from.AddDate(0, 0, 91)); !errors.Is(err, core.ErrPeriodTooLong) {
		t.Errorf("91 день: %v", err)
	}
	if _, err := e.c.CampaignReport(ctx, core.AsActor(owner), blog.ID, from, from); !errors.Is(err, core.ErrInvalid) {
		t.Errorf("пустой период: %v", err)
	}
	if _, err := e.c.CampaignReport(ctx, core.AsActor(owner), 999, from, from.AddDate(0, 0, 1)); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("нет кампании: %v", err)
	}
}

func TestGiftCodeFrom(t *testing.T) {
	const code = "abcdefghijklmnopqrstuvwxyz"
	for in, want := range map[string]string{
		code:                               code,
		"  " + code + "\n":                 code,
		"https://t.me/bot?start=g_" + code: code,
		"Держи подарок: https://t.me/bot?start=G_" + code + " ура": code,
		"мусор":      "мусор",
		"g_короткий": "g_короткий",
	} {
		if got := core.GiftCodeFrom(in); got != want {
			t.Errorf("%q: %q, ждали %q", in, got, want)
		}
	}
}

func TestGiftQuote(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
	e.topup(t, 10000)
	q, err := e.c.GiftQuote(ctx, e.user.ID, tr.ID, 30)
	if err != nil || q.Price != 25000 || q.Balance != 10000 || q.Missing != 15000 {
		t.Fatalf("недостача: %+v %v", q, err)
	}
	e.topup(t, 15000)
	if q, _ = e.c.GiftQuote(ctx, e.user.ID, tr.ID, 30); q.Missing != 0 {
		t.Fatalf("хватает: %+v", q)
	}
	if _, err := e.c.GiftQuote(ctx, e.user.ID, tr.ID, 31); !errors.Is(err, core.ErrNoPeriod) {
		t.Errorf("нет срока: %v", err)
	}
	if err := e.cfg.Set("gifts.enabled", "false"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.GiftQuote(ctx, e.user.ID, tr.ID, 30); !errors.Is(err, core.ErrGiftOff) {
		t.Errorf("выключено: %v", err)
	}
}
