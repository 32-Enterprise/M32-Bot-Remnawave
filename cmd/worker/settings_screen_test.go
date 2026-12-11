package main

import (
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/settings"
)

// У каждой настройки, которую правят на своём экране, есть экран-владелец: «Настройки» её не показывают.
// Контакт поддержки, приложения подключения, токен бота и связь со своим сайтом правят в самих «Настройках»
// (экран settings).
// Проверка идёт по всем кассам, подключённым к процессу.
func TestSettingScreens(t *testing.T) {
	reg := settings.Registry()
	gateways := map[string]bool{}
	for _, d := range reg {
		if name, ok := strings.CutSuffix(d.Key, ".enabled"); ok && d.Group == "pay."+name {
			gateways[name] = true
		}
	}
	if len(gateways) < 20 {
		t.Fatalf("касс в реестре %d: пакеты касс не подключены к тесту", len(gateways))
	}
	named := map[string]string{
		"bot.menu": settings.ScreenDesign, "bot.buttons": settings.ScreenDesign, "bot.custom": settings.ScreenDesign,
		"bot.button_emoji": settings.ScreenDesign, "trial.enabled": settings.ScreenDesign, "gifts.enabled": settings.ScreenDesign,
		"support.contact": settings.ScreenSettings, "connect.apps": settings.ScreenSettings, "connect.other": settings.ScreenSettings, "more.links": settings.ScreenSettings, "bot.token": settings.ScreenSettings,
		"bot.mode": settings.ScreenMiniApp, "app.miniapp": settings.ScreenMiniApp, "app.name": settings.ScreenMiniApp,
		"app.fullscreen": settings.ScreenMiniApp,
		"maintenance.on": settings.ScreenMaintenance,
		"summary.hour":   settings.ScreenNotify, "summary.tz": settings.ScreenNotify, "remind.days": settings.ScreenNotify,
		"remind.trial_hours": settings.ScreenNotify, "trial.days": "", "bot.polling": "", "http.addr": "", "pay.presets": "",
	}
	prefixes := map[string]string{"notify.": settings.ScreenNotify, "feature.": settings.ScreenDesign, "app.": settings.ScreenMiniApp,
		"brand.": settings.ScreenBrand, "ext.": settings.ScreenSettings}
	seen := 0
	for _, d := range reg {
		want, ok := named[d.Key]
		if ok {
			seen++
		}
		for p, s := range prefixes {
			if strings.HasPrefix(d.Key, p) {
				want, ok = s, true
			}
		}
		if name, _, _ := strings.Cut(d.Key, "."); gateways[name] || strings.HasPrefix(d.Group, "pay.") {
			want, ok = settings.ScreenGateways, true
		}
		if ok && d.Screen != want {
			t.Errorf("%s: экран %q, ждали %q", d.Key, d.Screen, want)
		}
		if !ok && d.Screen != "" {
			t.Errorf("%s: экран %q, а в тесте его нет", d.Key, d.Screen)
		}
	}
	if seen != len(named) {
		t.Errorf("из %d названных ключей в реестре %d", len(named), seen)
	}
}

// Перезапуск нужен только настройкам, которые процесс читает один раз при старте.
func TestSettingRestart(t *testing.T) {
	want := map[string]bool{"http.addr": true, "bot.polling": true}
	for _, d := range settings.Registry() {
		if d.Restart != want[d.Key] {
			t.Errorf("%s: перезапуск %v, ждали %v", d.Key, d.Restart, want[d.Key])
		}
	}
}
