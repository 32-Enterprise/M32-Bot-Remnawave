package api

import "net/http"

func (a *App) emailRoutes() {
	a.srv.Handle("GET /api/app/login/methods", a.loginMethods)
	a.srv.Handle("POST /api/app/email/start", a.emailStart)
	a.srv.Handle("POST /api/app/email/verify", a.emailVerify)
}

// loginMethods отдаёт доступные способы входа: страница по ним решает, показывать ли вход по почте.
func (a *App) loginMethods(http.ResponseWriter, *http.Request) (any, error) {
	return LoginMethodsResponse{Email: a.Core.EmailOn()}, nil
}

// emailStart просит код на почту. Ответ один и тот же для любого верного адреса, зарегистрирован он или нет.
func (a *App) emailStart(w http.ResponseWriter, r *http.Request) (any, error) {
	var in EmailStartRequest
	if err := Decode(w, r, &in); err != nil {
		return nil, err
	}
	if err := a.Core.EmailStart(r.Context(), in.Email, in.Lang, info(r)); err != nil {
		return nil, a.inLang(err, in.Lang)
	}
	return struct{}{}, nil
}

// inLang пишет ошибку на языке страницы из тела запроса: на нём же уходит письмо. Языка в запросе нет: решает pageLang.
func (a *App) inLang(err error, lang string) error {
	if lang == "" {
		return err
	}
	return &langError{err: err, lang: a.Core.Lang(lang)}
}

// emailVerify проверяет код и ставит cookie сессии браузера, токен в тело не попадает.
func (a *App) emailVerify(w http.ResponseWriter, r *http.Request) (any, error) {
	var in EmailVerifyRequest
	if err := Decode(w, r, &in); err != nil {
		return nil, err
	}
	token, _, err := a.Core.EmailVerify(r.Context(), in.Email, in.Code, in.Lang, info(r))
	if err != nil {
		return nil, a.inLang(err, in.Lang)
	}
	http.SetCookie(w, sessionCookie(token, webSessionLife))
	return struct{}{}, nil
}
