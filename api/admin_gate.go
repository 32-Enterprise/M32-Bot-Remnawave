package api

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/32-Enterprise/worker/guard"
)

// GateCookie это имя куки ворот админки. Путь у неё /: её видят страница, API и файлы админки.
const GateCookie = "worker_gate"

// gatePrefix это начало секретной ссылки ворот: /admin/g/<секрет>.
const gatePrefix = "/admin/g/"

// gateTTL это срок куки ворот.
const gateTTL = 30 * 24 * time.Hour

// maxGateSecret это предел длины секрета из ссылки: настоящий короче, длинный до ядра не доходит.
const maxGateSecret = 128

// GateKeeper это ворота админки в ядре: проверка куки, секрета из ссылки и ключа чтения своего сервиса.
type GateKeeper interface {
	AdminGatePass(cookie string) bool
	AdminGateEnter(secret string) (cookie string, ok bool)
	ReadKeyPass(ctx context.Context, token string) bool
}

// apiPrefix это начало адресов API админки: ключ чтения ворота пускают только туда.
const apiPrefix = "/api/admin/"

// AdminGate закрывает админку воротами. Без годной куки ворот любой адрес под обёрткой отвечает ровно как
// несуществующий (http.NotFound): сканер не узнаёт, что админка есть, и не доходит до формы входа.
// Ссылка /admin/g/<секрет> ставит куку и ведёт на /admin/. Неверные попытки считает wrong по адресу клиента:
// после предела не проходит и верная ссылка, пока окно не кончится. Годная кука продлевается на каждом запросе:
// срок 30 дней считается от последней работы в админке, и она не закрывается посреди работы. Продление ставится
// в момент ответа и только если кука всё ещё годна и обработчик не поставил свою: ответ, начатый до смены секрета,
// не возвращает браузеру старую куку поверх новой.
func AdminGate(k GateKeeper, wrong *guard.Limiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if secret, ok := strings.CutPrefix(r.URL.Path, gatePrefix); ok {
				enterGate(w, r, k, wrong, secret)
				return
			}
			if token, ok := readKeyToken(r); ok {
				keyGate(w, r, k, wrong, token, next)
				return
			}
			cookie := ""
			if c, err := r.Cookie(GateCookie); err == nil {
				cookie = c.Value
			}
			if !k.AdminGatePass(cookie) {
				http.NotFound(w, r)
				return
			}
			if cookie == "" {
				next.ServeHTTP(w, r) // ворота выключены
				return
			}
			rw := &renewWriter{ResponseWriter: w, k: k, cookie: cookie}
			next.ServeHTTP(rw, r)
			rw.renew()
		})
	}
}

// renewWriter продлевает куку ворот перед первым байтом ответа.
type renewWriter struct {
	http.ResponseWriter
	k      GateKeeper
	cookie string
	done   bool
}

func (w *renewWriter) renew() {
	if w.done {
		return
	}
	w.done = true
	for _, v := range w.Header().Values("Set-Cookie") {
		if strings.HasPrefix(v, GateCookie+"=") {
			return // обработчик поставил свою куку ворот (смена секрета)
		}
	}
	if w.k.AdminGatePass(w.cookie) {
		setGateCookie(w.ResponseWriter, w.cookie)
	}
}

func (w *renewWriter) WriteHeader(code int) {
	w.renew()
	w.ResponseWriter.WriteHeader(code)
}

func (w *renewWriter) Write(b []byte) (int, error) {
	w.renew()
	return w.ResponseWriter.Write(b)
}

// Unwrap даёт http.ResponseController дойти до настоящего ответа (Flush, сроки записи).
func (w *renewWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// keyGate пропускает к API запрос с живым ключом чтения: свой сервис владельца ходит со своего сервера без куки
// ворот. Адрес ключа и права проверяет API за воротами. Ключ к странице админки, чужой, отключённый и ещё
// не подтверждённый ключ получают 404 и считаются неверной попыткой ворот, как неверная ссылка.
func keyGate(w http.ResponseWriter, r *http.Request, k GateKeeper, wrong *guard.Limiter, token string, next http.Handler) {
	key := guard.Key(r.RemoteAddr)
	if wrong.Over(key) {
		http.NotFound(w, r)
		return
	}
	if !strings.HasPrefix(r.URL.Path, apiPrefix) || !k.ReadKeyPass(r.Context(), token) {
		wrong.Allow(key)
		http.NotFound(w, r)
		return
	}
	next.ServeHTTP(w, r)
}

// enterGate это переход по секретной ссылке. Ворота выключены: ведёт на /admin/ без куки.
// Вместо редиректа 302 отдаётся страница, которая сама переходит на /admin/: ссылку открывают из Telegram,
// и после редиректа браузер считает запрос пришедшим с чужого сайта и не шлёт куку SameSite=Strict, админка
// ответила бы 404. Переход со своей страницы для браузера свой, кука уходит.
func enterGate(w http.ResponseWriter, r *http.Request, k GateKeeper, wrong *guard.Limiter, secret string) {
	if r.Method != http.MethodGet {
		http.NotFound(w, r)
		return
	}
	key := guard.Key(r.RemoteAddr)
	if wrong.Over(key) {
		http.NotFound(w, r)
		return
	}
	cookie, ok := "", false
	if len(secret) <= maxGateSecret {
		cookie, ok = k.AdminGateEnter(secret)
	}
	if !ok {
		wrong.Allow(key)
		http.NotFound(w, r)
		return
	}
	if cookie != "" {
		setGateCookie(w, cookie)
	}
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(gatePage))
}

// gatePage переходит на вход в админку. Слов на странице нет: она видна долю секунды, ссылка на случай,
// если браузер не выполнил переход сам.
const gatePage = `<!doctype html><meta charset="utf-8"><meta name="robots" content="noindex">` +
	`<meta http-equiv="refresh" content="0;url=/admin/"><a href="/admin/">/admin/</a>`

func setGateCookie(w http.ResponseWriter, value string) {
	http.SetCookie(w, &http.Cookie{Name: GateCookie, Value: value, Path: "/", MaxAge: int(gateTTL / time.Second),
		HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode})
}

// AdminGateLink это ссылка ворот после смены секрета. On=false: ворота выключены, URL ведёт прямо в админку.
type AdminGateLink struct {
	URL string `json:"url"`
	On  bool   `json:"on"`
}

// gateRotate меняет секрет ворот. Старые куки перестают действовать, поэтому ответ ставит владельцу новую:
// он остаётся в админке.
func (a *adminAPI) gateRotate(w http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	g, err := a.d.Core.RotateAdminGate(r.Context(), ad.Actor)
	if err != nil {
		return nil, err
	}
	if g.Cookie != "" {
		setGateCookie(w, g.Cookie)
	}
	return AdminGateLink{URL: g.URL, On: g.On}, nil
}
