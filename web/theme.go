package web

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"regexp"
	"strconv"
	"strings"
)

// Theme это цвета страницы, которые сервер вшивает в index.html кабинета и админки, чтобы страница не мигала
// чужими цветами до загрузки скрипта: CSS-переменные светлой и тёмной стороны палитры. Fullscreen (app.fullscreen)
// кабинет получает метатегом: Mini App решает про полный экран Telegram до первого запроса к API.
type Theme struct {
	Light, Dark []Var
	Fullscreen  bool
}

// Var это одна CSS-переменная: имя без «--» и цвет #rrggbb.
type Var struct{ Name, Hex string }

var (
	varName  = regexp.MustCompile(`^[a-z][a-z0-9-]{0,31}$`)
	varColor = regexp.MustCompile(`^#[0-9a-f]{6}$`)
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

// withFullscreen вшивает в кабинет метатег app.fullscreen. Значение только true или false, CSP метатег не касается.
func withFullscreen(page []byte, on bool) []byte {
	out, _ := beforeHead(page, `<meta name="worker-fullscreen" content="`+strconv.FormatBool(on)+`">`)
	return out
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
