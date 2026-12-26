package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// ExtBalanceRequest это вопрос сайта о балансе абонента.
type ExtBalanceRequest struct {
	TgID int64 `json:"tg_id"`
}

// ExtPayRequest это списание за покупку на сайте или его отмена. Amount в копейках, Ref это номер платежа на
// сайте: повтор с ним второй раз не списывает и не возвращает. У отмены те же поля, что у списания.
type ExtPayRequest struct {
	TgID   int64  `json:"tg_id"`
	Amount int64  `json:"amount"`
	Ref    string `json:"ref"`
	Title  string `json:"title"`
}

// ExtBalanceResponse это баланс абонента после действия, копейки.
type ExtBalanceResponse struct {
	Balance int64 `json:"balance"`
}

// ExtBalance отдаёт своему сайту баланс абонента: POST /api/ext/balance. Вход как у ExtGrant, 404 абонента в боте нет.
func ExtBalance(d ExtGrantDeps) http.Handler {
	if d.Now == nil {
		d.Now = time.Now
	}
	return extGuard(d, func(w http.ResponseWriter, r *http.Request) {
		var in ExtBalanceRequest
		if !extRead(w, r, &in) {
			return
		}
		left, err := d.Core.ExtBalance(r.Context(), in.TgID)
		extMoney(d, w, left, err)
	})
}

// ExtPay списывает с баланса покупку на сайте: POST /api/ext/pay. Ответы: 200 с остатком, 402 денег не хватает,
// 403 абонент забанен, 404 его нет в боте, 409 ref занят другим платежом, 410 сайт сам отменил этот ref.
func ExtPay(d ExtGrantDeps) http.Handler {
	return extCharge(d, d.Core.ExtPay)
}

// ExtPayVoid отменяет списание: POST /api/ext/void. 200 значит, что денег по этому ref у абонента не забрано
// и уже не заберут.
func ExtPayVoid(d ExtGrantDeps) http.Handler {
	return extCharge(d, d.Core.ExtPayVoid)
}

func extCharge(d ExtGrantDeps, do func(context.Context, core.ExtCharge) (int64, error)) http.Handler {
	if d.Now == nil {
		d.Now = time.Now
	}
	return extGuard(d, func(w http.ResponseWriter, r *http.Request) {
		var in ExtPayRequest
		if !extRead(w, r, &in) {
			return
		}
		left, err := do(r.Context(), core.ExtCharge{TgID: in.TgID, Amount: in.Amount, Ref: in.Ref, Title: in.Title})
		extMoney(d, w, left, err)
	})
}

func extMoney(d ExtGrantDeps, w http.ResponseWriter, left int64, err error) {
	code, text := http.StatusInternalServerError, "internal error"
	switch {
	case err == nil:
		extReply(w, http.StatusOK, ExtBalanceResponse{Balance: left})
		return
	case errors.Is(err, core.ErrInvalid):
		code, text = http.StatusBadRequest, "bad request"
	case errors.Is(err, core.ErrNotFound):
		code, text = http.StatusNotFound, "no user"
	case errors.Is(err, core.ErrNotEnoughMoney):
		code, text = http.StatusPaymentRequired, "not enough money"
	case errors.Is(err, core.ErrBanned):
		code, text = http.StatusForbidden, "banned"
	case errors.Is(err, core.ErrExtRef):
		code, text = http.StatusConflict, "ref used by another payment"
	case errors.Is(err, core.ErrExtVoid):
		code, text = http.StatusGone, "ref voided"
	case d.Log != nil:
		d.Log.Warn("деньги сайта не прошли", "err", err)
	}
	extReply(w, code, map[string]string{"error": text})
}
