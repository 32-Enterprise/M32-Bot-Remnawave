package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/guard"
)

// ExtGrantDeps это то, что нужно продлению подписки со своего сайта.
type ExtGrantDeps struct {
	Core *core.Core
	Log  *slog.Logger
	Now  func() time.Time
}

// ExtGrantRequest это просьба сайта продлить подписку абонента. Ref это номер действия на сайте, по нему повтор
// ничего не добавляет.
type ExtGrantRequest struct {
	TgID int64  `json:"tg_id"`
	Days int    `json:"days"`
	Ref  string `json:"ref"`
}

// ExtGrantResponse это новый срок подписки.
type ExtGrantResponse struct {
	EndsAt time.Time `json:"ends_at"`
}

// extFailLimit это сколько неверных ключей с одного адреса пускаем в минуту.
const extFailLimit = 10

// ExtGrant это продление подписки по просьбе своего сайта владельца: POST /api/ext/grant с ключом связи
// в Authorization: Bearer и только с адреса сайта (ext.ip). Ответы: 200 с новым сроком, 401 ключ или адрес не те,
// 404 у абонента нет подписки в боте, 409 этот ref уже продлил другого абонента, 400 плохой запрос, 429 слишком
// много неверных попыток.
func ExtGrant(d ExtGrantDeps) http.Handler {
	if d.Now == nil {
		d.Now = time.Now
	}
	return extGuard(d, func(w http.ResponseWriter, r *http.Request) {
		var in ExtGrantRequest
		if !extRead(w, r, &in) {
			return
		}
		sub, err := d.Core.ExtGrant(r.Context(), in.TgID, in.Days, in.Ref)
		switch {
		case errors.Is(err, core.ErrInvalid):
			extReply(w, http.StatusBadRequest, map[string]string{"error": "bad request"})
		case errors.Is(err, core.ErrNoSub), errors.Is(err, core.ErrNotFound):
			extReply(w, http.StatusNotFound, map[string]string{"error": "no subscription"})
		case errors.Is(err, core.ErrPromoUsed):
			extReply(w, http.StatusConflict, map[string]string{"error": "ref used by another user"})
		case err != nil:
			if d.Log != nil {
				d.Log.Warn("продление с сайта не прошло", "err", err)
			}
			extReply(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		default:
			extReply(w, http.StatusOK, ExtGrantResponse{EndsAt: sub.ExpiresAt.UTC()})
		}
	})
}

// extGuard пускает к ручке только сайт: ключ связи и адрес. Чужому 401, после extFailLimit попыток в минуту 429.
func extGuard(d ExtGrantDeps, next http.HandlerFunc) http.Handler {
	fails := &guard.Limiter{Max: extFailLimit, Window: time.Minute, Now: d.Now}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := guard.Host(r.RemoteAddr)
		key, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if d.Core.ExtAuth(key, ip) {
			next(w, r)
			return
		}
		if !fails.Allow(ip) {
			extReply(w, http.StatusTooManyRequests, map[string]string{"error": "too many tries"})
			return
		}
		extReply(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
	})
}

// extRead разбирает тело запроса сайта. Не вышло: ответ 400 уже отправлен.
func extRead(w http.ResponseWriter, r *http.Request, in any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	dec.DisallowUnknownFields()
	if err := dec.Decode(in); err != nil {
		extReply(w, http.StatusBadRequest, map[string]string{"error": "bad request"})
		return false
	}
	return true
}

func extReply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
