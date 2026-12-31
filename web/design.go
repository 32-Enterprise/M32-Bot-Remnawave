package web

import (
	"bytes"
	"context"
	"io/fs"
	"net/http"
	"path"
	"regexp"
	"strings"
	"time"
)

// DesignFile это файл архива своего дизайна и тип, с которым его отдают.
type DesignFile struct {
	Data []byte
	Type string
}

// DesignFS находит файл архива дизайна по sha архива и пути внутри него. Нет архива или файла: false.
type DesignFS func(ctx context.Context, sha, name string) (DesignFile, bool)

const (
	// telegramWeb это Telegram Web: кабинет открывается в его фрейме, дизайн во фрейме кабинета, а frame-ancestors
	// проверяет всех предков.
	telegramWeb = "https://web.telegram.org"
	forever     = "public, max-age=31536000, immutable"
)

var designSHA = regexp.MustCompile(`^[0-9a-f]{64}$`)

// WithDesign отдаёт /design/ (архивы своего дизайна) и /design-sdk/ (SDK дизайна) раньше next. Адреса не проходят
// через ServeMux: его перенаправление на очищенный путь ушло бы без заголовков песочницы. origin это адрес
// сервиса https://<домен>; пусто: источники 'self'.
func WithDesign(files DesignFS, origin string, next http.Handler) http.Handler {
	sdk, err := fs.Sub(embedded, "build/design-sdk")
	if err != nil {
		panic(err) // имя папки в go:embed и здесь одно: ошибка может быть только при правке кода
	}
	return withDesign(files, sdk, origin, next)
}

func withDesign(files DesignFS, sdk fs.FS, origin string, next http.Handler) http.Handler {
	design := sandboxed(origin, designHandler(files))
	sdkFiles := sandboxed(origin, sdkHandler(sdk))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch p := r.URL.Path; {
		case under(p, "/design"):
			design.ServeHTTP(w, r)
		case under(p, "/design-sdk"):
			sdkFiles.ServeHTTP(w, r)
		default:
			next.ServeHTTP(w, r)
		}
	})
}

func under(p, prefix string) bool { return p == prefix || strings.HasPrefix(p, prefix+"/") }

// designHandler отдаёт файлы архива с /design/<sha>/. Страница только во фрейм, svg не адресом в браузере:
// архив нельзя открыть ссылкой и выдать за сайт бота. Файл по sha не меняется, поэтому кэш вечный.
func designHandler(files DesignFS) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !getOrHead(w, r) {
			return
		}
		sha, name, ok := designPath(r.URL.Path)
		if !ok || !shown(name, r) {
			http.NotFound(w, r)
			return
		}
		f, ok := files(r.Context(), sha, name)
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", f.Type)
		w.Header().Set("Cache-Control", forever)
		http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(f.Data))
	})
}

var sdkTypes = map[string]string{".js": "text/javascript; charset=utf-8", ".ts": "text/plain; charset=utf-8",
	".map": "application/json"}

// sdkHandler отдаёт SDK своего дизайна из сборки фронта (build/design-sdk): его грузят шаблон и дизайн со своего
// хостинга. Имя файла без хэша, поэтому кэш короткий. Нет сборки SDK: 404.
func sdkHandler(fsys fs.FS) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !getOrHead(w, r) {
			return
		}
		name := strings.TrimPrefix(r.URL.Path, "/design-sdk/")
		typ, ok := sdkTypes[path.Ext(name)]
		if !ok || !fs.ValidPath(name) || strings.Contains(name, "/") || strings.HasPrefix(name, ".") {
			http.NotFound(w, r)
			return
		}
		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", typ)
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(data))
	})
}

// sandboxed ставит заголовки песочницы до обработчика, поэтому их несёт любой ответ, в том числе 404 и отказ
// метода: CSP с sandbox и источниками только своего архива, CORS для статики без учётных данных (модули и шрифты
// из песочницы идут с Origin: null), запрет угадывать тип. X-Frame-Options нет: дизайн показывается во фрейме кабинета.
func sandboxed(origin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		sha, _, _ := designPath(r.URL.Path)
		h.Set("Content-Security-Policy", sandboxCSP(origin, sha))
		h.Set("Access-Control-Allow-Origin", "*")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

// sandboxCSP это политика архива. Источники полным адресом https://<домен>/design/<sha>/, а не 'self': в песочнице
// WebKit 'self' может не совпасть ни с чем. Без sha источников нет совсем. 'unsafe-inline' и 'unsafe-eval' внутри
// песочницы ничего не открывают: код и так чужой, политика держит данные абонента внутри.
func sandboxCSP(origin, sha string) string {
	csp := "sandbox allow-scripts allow-forms; default-src 'none'; "
	if sha != "" {
		base := "'self'"
		if origin != "" {
			base = origin + "/design/" + sha + "/"
		}
		csp += "script-src " + base + " 'unsafe-inline' 'unsafe-eval'; style-src " + base + " 'unsafe-inline'; " +
			"img-src " + base + " data: blob:; font-src " + base + " data:; media-src " + base + "; connect-src " + base + "; "
	}
	self := origin
	if self == "" {
		self = "'self'"
	}
	return csp + "frame-src 'none'; form-action 'none'; base-uri 'none'; frame-ancestors " + self + " " + telegramWeb
}

// designPath разбирает /design/<sha>/<путь>: адрес папки это её index.html. Путь с .., пустой частью
// или обратной косой не подходит.
func designPath(urlPath string) (sha, name string, ok bool) {
	rest, found := strings.CutPrefix(urlPath, "/design/")
	if !found {
		return "", "", false
	}
	sha, name, found = strings.Cut(rest, "/")
	if !designSHA.MatchString(sha) {
		return "", "", false
	}
	if !found {
		return sha, "", false
	}
	if name == "" || strings.HasSuffix(name, "/") {
		name += "index.html"
	}
	if strings.Contains(name, "\\") || !fs.ValidPath(name) {
		return sha, "", false
	}
	return sha, name, true
}

// shown говорит, можно ли отдать файл на этот запрос. Страница только во фрейм (без Sec-Fetch-Dest, старый WebView,
// тоже), svg не страницей в браузере: из картинки svg тоже можно собрать страницу под адресом бота.
func shown(name string, r *http.Request) bool {
	dest := r.Header.Get("Sec-Fetch-Dest")
	switch strings.ToLower(path.Ext(name)) {
	case ".html":
		return dest == "" || dest == "iframe"
	case ".svg":
		return dest != "document"
	}
	return true
}

func getOrHead(w http.ResponseWriter, r *http.Request) bool {
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		return true
	}
	w.Header().Set("Allow", "GET, HEAD")
	http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	return false
}
