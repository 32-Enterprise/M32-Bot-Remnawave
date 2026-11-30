package cloudpayments

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/pay"
)

var _ core.Recurrer = (*Gateway)(nil)

// validToken проверяет токен карты: буквы, цифры и дефисы, как у настоящих токенов. Остальное не берём.
func validToken(s string) bool {
	if len(s) < 8 || len(s) > 128 {
		return false
	}
	for _, r := range s {
		if !(r == '-' || r == '_' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z') {
			return false
		}
	}
	return true
}

// CreateSaving выставляет счёт, как Create. CloudPayments отдаёт токен карты в уведомлении Pay для платежей
// с AccountId (он у счёта есть), если у сайта включены безакцептные платежи: отдельного флага «сохранить карту»
// у orders/create в документации нет. Токена в уведомлении нет: автоплатёж не подключится, абонент узнает об этом.
func (g *Gateway) CreateSaving(ctx context.Context, p core.Payment) (core.Invoice, error) {
	return g.Create(ctx, p)
}

// chargeModel это Model ответа payments/tokens/charge.
type chargeModel struct {
	TransactionID json.Number `json:"TransactionId"`
	ReasonCode    json.Number `json:"ReasonCode"`
	Status        string      `json:"Status"`
	Reason        string      `json:"Reason"`
}

// Charge списывает по токену карты без участия абонента (TrInitiatorCode 0, платёж по расписанию). Ключ уходит
// в X-Request-ID: касса помнит результат час и на повтор с тем же ключом отвечает тем же. Номер платежа в кассе
// у нас всегда наш номер (InvoiceId), как у счетов; подтверждение придёт уведомлением Pay.
func (g *Gateway) Charge(ctx context.Context, method string, p core.Payment, key string, hooks core.ChargeHooks) (core.ChargeResult, error) {
	if !validToken(method) || key == "" || len(key) > 64 {
		return core.ChargeResult{}, errors.New("нет токена карты или ключа списания")
	}
	// Ядро перечитывает согласие прямо перед списанием: отключено, денег не берём; проверить не вышло, тоже.
	if allowed, err := hooks.Allow(); err != nil {
		return core.ChargeResult{}, errors.New("ядро не подтвердило списание, списание не отправлено")
	} else if !allowed {
		return core.ChargeResult{Declined: true, Reason: core.ConsentOff}, nil
	}
	id := strconv.FormatInt(p.ID, 10)
	out, err := g.do(ctx, "payments/tokens/charge", map[string]any{
		"Amount":           json.Number(pay.Rubles(p.Amount)),
		"Currency":         "RUB",
		"AccountId":        strconv.FormatInt(p.UserID, 10),
		"Token":            method,
		"InvoiceId":        id,
		"Description":      "Автоплатёж " + id,
		"TrInitiatorCode":  0,
		"PaymentScheduled": 1,
	}, map[string]string{"X-Request-ID": key})
	if err != nil {
		// Ответа нет, а касса могла списать: наш номер счёта это и номер платежа в кассе, ядро сверит его через payments/find.
		return core.ChargeResult{ExternalID: id}, err
	}
	return chargeResult(id, out)
}

// chargeResult разбирает ответ. Success описывает только запрос: отказ банка приходит как Success=false с Model
// и кодом причины, а запрос без Model (неверные данные запроса) это ошибка, не отказ абоненту.
func chargeResult(id string, out reply) (core.ChargeResult, error) {
	var m chargeModel
	if len(out.Model) > 0 && string(out.Model) != "null" {
		if err := json.Unmarshal(out.Model, &m); err != nil {
			return core.ChargeResult{}, errors.New("ответ CloudPayments на списание не разобран")
		}
	}
	switch {
	case out.Success && (m.Status == "Completed" || m.Status == "Authorized" || m.Status == ""):
		return core.ChargeResult{ExternalID: id}, nil
	case out.Success && m.Status == "AwaitingAuthentication":
		return core.ChargeResult{ExternalID: id, Declined: true, Reason: "платёж просит подтверждения абонента"}, nil
	case out.Success:
		return core.ChargeResult{ExternalID: id, Declined: true, Reason: "статус " + m.Status}, nil
	case m.TransactionID != "" || m.ReasonCode != "":
		return core.ChargeResult{ExternalID: id, Declined: true, Reason: "код причины " + m.ReasonCode.String()}, nil
	}
	return core.ChargeResult{}, errors.New("касса CloudPayments отказала в списании")
}

// Revoke ничего не отзывает: в API CloudPayments нет метода удаления токена карты. Токен перестаёт
// использоваться у нас.
func (g *Gateway) Revoke(context.Context, string) error { return nil }
