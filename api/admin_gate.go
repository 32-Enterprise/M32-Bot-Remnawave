package api

import (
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

// GateKeeper это ворота админки в ядре: проверка куки и секрета из ссылки.
type GateKeeper interface {
	AdminGatePass(cookie string) bool
	AdminGateEnter(secret string) (cookie string, ok bool)
}

// AdminGate закрывает админку воротами. Без годной куки ворот любой адрес под обёрткой отвечает ровно как
// несуществующий (http.NotFound): сканер не узнаёт, что админка есть, и не доходит до формы входа.
// Ссылка /admin/g/<секрет> ставит куку и ведёт на /admin/. Неверные попытки считает wrong по адресу клиента:
// после предела не проходит и верная ссылка, пока окно не кончится.
func AdminGate(k GateKeeper, wrong *guard.Limiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if secret, ok := strings.CutPrefix(r.URL.Path, gatePrefix); ok {
				enterGate(w, r, k, wrong, secret)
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
			next.ServeHTTP(w, r)
		})
	}
}

// enterGate это переход по секретной ссылке. Ворота выключены: ведёт на /admin/ без куки.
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
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, "/admin/", http.StatusFound)
}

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
