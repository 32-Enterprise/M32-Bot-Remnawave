package api

import (
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

// tariff заводит тариф с периодом на 30 дней.
func (e *appEnv) tariff(name string, price int64, devices int, trafficGB int64) core.Tariff {
	e.t.Helper()
	tr, err := e.c.SaveTariff(e.t.Context(), e.c.ConsoleActor(), core.Tariff{Name: name, Active: true, Devices: devices,
		TrafficBytes: trafficGB << 30, Reset: "MONTH", Squads: []string{"s1"},
		Periods: []core.Period{{Days: 30, Price: price}, {Days: 90, Price: price * 3}}})

	if err != nil {
		e.t.Fatal(err)
	}
	return tr
}

// topup кладёт деньги на баланс абонента tgID, как это делает админ.
func (e *appEnv) topup(tgID, amount int64) {
	e.t.Helper()
	u, err := e.c.UserByTg(e.t.Context(), tgID)
	if err != nil {
		e.t.Fatal(err)
	}
	if _, err := coretest.Adjust(e.t.Context(), e.c, u.ID, amount, "тест"); err != nil {
		e.t.Fatal(err)
	}
}

// bought покупает тариф на 30 дней и прогоняет очередь, чтобы абонент появился в панели.
func (e *appEnv) bought(tgID int64, tr core.Tariff) {
	e.t.Helper()
	e.topup(tgID, 100000)
	u, _ := e.c.UserByTg(e.t.Context(), tgID)
	if _, err := coretest.Buy(e.t.Context(), e.c, u.ID, tr.ID, 30); err != nil {
		e.t.Fatal(err)
	}
	e.process()
}

func (e *appEnv) process() {
	e.t.Helper()
	if _, err := e.c.ProcessDue(e.t.Context()); err != nil {
		e.t.Fatal(err)
	}
}

func TestMeWithSub(t *testing.T) {
	e := newAppEnv(t)
	e.login(11)
	e.bought(11, e.tariff("Месяц", 25000, 3, 100))
	e.clock.Add(2*24*time.Hour + time.Hour)
	tok := e.login(11) // сессия Telegram живёт сутки
	rec := e.as(tok, "GET", "/api/app/me", "")
	if rec.Code != 200 {
		t.Fatalf("me: %d %s", rec.Code, rec.Body)
	}
	golden(t, "me_with_sub", rec.Body.Bytes())
}

func TestMeNoSub(t *testing.T) {
	e := newAppEnv(t)
	if err := e.cfg.Set("trial.enabled", "true"); err != nil {
		t.Fatal(err)
	}
	tok := e.login(11)
	golden(t, "me_no_sub", e.as(tok, "GET", "/api/app/me", "").Body.Bytes())

	// Пробный взят: кнопки пробного больше нет.
	u, _ := e.c.UserByTg(t.Context(), 11)
	if _, err := e.c.Trial(t.Context(), u.ID); err != nil {
		t.Fatal(err)
	}
	var me MeResponse
	decode(t, e.as(tok, "GET", "/api/app/me", ""), &me)
	if me.TrialAvailable || me.Sub == nil || me.Sub.State != "trial" {
		t.Fatalf("после пробного: %+v", me)
	}
}

// Контакт поддержки задан, группы нет: Mini App ведёт «Поддержку» прямо на контакт.
func TestMeSupportURL(t *testing.T) {
	e := newAppEnv(t)
	tok := e.login(11)
	var me MeResponse
	decode(t, e.as(tok, "GET", "/api/app/me", ""), &me)
	if me.SupportURL != "" {
		t.Fatalf("без контакта: %q", me.SupportURL)
	}
	if err := e.cfg.Set("support.contact", "@example_support"); err != nil {
		t.Fatal(err)
	}
	decode(t, e.as(tok, "GET", "/api/app/me", ""), &me)
	if me.SupportURL != "https://t.me/example_support" {
		t.Fatalf("с контактом: %q", me.SupportURL)
	}
}

func TestMeMaintenance(t *testing.T) {
	e := newAppEnv(t)
	tok := e.login(11)
	if err := e.cfg.Set("maintenance.on", "true"); err != nil {
		t.Fatal(err)
	}
	rec := e.as(tok, "GET", "/api/app/me", "")
	if rec.Code != 200 {
		t.Fatalf("главная во время техработ: %d", rec.Code)
	}
	golden(t, "me_maintenance", rec.Body.Bytes())
}

func TestMeExpired(t *testing.T) {
	e := newAppEnv(t)
	e.login(11)
	e.bought(11, e.tariff("Месяц", 25000, 3, 0))
	e.clock.Add(31 * 24 * time.Hour)
	tok := e.login(11)
	var me MeResponse
	decode(t, e.as(tok, "GET", "/api/app/me", ""), &me)
	if me.Sub == nil || me.Sub.State != "expired" || me.Sub.DaysLeft != 0 {
		t.Fatalf("истёкшая: %+v", me.Sub)
	}
}

func TestTextsOpenAndPerLang(t *testing.T) {
	e := newAppEnv(t)
	// Без сессии: тексты нужны уже странице входа. Язык из параметра, потом из Accept-Language.
	var out TextsResponse
	rec := e.req("GET", "/api/app/texts?lang=en", "")
	if rec.Code != 200 {
		t.Fatalf("тексты без сессии: %d", rec.Code)
	}
	golden(t, "texts_en", rec.Body.Bytes())
	decode(t, rec, &out)
	if out.Lang != "en" || out.Texts["app.hello"] != "en:app.hello" || out.Texts["err.x"] != "en:err.x" {
		t.Fatalf("ответ: %+v", out)
	}
	decode(t, e.req("GET", "/api/app/texts", "", "Accept-Language", "de-DE,de;q=0.9"), &out)
	if out.Lang != "en" {
		t.Fatalf("Accept-Language: %+v", out)
	}
	decode(t, e.req("GET", "/api/app/texts", "", "Accept-Language", "ru-RU"), &out)
	if out.Lang != "ru" {
		t.Fatalf("русский Accept-Language: %+v", out)
	}
	// С сессией язык абонента важнее параметра.
	tok := e.login(11)
	decode(t, e.as(tok, "GET", "/api/app/texts?lang=en", ""), &out)
	if out.Lang != "ru" || out.Texts["app.hello"] != "ru:app.hello" {
		t.Fatalf("язык абонента: %+v", out)
	}
	// Мусор в параметре не ломает ответ.
	if rec := e.req("GET", "/api/app/texts?lang=%27%3Bdrop", ""); rec.Code != 200 {
		t.Fatalf("мусорный язык: %d", rec.Code)
	}
}

// pay проводит платёж через ручную кассу: абонент создал счёт, админ подтвердил.
func (e *appEnv) pay(tgID, amount int64) {
	e.t.Helper()
	u, err := e.c.UserByTg(e.t.Context(), tgID)
	if err != nil {
		e.t.Fatal(err)
	}
	p, _, err := e.c.CreatePayment(e.t.Context(), u.ID, "manual", amount)
	if err != nil {
		e.t.Fatal(err)
	}
	if err := e.c.ConfirmPayment(e.t.Context(), e.c.ConsoleActor(), p.ID); err != nil {
		e.t.Fatal(err)
	}
}

// В мягком доступе кабинет показывает его конец и свой лимит трафика.
func TestMeInGrace(t *testing.T) {
	e := newAppEnv(t)
	e.login(11)
	for k, v := range map[string]string{"grace.enabled": "true", "grace.squads": "22222222-2222-4222-8222-222222222222", "grace.days": "3", "grace.traffic_gb": "2"} {
		if err := e.cfg.Set(k, v); err != nil {
			t.Fatal(err)
		}
	}
	e.bought(11, e.tariff("Месяц", 25000, 3, 100))
	e.clock.Add(31 * 24 * time.Hour)
	if _, err := e.c.ExpireDue(t.Context()); err != nil {
		t.Fatal(err)
	}
	tok := e.login(11)
	rec := e.as(tok, "GET", "/api/app/me", "")
	var me MeResponse
	decode(t, rec, &me)
	if me.Sub == nil || me.Sub.State != "grace" || me.Sub.GraceUntil == nil || me.Sub.DaysLeft != 2 || me.Sub.TrafficBytes != 2<<30 {
		t.Fatalf("подписка: %+v", me.Sub)
	}
	golden(t, "me_grace", rec.Body.Bytes())
}

// Mini App берёт настройку полного экрана из главной: владелец выключил, следующее открытие не просит полный экран.
func TestMeFullscreen(t *testing.T) {
	e := newAppEnv(t)
	tok := e.login(11)
	var me MeResponse
	decode(t, e.as(tok, "GET", "/api/app/me", ""), &me)
	if !me.Fullscreen {
		t.Fatal("по умолчанию полный экран выключен")
	}
	if err := e.cfg.Set("app.fullscreen", "false"); err != nil {
		t.Fatal(err)
	}
	decode(t, e.as(tok, "GET", "/api/app/me", ""), &me)
	if me.Fullscreen {
		t.Fatal("выключенный полный экран не дошёл до главной")
	}
}

// Mini App получает вид кабинета из главной: владелец сменил вид, следующее открытие в новом виде.
func TestMeStyle(t *testing.T) {
	e := newAppEnv(t)
	tok := e.login(11)
	var me MeResponse
	decode(t, e.as(tok, "GET", "/api/app/me", ""), &me)
	if me.Style != "card" {
		t.Fatalf("вид по умолчанию %q", me.Style)
	}
	if err := e.cfg.Set("app.style", "wallet"); err != nil {
		t.Fatal(err)
	}
	decode(t, e.as(tok, "GET", "/api/app/me", ""), &me)
	if me.Style != "wallet" {
		t.Fatalf("новый вид не дошёл до главной: %q", me.Style)
	}
}

// Свой дизайн главная отдаёт только при виде «Свой» с источником: архив адресом страницы на домене бота,
// свой хостинг его адресом. Без него поля design нет и кабинет рисует встроенный вид.
func TestMeDesign(t *testing.T) {
	e := newAppEnv(t)
	tok := e.login(11)
	sha := strings.Repeat("ab", 32)
	set := func(kv ...string) {
		t.Helper()
		for i := 0; i+1 < len(kv); i += 2 {
			if err := e.cfg.Set(kv[i], kv[i+1]); err != nil {
				t.Fatal(err)
			}
		}
	}
	var me MeResponse
	set("app.design_sha", sha)
	decode(t, e.as(tok, "GET", "/api/app/me", ""), &me)
	if me.Design != nil {
		t.Fatalf("архив есть, а вид «Карта»: %+v", me.Design)
	}
	set("app.style", "custom")
	rec := e.as(tok, "GET", "/api/app/me", "")
	golden(t, "me_design", rec.Body.Bytes())
	decode(t, rec, &me)
	if me.Style != "custom" || me.Design == nil || *me.Design != (DesignView{Source: "archive", URL: "/design/" + sha + "/index.html"}) {
		t.Fatalf("вид %q, дизайн %+v", me.Style, me.Design)
	}
	set("app.design_url", "https://design.example.org/", "app.design_source", "url")
	me = MeResponse{}
	decode(t, e.as(tok, "GET", "/api/app/me", ""), &me)
	if me.Design == nil || *me.Design != (DesignView{Source: "url", URL: "https://design.example.org/"}) {
		t.Fatalf("дизайн с хостинга %+v", me.Design)
	}
}

// Главная знает, что подписка скоро кончится: с того дня, когда бот начинает напоминать о продлении.
func TestMeEnding(t *testing.T) {
	e := newAppEnv(t)
	e.login(11)
	e.bought(11, e.tariff("Месяц", 25000, 3, 100))
	tok := e.login(11)
	var me MeResponse
	decode(t, e.as(tok, "GET", "/api/app/me", ""), &me)
	if me.Sub == nil || me.Sub.Ending {
		t.Fatalf("месяц впереди, а скоро кончится: %+v", me.Sub)
	}
	e.clock.Add(27 * 24 * time.Hour)
	tok = e.login(11)
	decode(t, e.as(tok, "GET", "/api/app/me", ""), &me)
	if me.Sub == nil || !me.Sub.Ending || me.Sub.State != "active" {
		t.Fatalf("осталось %+v", me.Sub)
	}
}

// Название в кабинете идёт через ядро: своё название, иначе имя бота.
func TestMeAppName(t *testing.T) {
	e := newAppEnv(t)
	tok := e.login(11)
	var me MeResponse
	decode(t, e.as(tok, "GET", "/api/app/me", ""), &me)
	if me.AppName != "Sever" {
		t.Fatalf("без своего названия ждали имя бота: %q", me.AppName)
	}
	if err := e.cfg.Set("app.name", "Север VPN"); err != nil {
		t.Fatal(err)
	}
	decode(t, e.as(tok, "GET", "/api/app/me", ""), &me)
	if me.AppName != "Север VPN" {
		t.Fatalf("своё название: %q", me.AppName)
	}
}
