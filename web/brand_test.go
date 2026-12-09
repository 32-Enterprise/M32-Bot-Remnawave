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
	body := get(newHandler(page(), func() Theme { return th }), "GET", "/app/").Body.String()
	esc := "Север &lt;b&gt;&#34;VPN&#34;&lt;/b&gt;"
	for _, want := range []string{
		"<title>" + esc + "</title>",
		`<meta property="og:title" content="` + esc + `">`,
		`<meta name="apple-mobile-web-app-title" content="` + esc + `">`,
		`<meta property="og:image" content="https://vpn.example.com/app/icon.png">`,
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
	// Без адреса сервиса иконка идёт путём от корня.
	th.Origin = ""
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
