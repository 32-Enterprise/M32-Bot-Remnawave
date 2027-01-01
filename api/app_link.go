package api

import (
	"net/http"

	"github.com/32-Enterprise/worker/core"
)

// Связывание работает только из открытой сессии кабинета: адреса стоят за проверкой токена.
func (a *App) linkRoutes() {
	a.handle("POST /api/app/link/email/start", a.linkEmailStart)
	a.handle("POST /api/app/link/email/verify", a.linkEmailVerify)
	a.handle("POST /api/app/link/tg", a.linkTg)
	a.handle("POST /api/app/link/tg/undo", a.unlinkTg)
	a.handle("POST /api/app/notify/mail", a.notifyMail)
	a.handle("POST /api/app/mail/subscription", a.mailSubscription)
}

// linkEmailStart отправляет код на новую почту аккаунта.
func (a *App) linkEmailStart(w http.ResponseWriter, r *http.Request, au Auth) (any, error) {
	var in LinkEmailStartRequest
	if err := Decode(w, r, &in); err != nil {
		return nil, err
	}
	if err := a.Core.LinkEmailStart(r.Context(), au.User.ID, in.Email, info(r)); err != nil {
		return nil, err
	}
	return struct{}{}, nil
}

// linkEmailVerify проверяет код и привязывает почту.
func (a *App) linkEmailVerify(w http.ResponseWriter, r *http.Request, au Auth) (any, error) {
	var in LinkEmailVerifyRequest
	if err := Decode(w, r, &in); err != nil {
		return nil, err
	}
	if _, err := a.Core.LinkEmailConfirm(r.Context(), au.User.ID, in.Email, in.Code, info(r)); err != nil {
		return nil, err
	}
	return struct{}{}, nil
}

// linkTg выдаёт ссылку в бота, по которой Telegram привяжется к этому аккаунту после «Да, это я» в боте.
func (a *App) linkTg(w http.ResponseWriter, r *http.Request, au Auth) (any, error) {
	var in EmptyRequest
	if err := Decode(w, r, &in); err != nil {
		return nil, err
	}
	bot := a.botLink()
	if bot == "" {
		a.srv.deps.Log.Error("привязка Telegram: имя бота ещё не известно")
		return nil, core.ErrInternal
	}
	st, err := a.Core.LinkTgStart(r.Context(), au.User.ID)
	if err != nil {
		return nil, err
	}
	return LinkTgResponse{Link: bot + "?start=link_" + st.Nonce, ExpiresAt: st.ExpiresAt}, nil
}

// notifyMail включает и выключает уведомления на почту для абонента с Telegram.
func (a *App) notifyMail(w http.ResponseWriter, r *http.Request, au Auth) (any, error) {
	var in OnRequest
	if err := Decode(w, r, &in); err != nil {
		return nil, err
	}
	if in.On == nil {
		return nil, core.ErrInvalid
	}
	if err := a.Core.SetNotifyMail(r.Context(), au.User.ID, *in.On); err != nil {
		return nil, err
	}
	return struct{}{}, nil
}

// mailSubscription возвращает напоминания и новости на почту или отписывает от них. Служебные письма идут всегда.
func (a *App) mailSubscription(w http.ResponseWriter, r *http.Request, au Auth) (any, error) {
	var in OnRequest
	if err := Decode(w, r, &in); err != nil {
		return nil, err
	}
	if in.On == nil {
		return nil, core.ErrInvalid
	}
	if err := a.Core.SetMailSubscription(r.Context(), au.User.ID, *in.On); err != nil {
		return nil, err
	}
	return struct{}{}, nil
}

// unlinkTg отменяет привязку Telegram в первые десять минут после неё.
func (a *App) unlinkTg(w http.ResponseWriter, r *http.Request, au Auth) (any, error) {
	var in EmptyRequest
	if err := Decode(w, r, &in); err != nil {
		return nil, err
	}
	if err := a.Core.UnlinkTelegram(r.Context(), au.User.ID); err != nil {
		return nil, err
	}
	return struct{}{}, nil
}
