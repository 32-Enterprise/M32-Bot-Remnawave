package api

import (
	"mime"
	"net/http"
	"strings"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/guard"
)

// SessionCookie это имя cookie сессии. Кабинет и админка ставят её на свои пути (/api/app, /api/admin).
const SessionCookie = "worker_session"

// sessionRate это предел запросов в секунду на одну сессию. Живому человеку хватает с запасом,
// скрипт, который долбит API, упирается в него.
const sessionRate = 10

// admit это проверки, общие для каждого запроса: не с нашей ли страницы, частота и защита от подделки.
// Все проверки идут до обработчика, тело к этому времени не прочитано.
func (s *Server) admit(r *http.Request) error {
	if err := fromOwnPage(r); err != nil {
		return err
	}
	if !s.limit.Allow(s.sessionKey(r)) {
		return core.ErrTooManyTries
	}
	return checkOrigin(r)
}

// sessionKey это то, по чему считается частота: номер проверенной сессии, а без неё IP (IPv6 по сети /64).
// Токен, который сервер не признал, ключа не получает: случайные токены не плодят счётчики.
func (s *Server) sessionKey(r *http.Request) string {
	if s.deps.SessionID != nil {
		if id := s.deps.SessionID(r); id != "" {
			return "s:" + id
		}
	}
	return "ip:" + guard.Key(r.RemoteAddr)
}

// fromOwnPage отказывает запросу, который браузер прислал не с нашей страницы: Origin: null (песочница своего
// дизайна, чужой фрейм с sandbox) и Sec-Fetch-Site cross-site или same-site (чужой сайт или соседний поддомен).
// Наши страницы шлют same-origin, адресная строка none. Запрос без этих заголовков (бот, старый браузер) идёт
// дальше: изменяющий запрос всё равно проверит checkOrigin. Отказ до счётчика частоты: чужой сайт его не тратит.
func fromOwnPage(r *http.Request) error {
	if r.Header.Get("Origin") == "null" {
		return core.ErrForbidden
	}
	switch r.Header.Get("Sec-Fetch-Site") {
	case "cross-site", "same-site":
		return core.ErrForbidden
	}
	return nil
}

// uploadPaths это адреса, куда страница шлёт файл как есть, и тип тела: бэкап application/octet-stream, архив своего
// дизайна application/zip. Такой тип, как и JSON, чужая форма без разрешения CORS не поставит; X-Worker обязателен и здесь.
var uploadPaths = map[string]string{
	"/api/admin/migrate/preview": "application/octet-stream", "/api/admin/migrate/apply": "application/octet-stream",
	DesignUploadPath: "application/zip",
}

// checkOrigin защищает от запроса с чужого сайта. Браузер сам прикладывает cookie, поэтому изменяющий запрос
// с cookie обязан нести X-Worker: 1 и Content-Type: application/json. Чужая форма не может поставить ни то, ни другое
// без разрешения CORS.
func checkOrigin(r *http.Request) error {
	switch r.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return nil
	}
	// Кабинет: заголовок и тип нужны всегда, и без cookie. Вход по почте и запуск входа не имеют сессии, но чужая форма
	// text/plain с другого сайта всё равно могла бы запросить письмо с кодом на чужой адрес от имени посетителя.
	// Админка: cookie сессии браузер приложит к любому запросу, без cookie подделывать нечего.
	if !strings.HasPrefix(r.URL.Path, "/api/app/") {
		_, errApp := r.Cookie(SessionCookie)
		_, errAdmin := r.Cookie(AdminCookie)
		if errApp != nil && errAdmin != nil {
			return nil
		}
	}
	mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	upload := mt != "" && uploadPaths[r.URL.Path] == mt
	if r.Header.Get("X-Worker") != "1" || (mt != "application/json" && !upload) {
		return core.ErrForbidden
	}
	return nil
}
