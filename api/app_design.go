package api

import (
	"net/http"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/guard"
)

// Сбой своего дизайна сессия сообщает не чаще designLogMax раз за designLogWindow: запись в журнал ядро делает
// одна на сессию, а предел не даёт странице гонять запись в базу циклом.
const (
	designLogMax    = 5
	designLogWindow = time.Minute
	designLogBody   = 8 << 10
)

// DesignLogRequest это сбой своего дизайна: timeout, дизайн не прислал hello за 15 секунд; load, фрейм не загрузился;
// ready, hello пришёл, а ready нет за 15 секунд после init; error, ошибка JS в дизайне, её текст в Message.
type DesignLogRequest struct {
	Reason  string `json:"reason"`
	Message string `json:"message,omitempty"`
}

func (a *App) designRoutes() {
	rate := &guard.Limiter{Max: designLogMax, Window: designLogWindow, Now: a.srv.deps.Now}
	a.handleOpen("POST /api/app/log", func(w http.ResponseWriter, r *http.Request, au Auth) (any, error) {
		if !rate.Allow(au.Session.ID) {
			return nil, core.ErrTooManyTries
		}
		var in DesignLogRequest
		if err := DecodeMax(w, r, &in, designLogBody); err != nil {
			return nil, err
		}
		var err error
		switch {
		case in.Reason == "error":
			err = a.Core.DesignError(r.Context(), au.User.ID, au.Session.ID, in.Message)
		case in.Message != "":
			err = core.ErrInvalid
		default:
			err = a.Core.DesignFailed(r.Context(), au.User.ID, au.Session.ID, in.Reason)
		}
		if err != nil {
			return nil, err
		}
		return struct{}{}, nil
	})
}
