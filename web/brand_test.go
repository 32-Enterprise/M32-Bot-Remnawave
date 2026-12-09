package web

import (
	"strings"
	"testing"
)

// Кабинет получает название в заголовок вкладки, og:title и подпись иконки на экране «Домой» iOS, а og:image
// ведёт на иконку по полному адресу. Название экранируется: из заголовка и атрибута им не выйти.
func TestAppNameMeta(t *testing.T) {
	th := goodTheme()
	th.Name = `Север <b>"VPN"</b>`
	th.Origin = "https://vpn.example.com"
	th.Icon = "/app/icon.png?v=default-1f6f5c-f3f0ea"
	body := get(newHandler(page(), func() Theme { return th }), "GET", "/app/").Body.String()
	esc := "Север &lt;b&gt;&#34;VPN&#34;&lt;/b&gt;"
	for _, want := range []string{
		"<title>" + esc + "</title>",
		`<meta property="og:title" content="` + esc + `">`,
		`<meta name="apple-mobile-web-app-title" content="` + esc + `">`,
		`<meta property="og:image" content="https://vpn.example.com/app/icon.png?v=default-1f6f5c-f3f0ea">`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("нет %s:\n%s", want, body)
		}
	}
	if strings.Contains(body, "<title>к</title>") || strings.Count(body, "<title>") != 1 {
		t.Errorf("прежний заголовок остался:\n%s", body)
	}
	if strings.Contains(body, "<b>") {
		t.Errorf("название не экранировано:\n%s", body)
	}
	// Без адреса сервиса иконка идёт путём от корня, без версии адрес без неё.
	th.Origin, th.Icon = "", ""
	body = get(newHandler(page(), func() Theme { return th }), "GET", "/app/").Body.String()
	if !strings.Contains(body, `<meta property="og:image" content="/app/icon.png">`) {
		t.Errorf("og:image без адреса сервиса:\n%s", body)
	}
}

// Админка получает заголовок вкладки с названием, без og-тегов. Страница без <title> получает его перед </head>.
func TestAdminNameTitle(t *testing.T) {
	th := goodTheme()
	th.Name = "Север & Ко"
	body := get(newHandler(page(), func() Theme { return th }), "GET", "/admin/").Body.String()
	if !strings.Contains(body, "<title>Север &amp; Ко: админка</title>") || strings.Contains(body, "og:") {
		t.Errorf("заголовок админки:\n%s", body)
	}
}

// Пустое название ничего не меняет: заголовок из сборки остаётся.
func TestEmptyNameKeepsTitle(t *testing.T) {
	body := get(newHandler(page(), goodTheme), "GET", "/app/").Body.String()
	if !strings.Contains(body, "<title>к</title>") || strings.Contains(body, "og:title") {
		t.Errorf("без названия:\n%s", body)
	}
}

// Цвет строки браузера и шапки телефона (theme-color) кабинет берёт из фона палитры бренда, светлой и тёмной
// стороны. Чужое значение не вшивается. Админке он не нужен.
func TestThemeColorMeta(t *testing.T) {
	th := goodTheme()
	body := get(newHandler(page(), func() Theme { return th }), "GET", "/app/").Body.String()
	for _, want := range []string{
		`<meta name="theme-color" content="#f3f0ea" media="(prefers-color-scheme: light)">`,
		`<meta name="theme-color" content="#121413" media="(prefers-color-scheme: dark)">`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("нет %s:\n%s", want, body)
		}
	}
	if admin := get(newHandler(page(), func() Theme { return th }), "GET", "/admin/").Body.String(); strings.Contains(admin, "theme-color") {
		t.Errorf("theme-color в админке:\n%s", admin)
	}
	th.Dark = []Var{{"bg", `#000"><script>`}}
	body = get(newHandler(page(), func() Theme { return th }), "GET", "/app/").Body.String()
	if strings.Contains(body, "script") || strings.Contains(body, "prefers-color-scheme: dark") {
		t.Errorf("чужой цвет вшит:\n%s", body)
	}
}

// Ссылки на иконку в страницах кабинета и админки получают адрес с версией: после новой иконки или палитры браузер
// и телефон берут новую картинку. Адрес не той формы не вшивается.
func TestIconLinksVersioned(t *testing.T) {
	links := `<link rel="icon" type="image/png" href="/app/icon.png" /><link rel="apple-touch-icon" href="/app/icon.png" />`
	fs := page()
	fs["app/index.html"].Data = []byte("<html><head>" + links + "</head><body></body></html>")
	fs["admin/index.html"].Data = []byte(`<html><head><link rel="icon" href="/app/icon.png" /></head><body></body></html>`)
	for _, tc := range []struct{ icon, want string }{
		{"/app/icon.png?v=lq3k2-2048", `href="/app/icon.png?v=lq3k2-2048"`},
		{`/app/icon.png?v=1"><script>`, `href="/app/icon.png"`},
		{"https://evil.example/x.png", `href="/app/icon.png"`},
		{"", `href="/app/icon.png"`},
	} {
		th := goodTheme()
		th.Icon = tc.icon
		app := get(newHandler(fs, func() Theme { return th }), "GET", "/app/").Body.String()
		admin := get(newHandler(fs, func() Theme { return th }), "GET", "/admin/").Body.String()
		if strings.Count(app, tc.want) != 2 || strings.Count(admin, tc.want) != 1 || strings.Contains(app+admin, "script") {
			t.Errorf("%q: ждали %s\n%s\n%s", tc.icon, tc.want, app, admin)
		}
	}
}
