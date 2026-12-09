package web

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"html"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// Theme это цвета страницы, которые сервер вшивает в index.html кабинета и админки, чтобы страница не мигала
// чужими цветами до загрузки скрипта: CSS-переменные светлой и тёмной стороны палитры. Fullscreen (app.fullscreen)
// и Style (app.style) кабинет получает метатегами: Mini App решает про полный экран Telegram и рисует первый кадр
// в своём виде до первого запроса к API. Design есть при виде «Свой»: кабинет сразу открывает его фрейм, а CSP
// кабинета пускает во фрейм только его. Origin это адрес сервиса https://<домен> для frame-src архива. Hosting это
// адрес своего хостинга из app.design_url при любом виде: CSP админки пускает его во фрейм превью карточки «Свой».
type Theme struct {
	// Name это название сервиса (core.AppName): заголовок вкладки, og:title и подпись иконки. Пусто: заголовок
	// из сборки.
	Name string
	// Icon это адрес иконки с версией (core.AppIconURL): ссылки на иконку в страницах и og:image. Пусто или не той
	// формы: адрес без версии.
	Icon        string
	Light, Dark []Var
	Fullscreen  bool
	Style       string
	Design      DesignSource
	Origin      string
	Hosting     string
}

// DesignSource это свой дизайн кабинета. Source: archive или url. URL у архива это /design/<sha>/index.html
// на домене бота, у своего хостинга адрес из app.design_url. Пусто: встроенный вид.
type DesignSource struct{ Source, URL string }

// Var это одна CSS-переменная: имя без «--» и цвет #rrggbb.
type Var struct{ Name, Hex string }

var (
	varName  = regexp.MustCompile(`^[a-z][a-z0-9-]{0,31}$`)
	varColor = regexp.MustCompile(`^#[0-9a-f]{6}$`)
	styleRe  = regexp.MustCompile(`^[a-z]{1,16}$`)
	// designPageRe это адрес страницы архива своего дизайна.
	designPageRe = regexp.MustCompile(`^/design/[0-9a-f]{64}/index\.html$`)
	// hostPortRe это хост с портом в адресе хостинга и сервиса: в CSP он идёт как есть.
	hostPortRe = regexp.MustCompile(`(?i)^[a-z0-9]([a-z0-9.-]*[a-z0-9])?(:[0-9]{1,5})?$`)
)

// themeStyle собирает CSS палитры. Каждое имя и значение проверяется: в стиль попадают только имена из
// [a-z0-9-] и цвета #rrggbb, так что выйти из <style> или из значения нечем. Одно неподходящее значение или
// пустая сторона отменяют вставку целиком.
func themeStyle(t Theme) (string, bool) {
	light, ok1 := themeVars(t.Light)
	dark, ok2 := themeVars(t.Dark)
	if !ok1 || !ok2 {
		return "", false
	}
	return ":root{" + light + "}:root[data-theme='dark']{" + dark + "}" +
		"@media (prefers-color-scheme: dark){:root:not([data-theme]){" + dark + "}}", true
}

func themeVars(vars []Var) (string, bool) {
	if len(vars) == 0 {
		return "", false
	}
	parts := make([]string, 0, len(vars))
	for _, v := range vars {
		if !varName.MatchString(v.Name) || !varColor.MatchString(v.Hex) {
			return "", false
		}
		parts = append(parts, "--"+v.Name+":"+v.Hex)
	}
	return strings.Join(parts, ";"), true
}

// withTheme вшивает палитру стилем перед </head> и отдаёт CSP, которая пускает ровно этот стиль по хэшу SHA-256.
// При неподходящем значении или без </head> страница и CSP остаются прежними.
func withTheme(page []byte, t Theme, csp string) ([]byte, string) {
	css, ok := themeStyle(t)
	if !ok {
		return page, csp
	}
	out, ok := beforeHead(page, "<style>"+css+"</style>")
	if !ok {
		return page, csp
	}
	sum := sha256.Sum256([]byte(css))
	return out, csp + "; style-src 'self' 'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
}

// withAppMeta вшивает в кабинет theme-color палитры, метатеги app.fullscreen, app.style и своего дизайна. Полный экран только true
// или false, вид только из строчных латинских букв, иначе его метатега нет и кабинет берёт вид по умолчанию.
// CSP метатеги не касается.
func withAppMeta(page []byte, t Theme) []byte {
	meta := themeColors(t) + `<meta name="worker-fullscreen" content="` + strconv.FormatBool(t.Fullscreen) + `">`
	if styleRe.MatchString(t.Style) {
		meta += `<meta name="worker-style" content="` + t.Style + `">`
	}
	if designOK(t.Design) {
		meta += `<meta name="worker-design-source" content="` + t.Design.Source + `">` +
			`<meta name="worker-design-url" content="` + html.EscapeString(t.Design.URL) + `">`
	}
	out, _ := beforeHead(page, meta)
	return out
}

// designOK проверяет свой дизайн перед вшиванием: адрес архива только путь /design/<sha>/index.html, адрес
// хостинга только https с хостом, без логина, пробелов, кавычек и угловых скобок. Иначе метатегов нет и кабинет
// рисует встроенный вид.
func designOK(d DesignSource) bool {
	switch d.Source {
	case "archive":
		return designPageRe.MatchString(d.URL)
	case "url":
		u, err := url.Parse(d.URL)
		return err == nil && u.Scheme == "https" && hostPortRe.MatchString(u.Host) && u.User == nil &&
			!strings.ContainsAny(d.URL, " \t\r\n<>\"'`\\")
	}
	return false
}

// withFrame добавляет в CSP кабинета frame-src своего дизайна: у архива только /design/ своего адреса, у своего
// хостинга ровно его источник. Без своего дизайна CSP прежняя. Без адреса сервиса архив пускается с 'self'.
func withFrame(csp string, t Theme) string {
	if !designOK(t.Design) {
		return csp
	}
	if t.Design.Source == "url" {
		u, _ := url.Parse(t.Design.URL) // designOK уже разобрал адрес
		return csp + "; frame-src https://" + u.Host
	}
	src := "'self'"
	if o, err := url.Parse(t.Origin); err == nil && o.Scheme == "https" && hostPortRe.MatchString(o.Host) && o.Path == "" {
		src = "https://" + o.Host + "/design/"
	}
	return csp + "; frame-src " + src
}

// withAdminFrame добавляет в CSP админки frame-src превью своего дизайна: архивы со своего адреса ('self')
// и ровно источник своего хостинга. Адрес хостинга не той формы или пустой: CSP прежняя, фрейм только 'self'
// из default-src.
func withAdminFrame(csp string, t Theme) string {
	if !designOK(DesignSource{Source: "url", URL: t.Hosting}) {
		return csp
	}
	u, _ := url.Parse(t.Hosting) // designOK уже разобрал адрес
	return csp + "; frame-src 'self' https://" + u.Host
}

// beforeHead вставляет кусок перед </head>. Без </head> страница остаётся прежней.
func beforeHead(page []byte, chunk string) ([]byte, bool) {
	i := bytes.Index(page, []byte("</head>"))
	if i < 0 {
		return page, false
	}
	out := make([]byte, 0, len(page)+len(chunk))
	out = append(out, page[:i]...)
	out = append(out, chunk...)
	return append(out, page[i:]...), true
}
