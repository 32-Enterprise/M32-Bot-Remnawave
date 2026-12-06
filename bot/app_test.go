package bot

import (
	"context"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

const appBtn = "▣ https://vpn.example/app/"

// Режим app: /start присылает одно Rich-сообщение с кнопкой Mini App, текстового меню нет.
func TestAppModeStart(t *testing.T) {
	e := newEnv(t)
	e.set(t, "bot.mode", "app", "app.name", "Kivic <VPN>")
	e.text(t, userTg, "/start")
	calls := e.api.take()
	if len(calls) != 1 {
		t.Fatalf("ждали одно сообщение, получили %d", len(calls))
	}
	golden(t, "app_screen", calls)
}

// Режим app: любой экран меню, старая кнопка раздела, команда раздела и «Меню» рисуют экран «Открыть приложение».
func TestAppModeMenuScreens(t *testing.T) {
	e := newEnv(t)
	e.start(t)
	e.set(t, "bot.mode", "app", "bot.custom", `[{"id":1,"text":"Правила","title":"Правила","body":"Текст"}]`)
	isApp := func(name, got string) {
		t.Helper()
		if !strings.Contains(got, appBtn) || strings.Contains(got, "Главное меню") {
			t.Errorf("%s: не экран app:\n%s", name, got)
		}
	}
	for _, act := range []string{"m", "sub", "buy", "bal", "ref", "promo", "gf", "lang", "con", "trial", "pg:1", "nope"} {
		e.press(t, userTg, 5, act)
		isApp(act, render(e.api.take()))
	}
	for _, cmd := range []string{"/start", "/buy", "/sub", "/balance", "/menu"} {
		e.text(t, userTg, cmd)
		isApp(cmd, render(e.api.take()))
	}
}

// Режим app: поддержка остаётся в боте, кнопка поддержки пропадает с выключенным разделом.
func TestAppModeSupport(t *testing.T) {
	e := newEnv(t)
	e.start(t)
	e.set(t, "bot.mode", "app")
	e.press(t, userTg, 5, "help")
	if got := render(e.api.take()); strings.Contains(got, appBtn) || !strings.Contains(got, "→ m]") {
		t.Errorf("поддержка в режиме app:\n%s", got)
	}
	e.set(t, "feature.support", "false")
	e.press(t, userTg, 5, "m")
	if got := render(e.api.take()); strings.Contains(got, "→ help") {
		t.Errorf("кнопка поддержки при выключенном разделе:\n%s", got)
	}
}

// Режим app: «Продлить» в напоминании открывает тарифы, «Назад» со сроков возвращает к ним же.
func TestAppModeNoticeButtons(t *testing.T) {
	e := newEnv(t)
	u := e.start(t)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 10000})
	e.set(t, "bot.mode", "app")
	if err := e.b.User(context.Background(), core.NotifyTask{UserID: u.ID, Key: "notify.remind", Vars: map[string]string{"days": "3", "date": "01.02.2026"}}); err != nil {
		t.Fatal(err)
	}
	got := render(e.api.take())
	if !strings.Contains(got, "→ buy:n]") {
		t.Fatalf("кнопка напоминания без метки:\n%s", got)
	}
	e.press(t, userTg, 5, "buy:n")
	if got := render(e.api.take()); !strings.Contains(got, "Месяц") || strings.Contains(got, appBtn) {
		t.Fatalf("«Продлить» в режиме app не открыл тарифы:\n%s", got)
	}
	e.press(t, userTg, 5, data("bt", tr.ID))
	got = render(e.api.take())
	if !strings.Contains(got, "→ buy:n]") {
		t.Fatalf("«Назад» со сроков ведёт мимо тарифов:\n%s", got)
	}
}

// Раздел Mini App выключен: бот остаётся текстовым, даже если режим app записан.
func TestAppModeNeedsFeature(t *testing.T) {
	e := newEnv(t)
	e.set(t, "bot.mode", "app", "feature.app", "false")
	e.text(t, userTg, "/start")
	if got := render(e.api.take()); strings.Contains(got, appBtn) || !strings.Contains(got, "Главное меню") {
		t.Errorf("при выключенном разделе:\n%s", got)
	}
}

// Превью «Оформления» показывает экран app и учитывает несохранённый режим.
func TestPreviewAppScreen(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	p, err := e.b.Preview(ctx, owner, "app", nil)
	if err != nil || len(p.Rows) == 0 || p.Rows[0][0].URL != "https://vpn.example/app/" {
		t.Fatalf("превью app: %+v %v", p, err)
	}
	p, err = e.b.Preview(ctx, owner, "sub", map[string]string{"bot.mode": "app"})
	if err != nil || len(p.Rows) == 0 || p.Rows[0][0].URL != "https://vpn.example/app/" {
		t.Fatalf("превью раздела в черновом режиме app: %+v %v", p, err)
	}
	p, err = e.b.Preview(ctx, owner, "menu", nil)
	if err != nil || len(p.Rows) == 0 || p.Rows[0][0].URL != "" {
		t.Fatalf("превью меню в режиме text: %+v %v", p, err)
	}
}
