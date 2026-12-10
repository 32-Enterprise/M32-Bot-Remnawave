package api

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/guard"
)

// AdminCookie это имя cookie сессии админки. Оно не совпадает с cookie кабинета (SessionCookie),
// и живёт на своём пути: сессия одного сайта не открывает другой.
const AdminCookie = "worker_admin"

// adminPath это путь cookie админки.
const adminPath = "/api/admin"

// AdminDeps это то, что нужно API админки снаружи.
type AdminDeps struct {
	Core *core.Core
	// Bot отдаёт имя бота без @ для ссылок вида t.me/<бот>?start=promo_<код>. Пока Telegram не ответил, пусто.
	Bot func() string
	// Design это бот для превью раздела «Оформление». nil: раздел отвечает, что бот не подключён.
	Design Designer
	// Now это часы предела «Прислать мне». Пусто: настоящее время.
	Now func() time.Time
}

type adminAPI struct {
	s     *Server
	d     AdminDeps
	sends sendLimit
	keys  *guard.Limiter // предел запросов по каждому ключу чтения
}

// RegisterAdmin заводит адреса /api/admin/*: вход без сессии и таблицу прав со всем остальным.
func RegisterAdmin(s *Server, d AdminDeps) {
	a := &adminAPI{s: s, d: d, keys: &guard.Limiter{Max: keyRate, Window: time.Minute, Now: d.Now}}
	s.Handle("POST /api/admin/login", noKey(a.login))
	s.Handle("POST /api/admin/login/poll", noKey(a.loginPoll))
	for _, rt := range a.routes() {
		s.Handle(rt.Pattern, a.guarded(rt))
	}
}

// noKey закрывает ключу чтения вход в админку: ворота пускают ключ к любому адресу API, а ключу открыта только
// таблица прав (guarded).
func noKey(h Handler) Handler {
	return func(w http.ResponseWriter, r *http.Request) (any, error) {
		if _, ok := readKeyToken(r); ok {
			return nil, core.ErrForbidden
		}
		return h(w, r)
	}
}

// adminCtx это то, что обработчик получает про вошедшего админа: Actor от ядра для функций админа,
// права на момент запроса и сессию. ReadKey: вошёл свой сервис владельца по ключу чтения, без админа и сессии.
type adminCtx struct {
	Actor   core.Actor
	Admin   core.Admin
	Session core.Session
	ReadKey bool
}

type adminHandler func(w http.ResponseWriter, r *http.Request, ad adminCtx) (any, error)

// auth проверяет вход на каждом запросе: cookie сессии админки или ключ чтения своего сервиса владельца
// в заголовке Authorization: Bearer (keyAuth). Сессия кабинета сюда не подходит. Cookie админки вместе с ключом
// это 401: чей запрос, не угадываем. Адрес запроса идёт в контекст, чтобы журнал знал, откуда пришло действие.
func (a *adminAPI) auth(h adminHandler) Handler {
	return func(w http.ResponseWriter, r *http.Request) (any, error) {
		info := clientInfo(r)
		c, err := r.Cookie(AdminCookie)
		if token, ok := readKeyToken(r); ok {
			if err == nil {
				return nil, core.ErrSessionGone
			}
			return a.keyAuth(w, r, token, info, h)
		}
		if err != nil || c.Value == "" {
			return nil, core.ErrSessionGone
		}
		actor, adm, sess, err := a.d.Core.SessionAdmin(r.Context(), c.Value, info)
		if err != nil {
			return nil, err
		}
		r = r.WithContext(core.WithIP(r.Context(), info.IP))
		return h(w, r, adminCtx{Actor: actor, Admin: adm, Session: sess})
	}
}

// AdminMe это вошедший админ и его права: сайт по ним прячет разделы.
type AdminMe struct {
	TgID  int64    `json:"tg_id"`
	Owner bool     `json:"owner"`
	Perms []string `json:"perms"`
	// Palette это палитра бренда: админка берёт из неё все цвета.
	Palette PaletteView `json:"palette"`
	// Name это название сервиса, как его видит абонент на языке по умолчанию, Bot имя бота без @ (пусто, пока
	// Telegram не ответил): шапка меню админки.
	Name string `json:"name"`
	Bot  string `json:"bot"`
	// NameFallback это название, которое видит абонент, пока app.name пусто: имя бота или нейтральное слово.
	NameFallback string `json:"name_fallback"`
	// Icon это адрес иконки сервиса с версией (core.AppIconURL): знак в меню и шапке админки.
	Icon string `json:"icon"`
}

func (a *adminAPI) me(_ http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	perms := make([]string, 0, len(ad.Admin.Perms))
	for _, p := range ad.Admin.Perms {
		perms = append(perms, string(p))
	}
	me := AdminMe{TgID: ad.Admin.TgID, Owner: ad.Admin.Owner, Perms: perms, Palette: paletteView(a.d.Core.Palette()),
		Name: a.d.Core.AppName(""), NameFallback: a.d.Core.AppNameOf("", ""), Icon: a.d.Core.AppIconURL(r.Context())}
	if a.d.Bot != nil {
		me.Bot = a.d.Bot()
	}
	return me, nil
}

// clientInfo это откуда пришёл запрос: адрес соединения (или своего прокси, его ставит guard.RealIP) и браузер.
func clientInfo(r *http.Request) core.LoginInfo {
	return core.LoginInfo{IP: guard.Host(r.RemoteAddr), Agent: r.UserAgent(), Key: guard.Key(r.RemoteAddr)}
}

// AdminLoginStarted это ответ на начало входа: номер шага для опроса и код, который админ выбирает в Telegram.
type AdminLoginStarted struct {
	ID   string `json:"id"`
	Code string `json:"code"`
}

// AdminLoginState это ответ опроса: pending, denied, expired или ok (тогда cookie поставлена).
type AdminLoginState struct {
	Status string `json:"status"`
}

func (a *adminAPI) login(w http.ResponseWriter, r *http.Request) (any, error) {
	var in struct {
		TgID     int64  `json:"tg_id"`
		Password string `json:"password"`
	}
	if err := Decode(w, r, &in); err != nil {
		return nil, err
	}
	step, err := a.d.Core.LoginStart(r.Context(), in.TgID, in.Password, clientInfo(r))
	if err != nil {
		return nil, err
	}
	return AdminLoginStarted{ID: strconv.FormatInt(step.ConfirmID, 10) + "." + step.Nonce, Code: step.Code}, nil
}

func (a *adminAPI) loginPoll(w http.ResponseWriter, r *http.Request) (any, error) {
	// Ключ браузера идёт в теле, а не в адресе: адреса попадают в журналы прокси и истории браузера.
	var in struct {
		ID string `json:"id"`
	}
	if err := Decode(w, r, &in); err != nil {
		return nil, err
	}
	num, nonce, ok := strings.Cut(in.ID, ".")
	id, err := strconv.ParseInt(num, 10, 64)
	if !ok || err != nil || nonce == "" {
		return nil, core.ErrNotConfirmed
	}
	state, token, sess, err := a.d.Core.LoginPoll(r.Context(), id, nonce, clientInfo(r))
	if err != nil {
		return nil, err
	}
	if state == core.AdminLoginOK {
		http.SetCookie(w, &http.Cookie{Name: AdminCookie, Value: token, Path: adminPath, Expires: sess.ExpiresAt,
			HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode})
	}
	return AdminLoginState{Status: state}, nil
}

// logout закрывает текущую сессию и сбрасывает cookie.
func (a *adminAPI) logout(w http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	if err := a.d.Core.CloseSession(r.Context(), ad.Actor, ad.Session.ID); err != nil {
		return nil, err
	}
	http.SetCookie(w, &http.Cookie{Name: AdminCookie, Path: adminPath, MaxAge: -1,
		HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode})
	return nil, nil
}
