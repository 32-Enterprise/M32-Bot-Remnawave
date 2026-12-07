package bot

import (
	"strings"
	"testing"
)

func TestCheckMenu(t *testing.T) {
	cases := []struct {
		name, v string
		ok      bool
	}{
		{"пусто: меню как было", "", true},
		{"обычная", `[["sub","con"],["buy"],["c:1","c:2"]]`, true},
		{"с пунктом app", `[["app","sub"],["buy"]]`, true},
		{"app дважды", `[["app","sub"],["buy","app"]]`, false},
		{"без покупки", `[["sub","con"]]`, false},
		{"без подписки", `[["buy"]]`, false},
		{"четыре в ряду", `[["sub","con","buy","bal"]]`, false},
		{"пустой ряд", `[["sub","buy"],[]]`, false},
		{"повтор", `[["sub","buy"],["sub"]]`, false},
		{"неизвестный пункт", `[["sub","buy","nope"]]`, false},
		{"свой пункт не числом", `[["sub","buy","c:x"]]`, false},
		{"не JSON", `[["sub"`, false},
	}
	for _, tc := range cases {
		if got := checkMenu(tc.v) == nil; got != tc.ok {
			t.Errorf("%s: принято=%v, ждали %v", tc.name, got, tc.ok)
		}
	}
	rows := make([]string, 0, maxMenuRows+1)
	for range maxMenuRows + 1 {
		rows = append(rows, `["ref"]`)
	}
	if checkMenu(`[["sub","buy"],`+strings.Join(rows, ",")+`]`) == nil {
		t.Error("рядов больше предела принято")
	}
}

func TestCheckCustom(t *testing.T) {
	long := strings.Repeat("а", maxPageBody+1)
	cases := []struct {
		name, v string
		ok      bool
	}{
		{"пусто", "", true},
		{"ссылка и страница", `[{"id":1,"text":"Канал","url":"https://t.me/kivic"},{"id":2,"text":"Правила","emoji":"📜","title":"Правила","body":"<b>1.</b> Не делиться"}]`, true},
		{"http", `[{"id":1,"text":"Сайт","url":"http://example.com"}]`, false},
		{"ссылка с пробелом", `[{"id":1,"text":"Сайт","url":"https://a b"}]`, false},
		{"и ссылка, и страница", `[{"id":1,"text":"x","url":"https://a","title":"t","body":"b"}]`, false},
		{"ни того ни другого", `[{"id":1,"text":"x"}]`, false},
		{"страница без заголовка", `[{"id":1,"text":"x","body":"b"}]`, false},
		{"длинный текст страницы", `[{"id":1,"text":"x","title":"t","body":"` + long + `"}]`, false},
		{"пустая кнопка", `[{"id":1,"text":"","url":"https://a"}]`, false},
		{"повтор id", `[{"id":1,"text":"a","url":"https://a"},{"id":1,"text":"b","url":"https://b"}]`, false},
		{"id вне пределов", `[{"id":0,"text":"a","url":"https://a"}]`, false},
		{"чужой цвет", `[{"id":1,"text":"a","url":"https://a","style":"red"}]`, false},
		{"чужое поле", `[{"id":1,"text":"a","url":"https://a","color":"red"}]`, false},
	}
	for _, tc := range cases {
		if got := checkCustom(tc.v) == nil; got != tc.ok {
			t.Errorf("%s: принято=%v, ждали %v", tc.name, got, tc.ok)
		}
	}
	many := make([]string, 0, maxCustom+1)
	for i := range maxCustom + 1 {
		many = append(many, `{"id":`+itoa(int64(i+1))+`,"text":"a","url":"https://a"}`)
	}
	if checkCustom("["+strings.Join(many, ",")+"]") == nil {
		t.Error("своих пунктов больше предела принято")
	}
}

// Меню по раскладке владельца: свои ряды, свои ссылки и страницы, неположенное пропущено, пустой ряд пропал.
func TestMenuByLayout(t *testing.T) {
	e := newEnv(t)
	e.set(t, "bot.custom", `[{"id":1,"text":"Канал","emoji":"📣","url":"https://t.me/kivic"},{"id":2,"text":"Правила","style":"primary","title":"Правила сервиса","body":"<b>Коротко</b>\n\nНе делитесь ссылкой"}]`,
		"bot.menu", `[["buy","sub"],["trial"],["c:1","c:2","c:9"],["ref"]]`, "feature.referrals", "false")
	e.start(t)
	e.press(t, userTg, 5, "m")
	golden(t, "menu_layout", e.api.take())
	e.press(t, userTg, 5, "pg:2")
	golden(t, "custom_page", e.api.take())
	e.press(t, userTg, 5, "pg:9")
	if got := render(e.api.take()); !strings.Contains(got, "## Главное меню") {
		t.Fatalf("удалённая страница должна вести в меню: %s", got)
	}
	e.set(t, "trial.enabled", "false")
	e.press(t, userTg, 5, "m")
	if got := render(e.api.take()); strings.Contains(got, "→ trial]") || strings.Count(got, "\n[") != 2 {
		t.Fatalf("ряд неположенного пробного должен пропасть: %s", got)
	}
}

// Разбор раскладки и своих пунктов терпит любой ввод: принятая проверкой раскладка соблюдает пределы, и меню
// по ней собирается без паники.
func FuzzMenuLayout(f *testing.F) {
	for _, s := range []string{`[["sub","buy"]]`, `[["c:1","sub","buy"],["trial"]]`, `[[]]`, `{}`, `[["c:01","c:99"]]`} {
		f.Add(s, `[{"id":1,"text":"a","url":"t.me/x"}]`)
	}
	f.Fuzz(func(t *testing.T, menu, custom string) {
		if checkMenu(menu) == nil && strings.TrimSpace(menu) != "" {
			rows := parseMenu(menu)
			if len(rows) == 0 || len(rows) > maxMenuRows {
				t.Fatalf("принята раскладка из %d рядов", len(rows))
			}
			for _, row := range rows {
				if len(row) == 0 || len(row) > maxMenuInRow {
					t.Fatalf("принят ряд из %d", len(row))
				}
			}
		}
		if checkCustom(custom) == nil {
			for _, c := range parseCustom(custom) {
				if c.URL != "" && !strings.HasPrefix(fullURL(c.URL), "https://") {
					t.Fatalf("принята ссылка %q", c.URL)
				}
			}
		}
	})
}

// Пункт app в первом ряду: кнопка открывает Mini App. Раздел Mini App выключен: пункт пропадает.
func TestMenuAppItem(t *testing.T) {
	e := newEnv(t)
	e.set(t, "bot.menu", `[["app","sub"],["buy"]]`)
	e.start(t)
	e.press(t, userTg, 5, "m")
	golden(t, "menu_app_item", e.api.take())
	e.set(t, "feature.app", "false")
	e.press(t, userTg, 5, "m")
	if got := render(e.api.take()); strings.Contains(got, "▣") || !strings.Contains(got, "→ sub]") {
		t.Fatalf("пункт app при выключенном разделе: %s", got)
	}
	e.set(t, "feature.app", "true", "bot.mode", "app")
	e.press(t, userTg, 5, "m")
	if got := render(e.api.take()); strings.Contains(got, "Открыть приложение ▣") || strings.Contains(got, "→ sub]") {
		t.Fatalf("в режиме app меню нет: %s", got)
	}
}

// PUBLIC_URL не на https: Telegram не принимает кнопку web_app на http и отклонил бы всё сообщение. Пункт app
// пропадает, режим app не включается, кнопка меню остаётся списком команд, меню работает.
func TestAppNeedsHTTPS(t *testing.T) {
	e := newEnv(t)
	e.b.url = "http://vpn.example"
	e.set(t, "bot.menu", `[["app","sub"],["buy"]]`, "app.miniapp", "true")
	e.start(t)
	e.press(t, userTg, 5, "m")
	if got := render(e.api.take()); strings.Contains(got, "▣") || !strings.Contains(got, "→ sub]") {
		t.Fatalf("пункт app на http: %s", got)
	}
	e.set(t, "bot.mode", "app")
	e.press(t, userTg, 5, "sub")
	if got := render(e.api.take()); strings.Contains(got, "▣") || strings.Contains(got, "Открыть") {
		t.Fatalf("режим app на http: %s", got)
	}
	if b := e.b.wantMenuButton(); b != (menuButton{}) {
		t.Fatalf("кнопка меню на http: %+v", b)
	}
}
