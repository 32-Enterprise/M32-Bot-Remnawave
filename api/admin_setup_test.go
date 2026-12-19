package api

import (
	"encoding/json"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// newSetupAdminEnv это окружение админки, где первая настройка снова показывается, как на свежей установке:
// общее окружение её прячет, чтобы она не попадала в чужие эталоны.
func newSetupAdminEnv(t *testing.T) *adminEnv {
	t.Helper()
	e := newAdminEnv(t)
	if err := e.cfg.Set("setup.done", "false"); err != nil {
		t.Fatal(err)
	}
	return e
}

// menuOf читает меню админа.
func (e *adminEnv) menuOf(t *testing.T, cookie string) AdminMenu {
	t.Helper()
	rec := e.get(cookie, "/api/admin/menu")
	var m AdminMenu
	if err := json.Unmarshal(rec.Body.Bytes(), &m); rec.Code != 200 || err != nil {
		t.Fatalf("меню: %d %s (%v)", rec.Code, rec.Body, err)
	}
	return m
}

// Шаги первой настройки владельцу: название задано, касса с ключами включена, остальные три шага не сделаны.
// То же число шагов в меню владельца, помощнику его нет.
func TestAdminSetupGolden(t *testing.T) {
	e := newSetupAdminEnv(t)
	if err := e.cfg.Set("app.name", "Север"); err != nil {
		t.Fatal(err)
	}
	rec := e.get(e.owner, "/api/admin/setup")
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	golden(t, "admin_setup", rec.Body.Bytes())
	var s AdminSetup
	if err := json.Unmarshal(rec.Body.Bytes(), &s); err != nil || len(s.Steps) != 5 || s.Left != 3 || !s.Shown {
		t.Errorf("шаги: %s (%v)", rec.Body, err)
	}
	if m := e.menuOf(t, e.owner); m.SetupLeft == nil || *m.SetupLeft != 3 {
		t.Errorf("в меню владельца шагов %v, ждали 3", m.SetupLeft)
	}
	if m := e.menuOf(t, e.helper(70, core.HelperPerms...)); m.SetupLeft != nil {
		t.Errorf("помощнику отдано число шагов %d", *m.SetupLeft)
	}
}

// Проверка бота, когда панель лежит, а сообщение ушло: итог по частям кодами, шаг не сделан. Панель поднялась:
// проверка проходит, шаг сделан.
func TestAdminSetupCheckGolden(t *testing.T) {
	e := newSetupAdminEnv(t)
	e.panel.SetDown(true)
	rec := e.post(e.owner, "/api/admin/setup/check", `{}`)
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	golden(t, "admin_setup_check", rec.Body.Bytes())
	var c AdminSetupCheck
	if err := json.Unmarshal(rec.Body.Bytes(), &c); err != nil || c.OK || len(c.Parts) != 2 || c.Parts[0].Reason != "down" ||
		!c.Parts[1].OK || c.Setup.Steps[4].Done {
		t.Errorf("проверка с лежащей панелью: %s (%v)", rec.Body, err)
	}
	e.panel.SetDown(false)
	rec = e.post(e.owner, "/api/admin/setup/check", `{}`)
	if err := json.Unmarshal(rec.Body.Bytes(), &c); rec.Code != 200 || err != nil || !c.OK || !c.Setup.Steps[4].Done {
		t.Errorf("проверка с живой панелью: %d %s (%v)", rec.Code, rec.Body, err)
	}
	if n := len(e.notes.ToOwner); n != 2 || e.notes.ToOwner[n-1].Key != "admin.setup_check" {
		t.Errorf("владельцу ушло %+v", e.notes.ToOwner)
	}
}

// «Скрыть настройку»: шаги те же, первая настройка больше не показывается, меню без числа шагов.
func TestAdminSetupHide(t *testing.T) {
	e := newSetupAdminEnv(t)
	rec := e.post(e.owner, "/api/admin/setup/hide", `{}`)
	var s AdminSetup
	if err := json.Unmarshal(rec.Body.Bytes(), &s); rec.Code != 200 || err != nil || s.Shown || s.Left != 4 {
		t.Fatalf("скрытие: %d %s (%v)", rec.Code, rec.Body, err)
	}
	if m := e.menuOf(t, e.owner); m.SetupLeft != nil {
		t.Errorf("после скрытия в меню шагов %d", *m.SetupLeft)
	}
}
