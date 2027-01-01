package api

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

func (e *appEnv) setCfg(kv map[string]string) {
	e.t.Helper()
	for k, v := range kv {
		if err := e.cfg.Set(k, v); err != nil {
			e.t.Fatal(err)
		}
	}
}

// subscribeAutopay оплачивает с согласием через вебхук кассы и покупает тариф. Отдаёт сессию и тариф.
func subscribeAutopay(t *testing.T, e *appEnv, tgID int64) (string, core.Tariff) {
	t.Helper()
	e.setCfg(map[string]string{"recurring.enabled": "true"})
	e.enable("fake")
	tr := e.tariff("Месяц", 25000, 1, 10)
	tok := e.login(tgID)
	body := `{"gateway":"fake","amount":25000,"autopay":{"agree":true,"amount":25000,"tariff_id":` + itoa(tr.ID) + `,"days":30,"trial":false}}`
	rec := e.as(tok, "POST", "/api/app/topup", body)
	if rec.Code != 200 {
		t.Fatalf("оплата с согласием: %d %s", rec.Code, rec.Body)
	}
	var out TopupResponse
	decode(t, rec, &out)
	u, _ := e.c.UserByTg(t.Context(), tgID)
	if err := e.c.Credit(t.Context(), "fake", core.GatewayEvent{PaymentID: out.PaymentID, ExternalID: "fake-" + itoa(out.PaymentID),
		ExtAmount: 25000, Status: core.PayPaid, Method: "pm-api-1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := coretest.Buy(t.Context(), e.c, u.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	e.process()
	return tok, tr
}

func TestRecurringTerms(t *testing.T) {
	e := newAppEnv(t)
	e.setCfg(map[string]string{"recurring.enabled": "true"})
	tr := e.tariff("Месяц", 25000, 1, 10)
	tok := e.login(31)
	rec := e.as(tok, "POST", "/api/app/recurring/terms", `{"tariff_id":`+itoa(tr.ID)+`,"days":30}`)
	if rec.Code != 200 {
		t.Fatalf("условия: %d %s", rec.Code, rec.Body)
	}
	golden(t, "recurring_terms", rec.Body.Bytes())
	for name, body := range map[string]string{"нет срока": `{"tariff_id":` + itoa(tr.ID) + `,"days":7}`, "нулевой тариф": `{"tariff_id":0,"days":30}`} {
		if rec := e.as(tok, "POST", "/api/app/recurring/terms", body); rec.Code < 400 {
			t.Errorf("%s: %d", name, rec.Code)
		}
	}
	e.setCfg(map[string]string{"recurring.enabled": "false"})
	if rec := e.as(tok, "POST", "/api/app/recurring/terms", `{"tariff_id":`+itoa(tr.ID)+`,"days":30}`); rec.Code < 400 {
		t.Errorf("автоплатёж выключен, а условия отдаются: %d", rec.Code)
	}
}

func TestAutopayNeedsTick(t *testing.T) {
	e := newAppEnv(t)
	e.setCfg(map[string]string{"recurring.enabled": "true"})
	e.enable("fake")
	tr := e.tariff("Месяц", 25000, 1, 10)
	tok := e.login(31)
	for name, autopay := range map[string]string{
		"без галки":            `{"agree":false,"amount":25000,"tariff_id":` + itoa(tr.ID) + `,"days":30,"trial":false}`,
		"нет тарифа":           `{"agree":true,"amount":25000,"tariff_id":0,"days":30,"trial":false}`,
		"нет срока":            `{"agree":true,"amount":25000,"tariff_id":` + itoa(tr.ID) + `,"days":0,"trial":false}`,
		"чужой срок":           `{"agree":true,"amount":25000,"tariff_id":` + itoa(tr.ID) + `,"days":11,"trial":false}`,
		"лишнее поле":          `{"agree":true,"amount":25000,"tariff_id":` + itoa(tr.ID) + `,"days":30,"trial":false,"amount":1}`,
		"чужая сумма условий":  `{"agree":true,"amount":1,"tariff_id":` + itoa(tr.ID) + `,"days":30,"trial":false}`,
		"касса без сохранения": ``,
	} {
		body := `{"gateway":"fake","amount":25000,"autopay":` + autopay + `}`
		if name == "касса без сохранения" {
			body = `{"gateway":"manual","amount":25000,"autopay":{"agree":true,"amount":25000,"tariff_id":` + itoa(tr.ID) + `,"days":30,"trial":false}}`
		}
		if rec := e.as(tok, "POST", "/api/app/topup", body); rec.Code < 400 {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body)
		}
	}
	if e.count("payments") != 0 {
		t.Fatal("отказанная оплата с автоплатежом оставила платёж")
	}
}

func TestRecurringLifecycleAPI(t *testing.T) {
	e := newAppEnv(t)
	tok, _ := subscribeAutopay(t, e, 31)
	var me MeResponse
	decode(t, e.as(tok, "GET", "/api/app/me", ""), &me)
	if !me.Recurring.Enabled || len(me.Recurring.Gateways) != 1 || me.Recurring.Gateways[0] != "fake" || me.Recurring.Consent == nil {
		t.Fatalf("главная: %+v", me.Recurring)
	}
	raw, _ := json.Marshal(me.Recurring)
	golden(t, "recurring_active", raw)
	if strings.Contains(string(raw), "pm-api-1") || strings.Contains(string(raw), "enc1:") {
		t.Fatal("способ оплаты виден в ответе")
	}

	rec := e.as(tok, "POST", "/api/app/recurring/off", `{}`)
	if rec.Code != 200 {
		t.Fatalf("отключение: %d %s", rec.Code, rec.Body)
	}
	if got := e.rec.Revoked(); len(got) != 1 || got[0] != "pm-api-1" {
		t.Fatalf("касса не получила отзыв: %v", got)
	}
	decode(t, e.as(tok, "GET", "/api/app/me", ""), &me)
	if me.Recurring.Consent != nil {
		t.Fatal("согласие осталось после отключения")
	}
	if rec := e.as(tok, "POST", "/api/app/recurring/off", `{}`); rec.Code < 400 {
		t.Fatalf("повторное отключение: %d", rec.Code)
	}
}

func TestRecurringConfirmAfterPriceChange(t *testing.T) {
	e := newAppEnv(t)
	tok, tr := subscribeAutopay(t, e, 31)
	if _, err := e.c.SaveTariff(t.Context(), e.c.ConsoleActor(), core.Tariff{ID: tr.ID, Version: tr.Version, Name: "Месяц", Active: true, Devices: 1, TrafficBytes: 10 << 30,
		Reset: "MONTH", Squads: []string{"s1"}, Periods: []core.Period{{Days: 30, Price: 30000}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.ChargeDue(t.Context()); err != nil {
		t.Fatal(err)
	}
	var me MeResponse
	decode(t, e.as(tok, "GET", "/api/app/me", ""), &me)
	cv := me.Recurring.Consent
	if cv == nil || cv.Status != "paused" || cv.Why != "price" || !cv.CanConfirm {
		t.Fatalf("согласие после смены цены: %+v", cv)
	}
	if rec := e.as(tok, "POST", "/api/app/recurring/confirm", `{"tariff_id":`+itoa(tr.ID)+`,"amount":25000}`); rec.Code < 400 {
		t.Fatalf("подтверждение старой суммы: %d %s", rec.Code, rec.Body)
	}
	rec := e.as(tok, "POST", "/api/app/recurring/confirm", `{"tariff_id":`+itoa(tr.ID)+`,"amount":30000}`)
	if rec.Code != 200 {
		t.Fatalf("подтверждение: %d %s", rec.Code, rec.Body)
	}
	var rv RecurringView
	decode(t, rec, &rv)
	if rv.Consent == nil || rv.Consent.Status != "active" || rv.Consent.Amount != 30000 {
		t.Fatalf("после подтверждения: %+v", rv.Consent)
	}
}

func TestPaidTrialAPI(t *testing.T) {
	e := newAppEnv(t)
	e.setCfg(map[string]string{"trial.mode": "paid", "trial.price": "1000", "trial.paid_days": "3"})
	tr := e.tariff("Месяц", 25000, 1, 10)
	tok := e.login(31)
	var me MeResponse
	decode(t, e.as(tok, "GET", "/api/app/me", ""), &me)
	if me.PaidTrial == nil || me.PaidTrial.Price != 1000 || me.PaidTrial.Days != 3 || me.PaidTrial.FreeToo || !me.TrialAvailable {
		t.Fatalf("главная: %+v доступен %v", me.PaidTrial, me.TrialAvailable)
	}
	body := `{"tariff_id":` + itoa(tr.ID) + `,"days":30,"price":1000}`
	if rec := e.as(tok, "POST", "/api/app/trial/paid", body); rec.Code != 402 && rec.Code != 409 {
		t.Fatalf("без денег: %d %s", rec.Code, rec.Body)
	}
	e.topup(31, 1000)
	rec := e.as(tok, "POST", "/api/app/trial/paid", body)
	if rec.Code != 200 {
		t.Fatalf("покупка: %d %s", rec.Code, rec.Body)
	}
	golden(t, "trial_paid", rec.Body.Bytes())
	if rec := e.as(tok, "POST", "/api/app/trial/paid", body); rec.Code < 400 {
		t.Fatalf("второй платный пробный: %d", rec.Code)
	}
	if rec := e.as(tok, "POST", "/api/app/trial", `{}`); rec.Code < 400 {
		t.Fatalf("бесплатный пробный в режиме paid: %d", rec.Code)
	}
}
