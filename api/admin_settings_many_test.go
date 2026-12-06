package api

import (
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Несколько настроек одной правкой: все или ни одной, с денежной вся правка ждёт одного «Да».
func TestAdminSettingsSetMany(t *testing.T) {
	e := newAdminEnv(t)
	rec := e.post(e.owner, "/api/admin/settings/set_many", `{"items":[{"key":"trial.days","value":"7"},{"key":"support.contact","value":"@help"}]}`)
	golden(t, "admin_settings_set_many", rec.Body.Bytes())
	if rec.Code != 200 || e.cfg.Int("trial.days") != 7 || e.cfg.String("support.contact") != "@help" {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	for name, c := range map[string]struct {
		body string
		code int
		err  string
	}{
		"одна плохая":   {`{"items":[{"key":"trial.days","value":"много"},{"key":"support.contact","value":"@other"}]}`, 400, core.ErrBadSetting.Code},
		"повтор ключа":  {`{"items":[{"key":"support.contact","value":"@a"},{"key":"support.contact","value":"@other"}]}`, 400, core.ErrInvalid.Code},
		"пусто":         {`{"items":[]}`, 400, core.ErrInvalid.Code},
		"токен бота":    {`{"items":[{"key":"bot.token","value":"123:x"},{"key":"support.contact","value":"@other"}]}`, 409, core.ErrTokenOnBotScreen.Code},
		"нет настройки": {`{"items":[{"key":"нет","value":"1"},{"key":"support.contact","value":"@other"}]}`, 404, core.ErrNotFound.Code},
	} {
		rec := e.post(e.owner, "/api/admin/settings/set_many", c.body)
		if rec.Code != c.code || errCode(t, rec) != c.err {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body)
		}
	}
	if e.cfg.String("support.contact") != "@help" || e.cfg.Int("trial.days") != 7 {
		t.Fatal("отказ записал часть правки")
	}
	// Значения по умолчанию сбрасывают обе настройки разом: так «Меню по умолчанию» сбрасывает bot.menu и bot.custom.
	rec = e.post(e.owner, "/api/admin/settings/set_many", `{"items":[{"key":"trial.days","value":"3"},{"key":"support.contact","value":""}]}`)
	if rec.Code != 200 {
		t.Fatalf("сброс: %d %s", rec.Code, rec.Body)
	}
	if _, changed := e.cfg.Current("trial.days"); changed || e.cfg.String("support.contact") != "" {
		t.Fatal("сброс не сработал")
	}
	old := e.cfg.String("manual.details")
	rec = e.post(e.owner, "/api/admin/settings/set_many", `{"items":[{"key":"manual.details","value":"Карта 5555"},{"key":"support.contact","value":"@help"}]}`)
	var res AdminSettingResult
	decode(t, rec, &res)
	if !res.Pending || res.ConfirmID == 0 || res.ExpiresAt == nil || e.cfg.String("manual.details") != old || e.cfg.String("support.contact") != "" {
		t.Fatalf("денежная без «Да»: %+v", res)
	}
	e.confirmLast(true)
	if e.cfg.String("manual.details") != "Карта 5555" || e.cfg.String("support.contact") != "@help" {
		t.Fatal("после «Да» правка не применилась целиком")
	}
}
