package guard

import (
	"net/http"
	"strings"
)

// Secure ставит заголовки безопасности на каждый ответ, в том числе на ошибки и отказы: запрет угадывать тип
// содержимого, запрет отдавать адрес страницы в Referer, запрет показа во фрейме. Кабинет открывается во фрейме
// Telegram Web, свой дизайн (/design/, /design-sdk/) во фрейме кабинета, поэтому им запрет фрейма не ставится
// (там своя политика CSP). Ответы API не кэшируются.
// Заголовка Server в ответах нет. Новый адрес получает всё это без отдельного кода.
func Secure(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		if !framed(r.URL.Path) {
			h.Set("X-Frame-Options", "DENY")
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			h.Set("Cache-Control", "no-store")
		}
		next.ServeHTTP(noServer{w}, r)
	})
}

// framed говорит, что адрес показывается во фрейме: кабинет и свой дизайн.
func framed(p string) bool {
	for _, prefix := range []string{"/design", "/design-sdk"} {
		if p == prefix || strings.HasPrefix(p, prefix+"/") {
			return true
		}
	}
	return strings.HasPrefix(p, "/app")
}

// noServer убирает заголовок Server, что бы ни поставил обработчик.
type noServer struct{ http.ResponseWriter }

func (w noServer) WriteHeader(code int) {
	w.Header().Del("Server")
	w.ResponseWriter.WriteHeader(code)
}

func (w noServer) Write(p []byte) (int, error) {
	w.Header().Del("Server")
	return w.ResponseWriter.Write(p)
}

// Unwrap отдаёт настоящий ответ, чтобы работали Flush и управление тайм-аутами.
func (w noServer) Unwrap() http.ResponseWriter { return w.ResponseWriter }
