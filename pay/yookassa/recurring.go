package yookassa

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/32-Enterprise/worker/core"
)

var _ core.Recurrer = (*Gateway)(nil)

// validMethod проверяет ссылку на способ оплаты: номер способа ЮKassa это UUID, чужих знаков в нём нет.
func validMethod(id string) bool {
	if id == "" || len(id) > 64 {
		return false
	}
	for _, r := range id {
		if !(r == '-' || r == '_' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z') {
			return false
		}
	}
	return true
}

// Charge списывает сумму по сохранённому способу оплаты (автоплатёж ЮKassa). Подтверждение придёт обычным
// уведомлением и пройдёт сверку с API. Платёж в статусе canceled это отказ, платёж, который просит подтверждения
// у абонента (3-D Secure), тоже отказ: автоплатёж идёт без него.
func (g *Gateway) Charge(ctx context.Context, method string, p core.Payment, key string, hooks core.ChargeHooks) (core.ChargeResult, error) {
	if !validMethod(method) || key == "" || len(key) > 64 {
		return core.ChargeResult{}, errors.New("нет способа оплаты или ключа списания")
	}
	// Ядро перечитывает согласие прямо перед списанием: отключено, денег не берём; проверить не вышло, тоже.
	if allowed, err := hooks.Allow(); err != nil {
		return core.ChargeResult{}, errors.New("ядро не подтвердило списание, списание не отправлено")
	} else if !allowed {
		return core.ChargeResult{Declined: true, Reason: core.ConsentOff}, nil
	}
	body := map[string]any{
		"amount":            map[string]string{"value": formatMoney(p.Amount), "currency": "RUB"},
		"capture":           true,
		"payment_method_id": method,
		"description":       fmt.Sprintf("Автоплатёж, платёж %d", p.ID),
		"metadata":          map[string]string{"payment_id": strconv.FormatInt(p.ID, 10)},
	}
	r, err := g.call(ctx, http.MethodPost, "/payments", key, body)
	if err != nil {
		return core.ChargeResult{}, err
	}
	return chargeResult(r), nil
}

// chargeResult переводит ответ ЮKassa на списание в ответ кассы для ядра.
func chargeResult(r apiPayment) core.ChargeResult {
	switch {
	case r.ID == "":
		return core.ChargeResult{Declined: true, Reason: "ЮKassa не вернула платёж"}
	case r.Status == "canceled":
		return core.ChargeResult{ExternalID: r.ID, Declined: true, Reason: "canceled: " + r.Cancellation.Reason}
	case r.Confirmation.URL != "":
		return core.ChargeResult{ExternalID: r.ID, Declined: true, Reason: "платёж просит подтверждения абонента"}
	}
	return core.ChargeResult{ExternalID: r.ID}
}

// Revoke ничего не отзывает: ЮKassa не умеет удалять сохранённый способ оплаты. Способ перестаёт использоваться
// у нас, а абонент может отозвать разрешение в своём банке.
func (g *Gateway) Revoke(context.Context, string) error { return nil }
