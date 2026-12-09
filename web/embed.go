// Package web вшивает собранный фронт в бинарник и отдаёт его: кабинет на /app/, админку на /admin/,
// общие файлы на /assets/. Без сборки (make web) бинарник тоже собирается и отвечает страницей «Фронт не собран».
package web

import (
	"bytes"
	"embed"
	"io/fs"
	"net/http"
	"path"
	"regexp"
	"strings"
	"time"
)

// В git лежит только build/README.txt, чтобы go build проходил без Node.js. `all:` берёт и файлы с точкой в имени.
//
//go:embed all:build
var embedded embed.FS

const notBuilt = `<!doctype html>
<html lang="ru"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>Фронт не собран</title></head>
<body><p>Фронт не собран: выполните make web</p></body></html>
`

// hashed это файл сборки с хэшем в имени: assets/app-DkQ3xYzA.js. Такой файл с новой версией получает новое имя,
// поэтому его можно кэшировать на год.
var hashed = regexp.MustCompile(`^assets/[^/]+-[A-Za-z0-9_-]{8,}\.[A-Za-z0-9]+$`)

// Handler отдаёт вшитый фронт. Подключается на "/app/", "/admin/" и "/assets/". theme отдаёт палитру, которую
// сервер вшивает в index.html при каждой отдаче, и для кабинета полный экран и вид; nil: страница без них.
func Handler(theme func() Theme) http.Handler {
	sub, err := fs.Sub(embedded, "build")
	if err != nil {
		panic(err) // имя папки в go:embed и здесь одно: ошибка может быть только при правке кода
	}
	return newHandler(sub, theme)
}

func newHandler(fsys fs.FS, theme func() Theme) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		secure(w.Header(), r.URL.Path)
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		name, ok := filePath(r.URL.Path)
		if !ok {
			if p := strings.Trim(r.URL.Path, "/"); p == "app" || p == "admin" {
				http.Redirect(w, r, "/"+p+"/", http.StatusMovedPermanently)
				return
			}
			http.NotFound(w, r)
			return
		}
		section, _, _ := strings.Cut(name, "/")
		if section != "assets" {
			if _, err := fs.Stat(fsys, section+"/index.html"); err != nil {
				serve(w, r, "index.html", []byte(notBuilt), http.StatusServiceUnavailable, "no-store")
				return
			}
		}
		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		if name == section+"/index.html" && theme != nil {
			t := theme()
			csp := w.Header().Get("Content-Security-Policy")
			data = withIcon(data, t)
			if section == "app" {
				data = withAppName(withAppMeta(data, t), t)
				csp = withFrame(csp, t)
			} else {
				data = withAdminName(data, t)
				csp = withAdminFrame(csp, t)
			}
			data, csp = withTheme(data, t, csp)
			w.Header().Set("Content-Security-Policy", csp)
		}
		cache := "no-cache"
		if hashed.MatchString(name) {
			cache = "public, max-age=31536000, immutable"
		}
		serve(w, r, name, data, http.StatusOK, cache)
	})
}

// Политики безопасности страниц. Кабинету нужен скрипт Telegram, показ во фрейме Telegram Web и фото профиля
// абонента с t.me (оттуда оно может уйти на telesco.pe), админке ни то ни другое: её нельзя встроить никуда.
// Админке нужны картинки data: для превью фото экрана в «Оформлении» (фото приходит в JSON); картинка скрипт
// не запускает. Фрейм админке нужен только для превью своего дизайна: frame-src со своим хостингом ставит
// withAdminFrame при отдаче страницы.
const (
	appCSP   = "default-src 'self'; script-src 'self' https://telegram.org; img-src 'self' https://t.me https://*.telesco.pe; frame-ancestors https://web.telegram.org"
	adminCSP = "default-src 'self'; script-src 'self'; img-src 'self' data:; frame-ancestors 'none'"
)

// secure ставит заголовки безопасности на любой ответ, в том числе 404 и заглушку.
func secure(h http.Header, urlPath string) {
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	switch {
	case strings.HasPrefix(urlPath, "/app"):
		h.Set("Content-Security-Policy", appCSP)
	case strings.HasPrefix(urlPath, "/admin"):
		h.Set("Content-Security-Policy", adminCSP)
	}
}

// filePath превращает адрес в путь внутри сборки. Отдаём только app/, admin/ и assets/: остальное в build
// (README.txt, манифест) наружу не уходит. Адрес папки это её index.html.
func filePath(urlPath string) (string, bool) {
	if !strings.HasPrefix(urlPath, "/") || strings.Contains(urlPath, "..") {
		return "", false
	}
	name := strings.TrimPrefix(path.Clean(urlPath), "/")
	if strings.HasSuffix(urlPath, "/") {
		name = path.Join(name, "index.html")
	}
	section, rest, found := strings.Cut(name, "/")
	if !found || rest == "" || strings.HasPrefix(rest, ".") {
		return "", false
	}
	switch section {
	case "app", "admin":
		return name, true
	case "assets":
		return name, !strings.HasSuffix(urlPath, "/")
	}
	return "", false
}

func serve(w http.ResponseWriter, r *http.Request, name string, data []byte, status int, cache string) {
	h := w.Header()
	h.Set("Cache-Control", cache)
	if status != http.StatusOK {
		h.Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(status)
		if r.Method != http.MethodHead {
			_, _ = w.Write(data) // ошибка записи значит, что клиент ушёл
		}
		return
	}
	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(data))
}
