package web

import (
	"bytes"
	"html"
	"net/url"
	"regexp"
)

// iconPath это адрес иконки кабинета, его отдаёт сервер (api.Manifest).
const iconPath = "/app/icon.png"

// iconRe это адрес иконки с версией из core.AppIconURL: в атрибут идёт только он.
var iconRe = regexp.MustCompile(`^/app/icon\.png\?v=[A-Za-z0-9_-]{1,64}$`)

// iconOf это адрес иконки для страницы: с версией, если она той формы, иначе без неё.
func iconOf(t Theme) string {
	if iconRe.MatchString(t.Icon) {
		return t.Icon
	}
	return iconPath
}

// withIcon ставит версию в ссылки на иконку (icon, apple-touch-icon): сборка ссылается на адрес без неё.
func withIcon(page []byte, t Theme) []byte {
	return bytes.ReplaceAll(page, []byte(`href="`+iconPath+`"`), []byte(`href="`+iconOf(t)+`"`))
}

// withAppName вшивает в кабинет название сервиса: заголовок вкладки, og:title и og:image для превью ссылки,
// apple-mobile-web-app-title для подписи иконки на экране «Домой». Название экранируется. Пустое: страница прежняя.
func withAppName(page []byte, t Theme) []byte {
	if t.Name == "" {
		return page
	}
	name := html.EscapeString(t.Name)
	page = withTitle(page, name)
	out, _ := beforeHead(page, `<meta property="og:title" content="`+name+`">`+
		`<meta property="og:image" content="`+html.EscapeString(iconURL(t.Origin, iconOf(t)))+`">`+
		`<meta name="apple-mobile-web-app-title" content="`+name+`">`)
	return out
}

// withAdminName ставит админке заголовок вкладки с названием сервиса. Пустое название: страница прежняя.
func withAdminName(page []byte, t Theme) []byte {
	if t.Name == "" {
		return page
	}
	return withTitle(page, html.EscapeString(t.Name)+": админка")
}

// themeColors это метатеги theme-color кабинета: фон светлой и тёмной стороны палитры. Сторона без фона или
// с чужим значением не даёт метатега, и браузер красит строку сам.
func themeColors(t Theme) string {
	out := ""
	for _, side := range []struct {
		vars   []Var
		scheme string
	}{{t.Light, "light"}, {t.Dark, "dark"}} {
		for _, v := range side.vars {
			if v.Name == "bg" && varColor.MatchString(v.Hex) {
				out += `<meta name="theme-color" content="` + v.Hex + `" media="(prefers-color-scheme: ` + side.scheme + `)">`
			}
		}
	}
	return out
}

// iconURL это полный адрес иконки icon для og:image. Адрес сервиса не https или с путём: путь от корня.
func iconURL(origin, icon string) string {
	if o, err := url.Parse(origin); err == nil && o.Scheme == "https" && hostPortRe.MatchString(o.Host) && o.Path == "" {
		return "https://" + o.Host + icon
	}
	return icon
}

// withTitle меняет текст <title> на уже экранированный title. Заголовка нет: он ставится перед </head>.
func withTitle(page []byte, title string) []byte {
	start := bytes.Index(page, []byte("<title>"))
	end := bytes.Index(page, []byte("</title>"))
	if start < 0 || end < start {
		out, _ := beforeHead(page, "<title>"+title+"</title>")
		return out
	}
	start += len("<title>")
	out := make([]byte, 0, len(page)+len(title))
	out = append(out, page[:start]...)
	out = append(out, title...)
	return append(out, page[end:]...)
}
