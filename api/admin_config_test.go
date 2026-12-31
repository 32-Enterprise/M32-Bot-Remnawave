package api

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image/png"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

func TestAdminTextsGolden(t *testing.T) {
	e := newAdminEnv(t)
	rec := e.post(e.owner, "/api/admin/texts/set", `{"key":"trial.done","lang":"ru","value":"Готово, ещё {days} дн."}`)
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	var res AdminSettingResult
	decode(t, rec, &res)
	if !res.Pending || res.ConfirmID == 0 {
		t.Fatalf("правка без «Да»: %+v", res)
	}
	if err := e.c.AnswerConfirm(t.Context(), res.ConfirmID, adminOwner, true); err != nil {
		t.Fatal(err)
	}
	rec = e.get(e.owner, "/api/admin/texts?q=trial.done")
	golden(t, "admin_texts", rec.Body.Bytes())
	// Опечатка в подстановке: 400, в ответе список допустимых.
	rec = e.post(e.owner, "/api/admin/texts/set", `{"key":"trial.done","lang":"ru","value":"ещё {dayz}"}`)
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "{days}") || errCode(t, rec) != core.ErrBadText.Code {
		t.Errorf("опечатка: %d %s", rec.Code, rec.Body)
	}
	// Формы числа с пустой формой: тоже отказ текста 400 с пояснением, введённое значение в ответ не попадает.
	rec = e.post(e.owner, "/api/admin/texts/set", `{"key":"trial.done","lang":"ru","value":"ещё {days|день||ПУСТО}"}`)
	if rec.Code != 400 || errCode(t, rec) != core.ErrBadText.Code || !strings.Contains(rec.Body.String(), "формы числа") ||
		strings.Contains(rec.Body.String(), "ПУСТО") {
		t.Errorf("формы числа: %d %s", rec.Code, rec.Body)
	}
	rec = e.post(e.owner, "/api/admin/texts/reset", `{"key":"trial.done","lang":"ru"}`)
	if rec.Code != 200 || !strings.Contains(e.get(e.owner, "/api/admin/texts?q=trial.done").Body.String(), `"changed_ru":false`) {
		t.Errorf("сброс: %d %s", rec.Code, rec.Body)
	}
}

// В режиме Mini App кнопка меню всегда Mini App: app.miniapp приходит с forced "true", и админка не даёт её выключить.
// В режиме text forced нет, действует записанное значение.
func TestAdminSettingForcedInAppMode(t *testing.T) {
	e := newAdminEnv(t)
	get := func() AdminSetting {
		t.Helper()
		var list AdminSettingList
		if err := json.Unmarshal(e.get(e.owner, "/api/admin/settings?q=app.miniapp").Body.Bytes(), &list); err != nil || len(list.Items) != 1 {
			t.Fatalf("%+v %v", list, err)
		}
		return list.Items[0]
	}
	if s := get(); s.Forced != "" {
		t.Fatalf("режим text: forced %q", s.Forced)
	}
	if err := e.cfg.Set("bot.mode", "app"); err != nil {
		t.Fatal(err)
	}
	if s := get(); s.Forced != "true" || s.Value != "false" {
		t.Fatalf("режим app: %+v", s)
	}
}

func TestAdminSettingsGoldenAndMask(t *testing.T) {
	e := newAdminEnv(t)
	rec := e.post(e.owner, "/api/admin/settings/set", `{"key":"trial.days","value":"7"}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"pending":false`) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	golden(t, "admin_settings", e.get(e.owner, "/api/admin/settings?q=trial.days").Body.Bytes())
	// Экран-владелец: Mini App правят на экране «Бот», кнопка меню ставится без перезапуска. Опрос вместо вебхука
	// читается при старте: у него перезапуск.
	golden(t, "admin_settings_screen", e.get(e.owner, "/api/admin/settings?q=app.miniapp").Body.Bytes())
	golden(t, "admin_settings_restart", e.get(e.owner, "/api/admin/settings?q=bot.polling").Body.Bytes())
	// Выбор режима бонуса за друга с вариантами, ключи дней и денег с условием показа.
	golden(t, "admin_settings_choice", e.get(e.owner, "/api/admin/settings?q=ref.reward").Body.Bytes())
	golden(t, "admin_settings_when", e.get(e.owner, "/api/admin/settings?q=ref.days").Body.Bytes())
	if rec = e.post(e.owner, "/api/admin/settings/set", `{"key":"trial.days","value":"много"}`); rec.Code != 400 || errCode(t, rec) != core.ErrBadSetting.Code {
		t.Errorf("неверный тип: %d %s", rec.Code, rec.Body)
	}

	// Секрет: ответ «ждёт Да», потом маска, самого ключа нигде нет.
	const secret = "live_0123456789abcdefXYZ1"
	rec = e.post(e.owner, "/api/admin/settings/set", `{"key":"yookassa.secret_key","value":"`+secret+`"}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"pending":true`) {
		t.Fatalf("секрет: %d %s", rec.Code, rec.Body)
	}
	if strings.Contains(e.get(e.owner, "/api/admin/settings?q=yookassa.secret").Body.String(), "XYZ1") {
		t.Fatal("новое значение секрета видно до «Да»")
	}
	e.confirmLast(true)
	for _, path := range []string{"/api/admin/settings", "/api/admin/gateways", "/api/admin/settings?q=yookassa.secret_key"} {
		body := e.get(e.owner, path).Body.String()
		if strings.Contains(body, secret) {
			t.Fatalf("%s: в ответе секрет целиком", path)
		}
	}
	list := e.get(e.owner, "/api/admin/settings?q=yookassa.secret_key").Body.String()
	if !strings.Contains(list, `"value":"••••XYZ1"`) || !strings.Contains(list, `"secret":true`) {
		t.Errorf("маска: %s", list)
	}
}

func TestAdminSettingMoneyNeedsYes(t *testing.T) {
	e := newAdminEnv(t)
	old := e.cfg.String("manual.details")
	rec := e.post(e.owner, "/api/admin/settings/set", `{"key":"manual.details","value":"Карта 5555"}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"pending":true`) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if e.cfg.String("manual.details") != old {
		t.Fatal("сменилось до «Да»")
	}
	e.confirmLast(false)
	if e.cfg.String("manual.details") != old {
		t.Fatal("сменилось после «Нет»")
	}
}

func TestAdminGatewaysGolden(t *testing.T) {
	e := newAdminEnv(t)
	rec := e.get(e.owner, "/api/admin/gateways")
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	golden(t, "admin_gateways", rec.Body.Bytes())
	// Включить кассу без ключей нельзя: сначала включённую выключаем и сбрасываем реквизиты.
	if _, err := e.c.ResetSetting(contextBG, e.c.ConsoleActor(), "manual.enabled"); err != nil {
		t.Fatal(err)
	}
	e.cfg.Reset("manual.details")
	rec = e.post(e.owner, "/api/admin/settings/set", `{"key":"manual.enabled","value":"true"}`)
	if rec.Code != 409 || errCode(t, rec) != core.ErrNoKeys.Code {
		t.Errorf("касса без ключей: %d %s", rec.Code, rec.Body)
	}
}

func TestAdminAppIcon(t *testing.T) {
	e := newAdminEnv(t)
	var st AdminAppIcon
	decode(t, e.get(e.owner, "/api/admin/app-icon"), &st)
	if st.Custom || st.UpdatedAt != nil || !strings.HasPrefix(st.URL, "/app/icon.png?v=") {
		t.Fatalf("до загрузки: %+v", st)
	}
	before := st.URL
	// Меню и шапка админки берут иконку по адресу с версией из /me: после загрузки адрес новый.
	var me AdminMe
	decode(t, e.get(e.owner, "/api/admin/me"), &me)
	if me.Icon != before {
		t.Fatalf("иконка в /me %q, ждали %q", me.Icon, before)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, defaultIcon(512, manifestAccent, manifestBg)); err != nil {
		t.Fatal(err)
	}
	body := `{"png_base64":"` + base64.StdEncoding.EncodeToString(buf.Bytes()) + `"}`
	rec := e.post(e.owner, "/api/admin/app-icon", body)
	if rec.Code != 200 {
		t.Fatalf("загрузка: %d %s", rec.Code, rec.Body)
	}
	decode(t, rec, &st)
	if !st.Custom || st.UpdatedAt == nil || st.URL == before || !strings.HasPrefix(st.URL, "/app/icon.png?v=") {
		t.Fatalf("после загрузки: %+v", st)
	}
	if decode(t, e.get(e.owner, "/api/admin/me"), &me); me.Icon != st.URL {
		t.Fatalf("иконка в /me после загрузки %q, ждали %q", me.Icon, st.URL)
	}
	// Мусор вместо картинки, битый base64 и слишком большое тело отвергаются, прежняя иконка остаётся.
	for name, c := range map[string]struct {
		body string
		code int
	}{
		"не картинка":   {`{"png_base64":"` + base64.StdEncoding.EncodeToString([]byte("hello")) + `"}`, 400},
		"битый base64":  {`{"png_base64":"@@@"}`, 400},
		"огромное тело": {`{"png_base64":"` + strings.Repeat("A", 200<<10) + `"}`, 413},
	} {
		if rec := e.post(e.owner, "/api/admin/app-icon", c.body); rec.Code != c.code {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body)
		}
	}
	decode(t, e.get(e.owner, "/api/admin/app-icon"), &st)
	if !st.Custom {
		t.Fatal("иконка пропала после неудачных загрузок")
	}
	if rec := e.post(e.owner, "/api/admin/app-icon/reset", `{}`); rec.Code != 200 {
		t.Fatalf("сброс: %d", rec.Code)
	}
	decode(t, e.get(e.owner, "/api/admin/app-icon"), &st)
	if st.Custom || st.URL != before {
		t.Fatalf("после сброса: %+v", st)
	}
}

// Текст шага оплаты ждёт «Да» владельца: ответ несёт pending, текст остаётся прежним.
func TestAdminPaymentTextPending(t *testing.T) {
	e := newAdminEnv(t)
	rec := e.post(e.owner, "/api/admin/texts/set", `{"key":"topup.manual","lang":"ru","value":"Переведите {amount}: {details}"}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"pending":true`) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if got := e.get(e.owner, "/api/admin/texts?q=topup.manual").Body.String(); !strings.Contains(got, `"changed_ru":false`) {
		t.Fatalf("текст изменился до «Да»: %s", got)
	}
}
