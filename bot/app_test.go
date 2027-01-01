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
	e.set(t, "bot.mode", "app", "app.name", "Север <VPN>")
	e.text(t, userTg, "/start")
	calls := e.api.take()
	if len(calls) != 1 {
		t.Fatalf("ждали одно сообщение, получили %d", len(calls))
	}
	golden(t, "app_screen", calls)
}

// Без своего названия приветствие и кнопка «Открыть» берут имя бота, а пока Telegram его не сказал, нейтральное слово.
func TestAppModeNameFallback(t *testing.T) {
	e := newEnv(t)
	e.set(t, "bot.mode", "app")
	e.text(t, userTg, "/start")
	word := e.tx.Raw("app.name_default", "ru")
	if got := render(e.api.take()); !strings.Contains(got, "## Привет, это "+word+"\n") || !strings.Contains(got, "Открыть "+word+" ▣") {
		t.Errorf("без названия и имени бота ждали %q:\n%s", word, got)
	}
	e.c.SetBotTitle("Бот Севера")
	e.text(t, userTg, "/start")
	if got := render(e.api.take()); !strings.Contains(got, "## Привет, это Бот Севера\n") || !strings.Contains(got, "Открыть Бот Севера ▣") {
		t.Errorf("без названия ждали имя бота:\n%s", got)
	}
}

// Режим app: любой экран меню, старая кнопка раздела, команда раздела и «Меню» рисуют экран «Открыть приложение».
func TestAppModeMenuScreens(t *testing.T) {
	e := newEnv(t)
	e.start(t)
	e.set(t, "bot.mode", "app", "bot.custom", `[{"id":1,"text":"Правила","title":"Правила","body":"Текст"}]`)
	isApp := func(name, got string) {
		t.Helper()
		if !strings.Contains(got, appBtn) || menuShown(got) {
			t.Errorf("%s: не экран app:\n%s", name, got)
		}
	}
	for _, act := range []string{"m", "sub", "buy", "bal", "ref", "promo", "gf", "con", "trial", "pg:1", "nope"} {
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

// Режим app: язык меняется кнопкой на экране «Открыть», и старая кнопка «Язык» тоже работает. Выбор возвращает
// на экран «Открыть» уже на новом языке. С выключенным выбором языка кнопки нет.
func TestAppModeLangSwitch(t *testing.T) {
	e := newEnv(t)
	e.set(t, "bot.mode", "app")
	e.startAs(t, "uz")
	if got := render(e.api.take()); !strings.Contains(got, "[Language → lang]") {
		t.Fatalf("на экране «Открыть» нет кнопки языка:\n%s", got)
	}
	e.press(t, userTg, 5, "lang")
	if got := render(e.api.take()); !strings.Contains(got, "→ ln:ru]") || !strings.Contains(got, "→ ln:en]") {
		t.Fatalf("выбор языка не открылся:\n%s", got)
	}
	e.press(t, userTg, 5, "ln:ru")
	if got := render(e.api.take()); !strings.Contains(got, appBtn) || !strings.Contains(got, "[Язык → lang]") {
		t.Fatalf("после выбора экран не на русском:\n%s", got)
	}
	if u, err := e.c.UserByTg(context.Background(), userTg); err != nil || u.Lang != "ru" {
		t.Fatalf("язык абонента %q (%v)", u.Lang, err)
	}
	e.set(t, "feature.lang", "false")
	e.press(t, userTg, 5, "m")
	if got := render(e.api.take()); strings.Contains(got, "→ lang]") {
		t.Errorf("кнопка языка при выключенном разделе:\n%s", got)
	}
}

// Режим app: контакт поддержки задан, а группы нет: «Поддержка» на экране «Открыть» сразу ведёт на контакт.
func TestAppModeSupportContact(t *testing.T) {
	e := newEnv(t)
	e.start(t)
	e.set(t, "bot.mode", "app", "support.contact", "@example_support")
	e.text(t, userTg, "/start")
	if got := render(e.api.take()); !strings.Contains(got, "↗ https://t.me/example_support]") || strings.Contains(got, "→ help") {
		t.Errorf("поддержка не ведёт на контакт:\n%s", got)
	}
}

// Режим app: кнопка уведомления открывает свой экран Mini App сразу, без экрана бота. Действие без экрана в Mini App
// (автоплатёж) остаётся кнопкой бота с меткой раздела. В текстовом режиме кнопки уведомлений прежние.
func TestAppModeNoticeOpensMiniApp(t *testing.T) {
	e := newEnv(t)
	u := e.start(t)
	notice := func(key string) string {
		t.Helper()
		if err := e.b.User(context.Background(), core.NotifyTask{UserID: u.ID, Key: key, Vars: map[string]string{"days": "3", "until": "01.02.2026", "amount": "10000"}}); err != nil {
			t.Fatal(err)
		}
		return render(e.api.take())
	}
	e.set(t, "bot.mode", "app")
	for _, c := range []struct{ key, want string }{
		{"notify.remind", appBtn + "#/buy]"},
		{"notify.bought", appBtn + "#/connect]"},
		{"notify.autorenew_ok", appBtn + "#/sub]"},
		{"notify.autorenew_fail", appBtn + "#/topup]"},
		{"notify.topup", appBtn + "#/history]"},
		{"notify.ref_bonus", appBtn + "#/ref]"},
		{"notify.recurring_on", "→ rec]"},
	} {
		if got := notice(c.key); !strings.Contains(got, c.want) {
			t.Errorf("%s: ждали %q:\n%s", c.key, c.want, got)
		}
	}
	e.set(t, "bot.mode", "text")
	if got := notice("notify.remind"); strings.Contains(got, appBtn) || !strings.Contains(got, "→ buy:n]") {
		t.Errorf("текстовый режим:\n%s", got)
	}
}

// Режим app: старая кнопка «Продлить» из уже отправленного напоминания открывает тарифы, «Назад» со сроков
// возвращает к ним же.
func TestAppModeNoticeButtons(t *testing.T) {
	e := newEnv(t)
	e.start(t)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 10000})
	e.set(t, "bot.mode", "app")
	e.press(t, userTg, 5, "buy:n")
	if got := render(e.api.take()); !strings.Contains(got, "Месяц") || strings.Contains(got, appBtn) {
		t.Fatalf("«Продлить» в режиме app не открыл тарифы:\n%s", got)
	}
	e.press(t, userTg, 5, data("bt", tr.ID))
	if got := render(e.api.take()); !strings.Contains(got, "→ buy:n]") {
		t.Fatalf("«Назад» со сроков ведёт мимо тарифов:\n%s", got)
	}
}

// Режим app: экран, открытый действием, ведёт дальше по разделам. В подписке из уведомления «Подключить» и «Продлить»
// открывают свои разделы, после оплаты «Подключить» тоже; «Меню» по-прежнему ведёт на экран app.
func TestAppModeActionButtons(t *testing.T) {
	e := newEnv(t)
	e.start(t)
	e.set(t, "bot.mode", "app")
	e.press(t, userTg, 5, "sub:n")
	got := render(e.api.take())
	if strings.Contains(got, appBtn) || !strings.Contains(got, "→ buy:n]") {
		t.Fatalf("подписка из уведомления:\n%s", got)
	}
	e.press(t, userTg, 5, "buy:n")
	if got := render(e.api.take()); strings.Contains(got, appBtn) {
		t.Fatalf("«Продлить» с подписки открыл экран app:\n%s", got)
	}
	e.set(t, "bot.mode", "text")
	e.press(t, userTg, 5, "sub")
	if got := render(e.api.take()); strings.Contains(got, ":n]") {
		t.Fatalf("метка в текстовом режиме:\n%s", got)
	}
}

// Метка noticeArg ставится только на кнопки разделов меню и своих страниц, один раз и в пределах данных Telegram.
func TestMarkAct(t *testing.T) {
	for _, c := range []struct{ name, in, want string }{
		{"подключить после оплаты", "con", "con:n"},
		{"раздел с аргументом", "buy:5", "buy:5:n"},
		{"своя страница", "pg:1", "pg:1:n"},
		{"уже с меткой", "sub:n", "sub:n"},
		{"меню", "m", "m"},
		{"поддержка", "help", "help"},
		{"действие", "bt:1", "bt:1"},
		{"аргументов под предел", "buy:1:2:3:4", "buy:1:2:3:4"},
		{"без данных", "", ""},
	} {
		if got := markAct(Button{Data: c.in}).Data; got != c.want {
			t.Errorf("%s: %q, ждали %q", c.name, got, c.want)
		}
	}
}

// Раздел Mini App выключен: бот остаётся текстовым, даже если режим app записан.
func TestAppModeNeedsFeature(t *testing.T) {
	e := newEnv(t)
	e.set(t, "bot.mode", "app", "feature.app", "false")
	e.text(t, userTg, "/start")
	if got := render(e.api.take()); strings.Contains(got, appBtn) || !menuShown(got) {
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

// Текст кнопки простой: подстановки с <, > и & (название приложения, кассы, тарифа) приходят в кнопку как есть,
// без HTML-экранирования. Свой пункт меню без ключа текста не трогается.
func TestButtonTextNotEscaped(t *testing.T) {
	e := newEnv(t)
	r := &req{lang: "ru"}
	s := e.b.dress(r, Screen{Rows: [][]Button{{
		{Key: "btn.add", Text: e.b.t(r, "btn.add", map[string]string{"app": "A&B <x>"})},
		{Key: "btn.gw_autopay", Text: e.b.t(r, "btn.gw_autopay", map[string]string{"title": "Карта \"Мир\" & СБП"})},
		{Text: "свой &amp; пункт"},
	}}})
	row := s.Rows[0]
	if !strings.Contains(row[0].Text, "A&B <x>") || !strings.Contains(row[1].Text, `Карта "Мир" & СБП`) {
		t.Errorf("текст кнопки экранирован: %q %q", row[0].Text, row[1].Text)
	}
	if row[2].Text != "свой &amp; пункт" {
		t.Errorf("свой пункт изменён: %q", row[2].Text)
	}
}
