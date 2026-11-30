package tbank

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"github.com/32-Enterprise/worker/core"
)

var _ core.Recurrer = (*Gateway)(nil)

// customerKey это покупатель в Т-Банке: на каждый родительский платёж свой, поэтому карту можно удалить
// по одному только нашему номеру платежа. Предел Т-Банка 36 знаков.
func customerKey(paymentID int64) string { return "w" + strconv.FormatInt(paymentID, 10) }

// Способ оплаты это строка «RebillId:CardId:CustomerKey». RebillId нужен для списания, CardId и CustomerKey для удаления карты.
const methodSep = ":"

// flexString читает значение, которое касса присылает то строкой, то числом.
func flexString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case json.Number:
		return x.String()
	}
	return ""
}

// safeID говорит, что значение состоит только из букв, цифр и дефисов: в способ оплаты и в запросы чужое не попадёт.
func safeID(s string) bool {
	if s == "" || len(s) > 40 {
		return false
	}
	for _, r := range s {
		if !(r == '-' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z') {
			return false
		}
	}
	return true
}

// methodFrom собирает способ оплаты из подписанного уведомления об оплате родительским платежом.
func methodFrom(fields map[string]any, orderID int64) string {
	rebill, card := flexString(fields["RebillId"]), flexString(fields["CardId"])
	if !safeID(rebill) {
		return ""
	}
	if !safeID(card) {
		card = ""
	}
	return strings.Join([]string{rebill, card, customerKey(orderID)}, methodSep)
}

// splitMethod разбирает способ оплаты. RebillId обязателен.
func splitMethod(method string) (rebill, card, customer string, ok bool) {
	parts := strings.Split(method, methodSep)
	if len(parts) != 3 || !safeID(parts[0]) || (parts[1] != "" && !safeID(parts[1])) || (parts[2] != "" && !safeID(parts[2])) {
		return "", "", "", false
	}
	return parts[0], parts[1], parts[2], true
}

// CreateSaving это счёт, при оплате которого Т-Банк сохраняет карту (Recurrent=Y) и возвращает RebillId.
func (g *Gateway) CreateSaving(ctx context.Context, p core.Payment) (core.Invoice, error) {
	return g.create(ctx, p, true)
}

// Charge списывает по RebillId: сначала Init нового платежа, потом Charge по его PaymentId. Подтверждение
// придёт обычным уведомлением. У Т-Банка нет ключа идемпотентности: Charge идёт только после того, как ядро
// разрешило списание (hooks.Allow) и записало номер платежа (hooks.Record), а с записанным номером ядро вызов
// не повторяет. Пустой ключ не принимается, как у касс с ключом.
func (g *Gateway) Charge(ctx context.Context, method string, p core.Payment, key string, hooks core.ChargeHooks) (core.ChargeResult, error) {
	rebill, _, _, ok := splitMethod(method)
	term, pass := g.cfg.Secret(keyTerminal), g.cfg.Secret(keyPassword)
	if !ok || key == "" || term == "" || pass == "" {
		return core.ChargeResult{}, errors.New("нет способа оплаты, ключа списания или ключей Т-Банка")
	}
	// OperationInitiatorType R: списание по инициативе магазина (MIT, рекуррентный платёж). Значение R из таблицы
	// сценариев Т-Банка; для Init рекуррентного списания таблица RebillId не требует, он идёт в Charge.
	init := map[string]any{"TerminalKey": term, "Amount": p.Amount, "OrderId": strconv.FormatInt(p.ID, 10),
		"Description": "Автоплатёж " + strconv.FormatInt(p.ID, 10), "OperationInitiatorType": "R"}
	if hook := g.hookURL(); hook != "" {
		init["NotificationURL"] = hook
	}
	var res reply
	if err := g.call(ctx, "/Init", init, pass, &res); err != nil {
		return core.ChargeResult{}, err
	}
	if res.PaymentID == "" {
		return core.ChargeResult{}, errors.New("касса Т-Банка не вернула номер платежа")
	}
	// Между Init и Charge согласие могли отключить: тогда деньги не списываем. Проверить не вышло (сбой базы):
	// тоже не списываем, но это ошибка, а не отказ, и номер не отдаём: ядро повторит попытку новым Init,
	// а этот платёж в Т-Банке так и останется неоплаченным.
	allowed, err := hooks.Allow()
	if err != nil {
		return core.ChargeResult{}, errors.New("ядро не подтвердило списание Т-Банка, списание не отправлено")
	}
	if !allowed {
		return core.ChargeResult{ExternalID: res.PaymentID.String(), Declined: true, Reason: core.ConsentOff}, nil
	}
	// Номер платежа записывается до Charge: ядро с записанным номером Init не повторяет, а сверяет GetState.
	// Не записался: Charge не идёт, денег не взято, ядро повторит попытку новым Init.
	if err := hooks.Record(res.PaymentID.String()); err != nil {
		return core.ChargeResult{}, errors.New("номер платежа Т-Банка не записан, списание не отправлено")
	}
	charge := map[string]any{"TerminalKey": term, "PaymentId": json.Number(res.PaymentID.String()), "RebillId": json.Number(rebill)}
	if !safeNumber(rebill) {
		charge["RebillId"] = rebill
	}
	var out reply
	err = g.call(ctx, "/Charge", charge, pass, &out)
	// Номер платежа отдаём и при потерянном ответе: ядро запишет его и сверит платёж через GetState.
	cr, cerr := chargeResult(res.PaymentID.String(), out, err)
	if cerr != nil {
		cr.ExternalID = res.PaymentID.String()
	}
	return cr, cerr
}

func safeNumber(s string) bool {
	_, err := strconv.ParseUint(s, 10, 64)
	return err == nil
}

// chargeResult переводит ответ Charge в ответ кассы. Отказ по существу (касса ответила «нет») это отказ
// в списании, а сеть и разбор ответа это ошибка: результат неизвестен.
func chargeResult(paymentID string, out reply, err error) (core.ChargeResult, error) {
	var ref *refusal
	switch {
	case errors.As(err, &ref):
		return core.ChargeResult{ExternalID: paymentID, Declined: true, Reason: "код " + ref.code}, nil
	case err != nil:
		return core.ChargeResult{}, err
	case out.Status == "REJECTED" || out.Status == "CANCELED" || out.Status == "AUTH_FAIL":
		return core.ChargeResult{ExternalID: paymentID, Declined: true, Reason: out.Status}, nil
	}
	return core.ChargeResult{ExternalID: paymentID}, nil
}

// Revoke удаляет карту у покупателя (RemoveCard). Ответ «нет» от кассы (карты уже нет) считается выполненным
// отзывом: способ у нас стирается, а недоступность кассы это ошибка, отзыв повторится.
func (g *Gateway) Revoke(ctx context.Context, method string) error {
	_, card, customer, ok := splitMethod(method)
	if !ok {
		return errors.New("способ оплаты не разобран")
	}
	if card == "" || customer == "" {
		return nil // Т-Банк не прислал номер карты: удалять нечего, списания у нас прекращены
	}
	term, pass := g.cfg.Secret(keyTerminal), g.cfg.Secret(keyPassword)
	if term == "" || pass == "" {
		return errors.New("нет ключей Т-Банка")
	}
	var out reply
	err := g.call(ctx, "/RemoveCard", map[string]any{"TerminalKey": term, "CardId": card, "CustomerKey": customer}, pass, &out)
	var ref *refusal
	if errors.As(err, &ref) {
		return nil
	}
	return err
}
