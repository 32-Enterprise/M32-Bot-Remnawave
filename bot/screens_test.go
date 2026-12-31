package bot

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
	"github.com/32-Enterprise/worker/texts"
	"github.com/32-Enterprise/worker/tg"
)

func TestStartMenu(t *testing.T) {
	e := newEnv(t)
	e.set(t, "trial.enabled", "true", "trial.days", "3")
	e.text(t, userTg, "/start")
	golden(t, "menu_new", e.api.take())

	u, _ := e.c.UserByTg(context.Background(), userTg)
	if u.Lang != "ru" {
		t.Fatalf("язык не из Telegram: %q", u.Lang)
	}
	e.press(t, userTg, 101, "trial")
	e.api.take()
	e.press(t, userTg, 101, "m")
	golden(t, "menu_trial_taken", e.api.take())
}

// startAs шлёт /start от абонента с кодом языка Telegram code.
func (e *env) startAs(t *testing.T, code string) core.User {
	t.Helper()
	m := &tg.Message{MessageID: int(e.next()), From: &tg.User{ID: userTg, FirstName: "John", Username: "john", LanguageCode: code},
		Chat: tg.Chat{ID: userTg, Type: "private"}, Text: "/start"}
	if err := e.b.handle(context.Background(), tg.Update{UpdateID: e.upd, Message: m}); err != nil {
		t.Fatal(err)
	}
	u, err := e.c.UserByTg(context.Background(), userTg)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func TestLangFromTelegramCode(t *testing.T) {
	for code, want := range map[string]string{
		"ru": "ru", "uk": "ru", "be": "ru", "kk": "ru", "RU": "ru", "kk-KZ": "ru",
		"de": "en", "en": "en", "en-US": "en", "pt-BR": "en",
	} {
		e := newEnv(t)
		if u := e.startAs(t, code); u.Lang != want {
			t.Errorf("код %q: язык %q, ждали %q", code, u.Lang, want)
		}
	}
}

func TestLangEmptyCode(t *testing.T) {
	e := newEnv(t)
	if got := e.b.lang(""); got != "ru" {
		t.Fatalf("без настройки ждали ru, получили %q", got)
	}
	e.set(t, "lang.default", "en")
	if got := e.b.lang(""); got != "en" {
		t.Fatalf("ждали язык из настройки, получили %q", got)
	}
	if got := e.b.lang("kk"); got != "ru" {
		t.Fatalf("код kk должен давать ru, получили %q", got)
	}
}

func TestEnglishScreens(t *testing.T) {
	e := newEnv(t)
	e.set(t, "trial.enabled", "true", "trial.days", "3")
	u := e.startAs(t, "de")
	golden(t, "menu_new_en", e.api.take())

	tr := e.tariff(t, "Month", core.Period{Days: 30, Price: 25000})
	e.topup(t, u.ID, 30000)
	if _, err := coretest.Buy(context.Background(), e.c, u.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	e.sync(t)
	e.press(t, userTg, 101, "sub")
	golden(t, "sub_active_en", e.api.take())
}

func TestLangButtonAlwaysVisible(t *testing.T) {
	e := newEnv(t)
	e.start(t)
	e.press(t, userTg, 5, "m")
	if !strings.Contains(render(e.api.take()), "→ lang]") {
		t.Fatal("кнопки языка нет: языков два, она видна всегда")
	}
	e.press(t, userTg, 5, "ln:en")
	got := render(e.api.take())
	if !strings.Contains(got, "No subscription yet") || !menuShown(got) {
		t.Fatalf("меню не на английском: %s", got)
	}
	e.press(t, userTg, 5, "ln:ru")
	if got := render(e.api.take()); !strings.Contains(got, "Подписки пока нет") || !menuShown(got) {
		t.Fatalf("меню не вернулось на русский: %s", got)
	}
}

func TestRefLink(t *testing.T) {
	e := newEnv(t)
	inviter := e.start(t)
	friend := int64(2002)
	e.text(t, friend, "/start ref_"+inviter.RefCode)
	u, err := e.c.UserByTg(context.Background(), friend)
	if err != nil || u.ReferrerID != inviter.ID {
		t.Fatalf("пригласивший не записан: %d (%v)", u.ReferrerID, err)
	}
}

func TestPromoLink(t *testing.T) {
	e := newEnv(t)
	e.start(t)
	if _, err := e.c.SavePromo(context.Background(), e.c.ConsoleActor(), core.Promo{Code: "SPRING26", Kind: core.PromoMoney, Value: 10000, MaxUses: 1000, Active: true}); err != nil {
		t.Fatal(err)
	}
	e.text(t, userTg, "/start promo_SPRING26")
	got := render(e.api.take())
	if !strings.Contains(got, "на баланс зачислено 100 ₽") || !strings.Contains(got, "На балансе 100 ₽") {
		t.Fatalf("промокод ссылкой: %s", got)
	}
}

func TestStartGarbage(t *testing.T) {
	e := newEnv(t)
	e.start(t)
	for _, arg := range []string{"<script>", strings.Repeat("a", 70), "ref_", "paid_abc", "promo_a b"} {
		e.clock.Add(time.Second) // не упираться в защиту от флуда
		e.text(t, userTg, "/start "+arg)
		if got := render(e.api.take()); !menuShown(got) {
			t.Fatalf("%q: не меню: %s", arg, got)
		}
	}
}

func FuzzStartArg(f *testing.F) {
	for _, s := range []string{"ref_abc", "promo_X-1", "paid_42", "paid_-1", "_", "ref_<x>", "g_aaaaaaaaaaaaaaaaaaaaaaaaaa", "c_blog1",
		"web_0", "link_" + strings.Repeat("a", 60), "web_" + strings.Repeat("a", 61)} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		kind, val := startArg(s)
		if kind == "" {
			return
		}
		// Вход на сайт и привязка несут nonce до 60 знаков, остальные коды до 32.
		long := kind == "web" || kind == "link"
		known := long || kind == "ref" || kind == "promo" || kind == "paid" || kind == "g" || kind == "c"
		if len(s) > maxStartArg || !known || (long && !word(val, 1, 60, true)) || (!long && !word(val, 1, 32, true)) {
			t.Fatalf("принято плохое: %q", s)
		}
	})
}

func TestSubScreens(t *testing.T) {
	e := newEnv(t)
	u := e.start(t)
	e.press(t, userTg, 5, "sub")
	golden(t, "sub_none", e.api.take())

	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
	e.topup(t, u.ID, 30000)
	if _, err := coretest.Buy(context.Background(), e.c, u.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	e.sync(t)
	e.press(t, userTg, 5, "sub")
	golden(t, "sub_active", e.api.take())
}

func TestTrialChannel(t *testing.T) {
	e := newEnv(t)
	e.set(t, "trial.enabled", "true", "trial.days", "3", "trial.channel", "@news")
	e.start(t)
	e.api.member = "left"
	e.press(t, userTg, 5, "trial")
	golden(t, "trial_channel", e.api.take())

	e.api.member = "member"
	e.press(t, userTg, 5, "trial")
	golden(t, "trial_done", e.api.take())
}

func TestBuyFlow(t *testing.T) {
	e := newEnv(t)
	u := e.start(t)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
	e.topup(t, u.ID, 10000)
	e.press(t, userTg, 5, "buy")
	e.press(t, userTg, 5, "bt:"+strconv.FormatInt(tr.ID, 10))
	e.api.take()
	e.press(t, userTg, 5, "bp:"+strconv.FormatInt(tr.ID, 10)+":30")
	golden(t, "buy_need", e.api.take())

	e.topup(t, u.ID, 20000)
	e.press(t, userTg, 5, "bp:"+strconv.FormatInt(tr.ID, 10)+":30")
	golden(t, "buy_confirm", e.api.take())

	// Двойной клик по «Оплатить»: списано один раз.
	ok := "bok:" + strconv.FormatInt(tr.ID, 10) + ":30:25000"
	e.press(t, userTg, 5, ok)
	e.press(t, userTg, 5, ok)
	calls := e.api.take()
	if !strings.Contains(render(calls), "Уже обрабатываем") {
		t.Fatalf("второй клик не отбит: %s", render(calls))
	}
	if got, _ := e.c.UserByTg(context.Background(), userTg); got.Balance != 5000 {
		t.Fatalf("баланс после двойного клика %d, ждали 5000", got.Balance)
	}
}

func TestBuyOtherTariff(t *testing.T) {
	e := newEnv(t)
	u := e.start(t)
	a := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	b := e.tariff(t, "Год", core.Period{Days: 365, Price: 1000})
	e.topup(t, u.ID, 10000)
	if _, err := coretest.Buy(context.Background(), e.c, u.ID, a.ID, 30); err != nil {
		t.Fatal(err)
	}
	id := strconv.FormatInt(b.ID, 10)
	e.press(t, userTg, 5, "bp:"+id+":365")
	golden(t, "plan_queue_confirm", e.api.take())
	e.press(t, userTg, 5, "bok:"+id+":365:1000")
	if got := render(e.api.take()); !strings.Contains(got, "Тариф Год начнётся") {
		t.Fatalf("после оплаты смены: %s", got)
	}
	e.press(t, userTg, 5, "sub")
	golden(t, "sub_plan_queued", e.api.take())
	e.press(t, userTg, 5, "pcanok")
	if got, _ := e.c.UserByTg(context.Background(), userTg); got.Balance != 10000-100 {
		t.Fatalf("после отмены баланс %d", got.Balance)
	}
}

// Денег на другой тариф не хватает: экран недостачи тоже говорит, когда этот тариф начнётся.
func TestBuyOtherTariffNeedShowsStart(t *testing.T) {
	e := newEnv(t)
	u := e.start(t)
	a := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	b := e.tariff(t, "Год", core.Period{Days: 365, Price: 100000})
	e.topup(t, u.ID, 10000)
	if _, err := coretest.Buy(context.Background(), e.c, u.ID, a.ID, 30); err != nil {
		t.Fatal(err)
	}
	e.press(t, userTg, 5, data("bp", b.ID, 365))
	calls := e.api.take()
	if got := render(calls); !strings.Contains(got, "начнётся 31 января") || !strings.Contains(got, "Не хватает") {
		t.Fatalf("недостача без даты начала:\n%s", got)
	}
	golden(t, "plan_queue_need", calls)
}

func TestDevices(t *testing.T) {
	e := newEnv(t)
	u := e.start(t)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	e.topup(t, u.ID, 1000)
	if _, err := coretest.Buy(context.Background(), e.c, u.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	e.sync(t)
	sub, _ := e.c.Sub(context.Background(), u.ID)
	e.panel.AddFullDevice(sub.PanelUUID, core.PanelDevice{HWID: "h1", Platform: "iOS", Model: "iPhone"})
	e.panel.AddFullDevice(sub.PanelUUID, core.PanelDevice{HWID: "h2", Platform: "Android", Model: "Pixel"})
	e.press(t, userTg, 5, "dev")
	golden(t, "devices", e.api.take())

	// Список изменился с показа: бот не угадывает, а показывает свежий.
	e.press(t, userTg, 5, "devdel:1:3")
	if got := render(e.api.take()); !strings.Contains(got, "Список устройств изменился") {
		t.Fatalf("устаревшая кнопка отвязки: %s", got)
	}
	e.press(t, userTg, 5, "devdel:1:2")
	if got := render(e.api.take()); strings.Contains(got, "iPhone") || !strings.Contains(got, "Pixel") {
		t.Fatalf("отвязано не то устройство: %s", got)
	}
}

func TestBalanceRefPromo(t *testing.T) {
	e := newEnv(t)
	u := e.start(t)
	e.topup(t, u.ID, 50000)
	e.press(t, userTg, 5, "bal")
	golden(t, "balance", e.api.take())
	e.press(t, userTg, 5, "ref")
	got := render(e.api.take())
	if !strings.Contains(got, "https://t.me/workerbot?start=ref_"+u.RefCode) {
		t.Fatalf("реферальная ссылка: %s", got)
	}
	if !strings.Contains(got, "## Пригласите друга") || !strings.Contains(got, "| Приглашено | 0 |\n| Купили | 0 |\n| Заработано | 0 ₽ |") ||
		!strings.Contains(got, "[(primary) ") {
		t.Fatalf("экран приглашения: заголовок, таблица и кнопка копирования: %s", got)
	}
	if _, err := e.c.SavePromo(context.Background(), e.c.ConsoleActor(), core.Promo{Code: "BONUS7", Kind: core.PromoMoney, Value: 700, MaxUses: 1000, Active: true}); err != nil {
		t.Fatal(err)
	}
	e.press(t, userTg, 5, "promo")
	e.text(t, userTg, "bonus7")
	if got := render(e.api.take()); !strings.Contains(got, "на баланс зачислено 7 ₽") {
		t.Fatalf("промокод вводом: %s", got)
	}
}

func TestAutoRenewToggle(t *testing.T) {
	e := newEnv(t)
	u := e.start(t)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	e.topup(t, u.ID, 1000)
	if _, err := coretest.Buy(context.Background(), e.c, u.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	e.press(t, userTg, 5, "ar:1")
	if s, _ := e.c.Sub(context.Background(), u.ID); !s.AutoRenew {
		t.Fatal("автопродление не включилось")
	}
	e.press(t, userTg, 5, "ar:0")
	if s, _ := e.c.Sub(context.Background(), u.ID); s.AutoRenew {
		t.Fatal("автопродление не выключилось")
	}
}

func TestSetupCommands(t *testing.T) {
	e := newEnv(t)
	if err := e.b.Setup(context.Background()); err != nil {
		t.Fatal(err)
	}
	golden(t, "setup", e.api.take())
}

// TestNoUserStringsInCode проверяет, что в коде бота нет строк для абонента: всё через тексты по ключу.
// Строка с кириллицей вне вызова t и вне panic значит текст, который админ не сможет поправить.
func TestNoUserStringsInCode(t *testing.T) {
	files, _ := filepath.Glob("*.go")
	keys := map[string]bool{}
	for _, d := range texts.Defs() {
		keys[d.Key] = true
	}
	fset := token.NewFileSet()
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		file, err := parser.ParseFile(fset, f, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if ok {
				if id, isID := call.Fun.(*ast.Ident); isID && id.Name == "panic" {
					return false
				}
				// Журнал и внутренние ошибки абонент не видит.
				if sel, isSel := call.Fun.(*ast.SelectorExpr); isSel {
					if x, isX := sel.X.(*ast.SelectorExpr); isX && x.Sel.Name == "log" {
						return false
					}
					if x, isX := sel.X.(*ast.Ident); isX && x.Name == "errors" && sel.Sel.Name == "New" {
						return false
					}
					// Подсказку к своей проверке настройки видит админ в админке, а не абонент.
					if x, isX := sel.X.(*ast.Ident); isX && x.Name == "settings" && sel.Sel.Name == "Bad" {
						return false
					}
				}
				if sel, isSel := call.Fun.(*ast.SelectorExpr); isSel && (sel.Sel.Name == "t" || sel.Sel.Name == "btn") && len(call.Args) > 1 {
					if lit, isLit := call.Args[1].(*ast.BasicLit); isLit {
						key, _ := strconv.Unquote(lit.Value)
						if !keys[key] {
							t.Errorf("%s: текста с ключом %q нет в texts", fset.Position(lit.Pos()), key)
						}
					}
				}
			}
			lit, ok := n.(*ast.BasicLit)
			if ok && lit.Kind == token.STRING && strings.IndexFunc(lit.Value, func(r rune) bool { return unicode.Is(unicode.Cyrillic, r) }) >= 0 {
				t.Errorf("%s: строка для абонента в коде: %s", fset.Position(lit.Pos()), lit.Value)
			}
			return true
		})
	}
}

func TestEveryCoreErrorHasText(t *testing.T) {
	keys := map[string]bool{}
	for _, d := range texts.Defs() {
		keys[d.Key] = true
	}
	for _, e := range core.Errors() {
		if !keys[e.Key] {
			t.Errorf("у ошибки %s нет текста %s", e.Code, e.Key)
		}
	}
}

func TestValuesEscaped(t *testing.T) {
	e := newEnv(t)
	e.start(t)
	tr := e.tariff(t, "<b>Хак</b>", core.Period{Days: 30, Price: 100})
	e.press(t, userTg, 5, "bt:"+strconv.FormatInt(tr.ID, 10))
	got := render(e.api.take())
	if !strings.Contains(got, "&lt;b&gt;Хак&lt;/b&gt;") {
		t.Fatalf("название тарифа не экранировано: %s", got)
	}
}

// В мягком доступе экран подписки говорит об этом, а не «закончилась».
func TestGraceStatus(t *testing.T) {
	e := newEnv(t)
	u := e.start(t)
	e.set(t, "grace.enabled", "true", "grace.squads", "22222222-2222-4222-8222-222222222222", "grace.days", "3")
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
	e.topup(t, u.ID, 30000)
	if _, err := coretest.Buy(context.Background(), e.c, u.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	e.sync(t)
	e.clock.Add(31 * 24 * time.Hour)
	if _, err := e.c.ExpireDue(context.Background()); err != nil {
		t.Fatal(err)
	}
	e.press(t, userTg, 5, "sub")
	golden(t, "sub_grace", e.api.take())
	e.press(t, userTg, 5, "m")
	if got := render(e.api.take()); !strings.Contains(got, "ограниченном режиме") {
		t.Fatalf("меню: %s", got)
	}
}

// Устройство с именем, приложением и временем подключения; переименование идёт кнопкой и текстом.
func TestDeviceRename(t *testing.T) {
	e := newEnv(t)
	u := e.start(t)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	e.topup(t, u.ID, 1000)
	if _, err := coretest.Buy(context.Background(), e.c, u.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	e.sync(t)
	sub, _ := e.c.Sub(context.Background(), u.ID)
	e.panel.AddFullDevice(sub.PanelUUID, core.PanelDevice{HWID: "h1", Platform: "Android", Model: "Pixel 8",
		UserAgent: "Happ/2.5.0", UpdatedAt: e.clock.Now().Add(-26 * time.Hour)})
	e.press(t, userTg, 5, "dev")
	if got := render(e.api.take()); !strings.Contains(got, "Android, Happ, вчера") {
		t.Fatalf("подробности устройства: %s", got)
	}

	e.press(t, userTg, 5, "devren:1:1")
	if got := render(e.api.take()); !strings.Contains(got, "Как назвать устройство «Pixel 8»") {
		t.Fatalf("вопрос об имени: %s", got)
	}
	e.text(t, userTg, "Телефон <мамы>")
	shown := e.api.take()
	if got := render(shown); !strings.Contains(got, "<b>Телефон &lt;мамы&gt;</b>") {
		t.Fatalf("имя не показано или не экранировано: %s", got)
	}
	golden(t, "devices_named", shown)

	// Слишком длинное имя: своя ошибка, имя прежнее, бот ждёт имя дальше. Стикер вместо имени имя не снимает.
	e.press(t, userTg, 5, "devren:1:1")
	e.api.take()
	e.text(t, userTg, strings.Repeat("я", 40))
	long := e.api.take()
	golden(t, "devices_name_long", long)
	e.raw(t, stickerMsg)
	if got := render(e.api.take()); !strings.Contains(got, "текстом") {
		t.Fatalf("стикер вместо имени: %s", got)
	}
	e.text(t, userTg, "Ноутбук")
	if got := render(e.api.take()); !strings.Contains(got, "<b>Ноутбук</b>") {
		t.Fatalf("вторая попытка не стала именем: %s", got)
	}
	// «-» снимает имя.
	e.press(t, userTg, 5, "devren:1:1")
	e.api.take()
	e.text(t, userTg, "-")
	if got := render(e.api.take()); !strings.Contains(got, "<b>Pixel 8</b>") {
		t.Fatalf("имя не снято: %s", got)
	}
	// Список изменился с показа: бот показывает свежий и ничего не называет.
	e.press(t, userTg, 5, "devren:2:2")
	if got := render(e.api.take()); !strings.Contains(got, "Список устройств изменился") {
		t.Fatalf("устаревшая кнопка: %s", got)
	}
}

// Больше двадцати устройств листаются: на экране не больше двадцати, кнопок не больше предела Telegram.
func TestDevicesPaging(t *testing.T) {
	e := newEnv(t)
	u := e.start(t)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	e.topup(t, u.ID, 1000)
	if _, err := coretest.Buy(context.Background(), e.c, u.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	e.sync(t)
	sub, _ := e.c.Sub(context.Background(), u.ID)
	for i := range 45 {
		e.panel.AddFullDevice(sub.PanelUUID, core.PanelDevice{HWID: "h" + strconv.Itoa(i), Platform: "Android", Model: "Pixel " + strconv.Itoa(i+1)})
	}
	e.press(t, userTg, 5, "dev")
	first := e.api.take()
	got := render(first)
	if !strings.Contains(got, "Pixel 20") || strings.Contains(got, "Pixel 21<") || !strings.Contains(got, "Дальше") || strings.Contains(got, "Раньше") {
		t.Fatalf("первая страница: %s", got)
	}
	buttons := 0
	for _, row := range first[0].markup.InlineKeyboard {
		buttons += len(row)
		for _, b := range row {
			if len(b.CallbackData) > 64 {
				t.Fatalf("данные кнопки длиннее 64 байт: %s", b.CallbackData)
			}
		}
	}
	if buttons > 100 {
		t.Fatalf("кнопок %d", buttons)
	}
	e.press(t, userTg, 5, "dev:3")
	got = render(e.api.take())
	if !strings.Contains(got, "Pixel 45") || strings.Contains(got, "Pixel 40<") || strings.Contains(got, "Дальше") || !strings.Contains(got, "Раньше → dev:2") {
		t.Fatalf("последняя страница: %s", got)
	}
	// Отвязка устройства со второй страницы оставляет на ней же.
	e.press(t, userTg, 5, "devdel:21:45")
	got = render(e.api.take())
	if !strings.Contains(got, "Pixel 22") || strings.Contains(got, "Pixel 21<") || !strings.Contains(got, "Раньше → dev:1") {
		t.Fatalf("после отвязки: %s", got)
	}
	// Страница за пределом показывает последнюю.
	e.press(t, userTg, 5, "dev:99")
	if got = render(e.api.take()); !strings.Contains(got, "Pixel 45") {
		t.Fatalf("страница за пределом: %s", got)
	}
}

func TestPaySupport(t *testing.T) {
	e := newEnv(t)
	e.start(t)
	e.api.take()
	e.text(t, userTg, "/paysupport")
	golden(t, "paysupport", e.api.take())
}

func TestPaySupportEnglish(t *testing.T) {
	e := newEnv(t)
	e.startAs(t, "de")
	e.api.take()
	e.text(t, userTg, "/paysupport")
	golden(t, "paysupport_en", e.api.take())
}
