package web

import (
	"bytes"
	"html"
	"net/url"
)

// iconPath это адрес иконки кабинета, его отдаёт сервер (api.Manifest).
const iconPath = "/app/icon.png"

// withAppName вшивает в кабинет название сервиса: заголовок вкладки, og:title и og:image для превью ссылки,
// apple-mobile-web-app-title для подписи иконки на экране «Домой». Название экранируется. Пустое: страница прежняя.
func withAppName(page []byte, t Theme) []byte {
	if t.Name == "" {
		return page
	}
	name := html.EscapeString(t.Name)
	page = withTitle(page, name)
	out, _ := beforeHead(page, `<meta property="og:title" content="`+name+`">`+
		`<meta property="og:image" content="`+html.EscapeString(iconURL(t.Origin))+`">`+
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

// iconURL это полный адрес иконки для og:image. Адрес сервиса не https или с путём: путь от корня.
func iconURL(origin string) string {
	if o, err := url.Parse(origin); err == nil && o.Scheme == "https" && hostPortRe.MatchString(o.Host) && o.Path == "" {
		return "https://" + o.Host + iconPath
	}
	return iconPath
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
