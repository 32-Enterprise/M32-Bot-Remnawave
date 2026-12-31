package platega

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Подписка Platega это СБП-подписка, которую ведёт сама касса: абонент один раз подтверждает её в банке, дальше
// Platega списывает сумму раз в период и шлёт уведомление о каждом списании. Ядро узнаёт первое списание по номеру
// подписки, следующие продлевают подписку абонента.
const (
	methodSubscription = 6  // способ оплаты «подписка»
	intervalDay        = 1  // период подписки в днях
	maxSubDays         = 31 // интервал «день» Platega принимает до 31
	// keySubscriptions включает подписки: магазину их включает менеджер Platega, без этого касса откажет.
	keySubscriptions = "platega.subscriptions"
)

var (
	_ core.Subscriber          = (*Gateway)(nil)
	_ core.SubscriptionLimits  = (*Gateway)(nil)
	_ core.SubscriptionChecker = (*Gateway)(nil)
)

type subReq struct {
	PaymentMethod  int        `json:"paymentMethod"`
	PaymentDetails subDetails `json:"paymentDetails"`
	Description    string     `json:"description"`
	Metadata       metadata   `json:"metadata"`
}

type subDetails struct {
	Amount        int64  `json:"amount"` // целые рубли
	Currency      string `json:"currency"`
	Interval      int    `json:"interval"`
	IntervalCount int    `json:"intervalCount"`
}

// Subscribes говорит, оформит ли Platega подписку: подписки включены настройкой, интервал «день» до 31 дня, сумма
// целыми рублями. Месяцы и годы у Platega календарные, а сроки тарифов в днях, поэтому длинные сроки идут
// без автоплатежа Platega. Выключенная настройка не мешает оформленным подпискам: отмена и списания работают.
func (g *Gateway) Subscribes(days int, amount int64) bool {
	return g.cfg.Bool(keySubscriptions) && days >= 1 && days <= maxSubDays && amount > 0 && amount%100 == 0
}

// CreateSubscription оформляет подписку: Platega списывает p.Amount раз в days дней, первый раз сразу после
// подтверждения в банке (на него у абонента 30 минут). Описание для формы оплаты даёт ядро (p.Description), без
// него запрос не уходит. Номер подписки из ответа становится номером платежа в кассе: по нему ядро узнает первое
// списание.
func (g *Gateway) CreateSubscription(ctx context.Context, p core.Payment, days int) (core.Invoice, error) {
	if !g.Subscribes(days, p.Amount) {
		return core.Invoice{}, errors.New("касса Platega не оформит такую подписку: подписки выключены или срок и сумма вне пределов")
	}
	if p.Description == "" { // описание касса требует: она показывает его на форме оплаты и в письмах
		return core.Invoice{}, errors.New("нет описания подписки для формы оплаты Platega")
	}
	req := subReq{PaymentMethod: methodSubscription, Description: p.Description, Metadata: buyer(p),
		PaymentDetails: subDetails{Amount: p.Amount / 100, Currency: "RUB", Interval: intervalDay, IntervalCount: days}}
	var tx apiTx
	if err := g.do(ctx, http.MethodPost, "/transaction/process", req, &tx); err != nil {
		return core.Invoice{}, err
	}
	if tx.TransactionID == "" || tx.Redirect == "" {
		return core.Invoice{}, errors.New("касса Platega не вернула номер подписки или ссылку")
	}
	return core.Invoice{ExternalID: tx.TransactionID, URL: tx.Redirect, ExtAmount: p.Amount, ExtCurrency: "RUB"}, nil
}

// Revoke отменяет подписку у Platega. Отмена у кассы идемпотентна: повтор тоже подтверждается. Отмена считается
// сделанной по ответу кассы со статусом отмены, а если касса отмену не подтвердила, по статусу самой подписки:
// не оформилась или уже отменена, и по ней касса не спишет. Иначе это ошибка, и ядро повторит отмену: лишний повтор
// безопаснее списания после отключения.
func (g *Gateway) Revoke(ctx context.Context, ref string) error {
	if ref == "" {
		return errors.New("нет номера подписки Platega")
	}
	err := g.cancel(ctx, ref)
	if err == nil {
		return nil
	}
	if s, serr := g.subscription(ctx, ref); serr == nil && s.Status.ended() {
		return nil
	}
	return err
}

// cancel просит Platega отменить подписку ref: сделано, только если касса ответила статусом отмены.
func (g *Gateway) cancel(ctx context.Context, ref string) error {
	var out struct {
		Status string `json:"status"`
	}
	if err := g.do(ctx, http.MethodPost, "/subscription/"+url.PathEscape(ref)+"/cancel", nil, &out); err != nil {
		return err
	}
	if s := strings.ToLower(out.Status); s != "cancelled" && s != "canceled" {
		return errors.New("касса Platega не подтвердила отмену подписки")
	}
	return nil
}

// subStates переводит статусы подписки из уведомлений Platega (без приставки SUBSCRIPTION_) в состояния ядра.
var subStates = map[string]core.SubState{
	"ACTIVATED": core.SubStateActivated,
	"PAST_DUE":  core.SubStatePastDue,
	"CANCELLED": core.SubStateCancelled,
	"CANCELED":  core.SubStateCancelled,
	"FAILED":    core.SubStateFailed,
}

// stateEvent разбирает уведомление о статусе подписки: id в нём это номер подписки, как и subscriptionId.
// Номеров платежа и списания у события нет, статуса платежа тоже: деньги приходят только уведомлением о списании.
// Незнакомый статус уходит ядру словом из [a-z0-9_], ядро запишет его в журнал и ничего не сделает.
func stateEvent(hook apiTx, state string) (core.GatewayEvent, error) {
	sub := hook.SubscriptionID
	if sub == "" {
		sub = hook.id()
	}
	if sub == "" {
		return core.GatewayEvent{}, errors.New("в уведомлении Platega о подписке нет её номера")
	}
	if id := hook.id(); id != "" && id != sub {
		return core.GatewayEvent{}, errors.New("в уведомлении Platega о подписке два разных номера")
	}
	s, ok := subStates[state]
	if !ok {
		s = core.SubState(stateWord(state))
	}
	return core.GatewayEvent{Subscription: sub, SubState: s}, nil
}

// stateWord оставляет от незнакомого статуса строчные латинские буквы, цифры и _, не длиннее 32 знаков.
func stateWord(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if b.Len() == 32 {
			break
		}
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '_' {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "unknown"
	}
	return b.String()
}

// subInfo это нужное сверке из GET /subscription/{id}: статус, число успешных списаний и время последнего
// (в chargeMetrics и в корне ответа). Остальное (почта плательщика, ссылка отмены) не читается.
type subInfo struct {
	Status  subStatus `json:"status"`
	Last    stamp     `json:"lastChargeAt"`
	Metrics struct {
		Success int64 `json:"chargesSuccess"`
		Last    stamp `json:"lastChargeAt"`
	} `json:"chargeMetrics"`
}

// stamp это время из ответа Platega строкой RFC 3339 с поясом. Другое значение (число, null, время без пояса)
// остаётся нулём: время неизвестно.
type stamp struct{ t time.Time }

func (s *stamp) UnmarshalJSON(b []byte) error {
	var str string
	if json.Unmarshal(b, &str) == nil {
		s.t, _ = time.Parse(time.RFC3339, str)
	}
	return nil
}

// subStatus это статус подписки строкой. В списке подписок документация даёт его числом: такое значение
// не разбирается и считается незнакомым.
type subStatus string

func (s *subStatus) UnmarshalJSON(b []byte) error {
	var str string
	if json.Unmarshal(b, &str) == nil {
		*s = subStatus(str)
	}
	return nil
}

// pastDue: очередное списание не прошло, касса ещё попробует.
func (s subStatus) pastDue() bool {
	return strings.EqualFold(strings.ReplaceAll(string(s), "_", ""), "pastdue")
}

// ended: подписка не оформилась (Failed) или отменена.
func (s subStatus) ended() bool {
	switch strings.ToLower(string(s)) {
	case "failed", "cancelled", "canceled":
		return true
	}
	return false
}

// checkSub сверяет платёж подписки. Оплатой сверка его не делает никогда: номера списания у неё нет, а зачисление
// без него зачло бы то же списание второй раз, когда придёт уведомление. Успешные списания есть: ChargedUnseen,
// ядро позовёт админов повторить уведомление из кабинета Platega. Подписка не оформилась или отменена без списаний:
// платёж не удался.
func (g *Gateway) checkSub(ctx context.Context, p core.Payment) (core.GatewayEvent, error) {
	s, err := g.subscription(ctx, p.ExternalID)
	if err != nil {
		return core.GatewayEvent{}, err
	}
	ev := core.GatewayEvent{ExternalID: p.ExternalID, Status: core.PayPending}
	switch {
	case s.Metrics.Success > 0:
		ev.ChargedUnseen = true
	case s.Status.ended():
		ev.Status = core.PayFailed
	}
	return ev, nil
}

// ChargedSince говорит, списала ли Platega по подписке ref позже since: успешные списания есть, подписка
// не просрочена (у просроченной последней была неудачная попытка) и последнее списание позже since. Время
// последнего списания берётся из chargeMetrics, без него из корня ответа. Время неизвестно: ответ «нет», отличить
// новое списание от уже пришедшего не по чему.
func (g *Gateway) ChargedSince(ctx context.Context, ref string, since time.Time) (bool, error) {
	if ref == "" {
		return false, errors.New("нет номера подписки Platega")
	}
	s, err := g.subscription(ctx, ref)
	if err != nil {
		return false, err
	}
	last := s.Metrics.Last.t
	if last.IsZero() {
		last = s.Last.t
	}
	return s.Metrics.Success > 0 && !s.Status.pastDue() && last.After(since), nil
}

// subscription читает подписку ref из GET /subscription/{id}.
func (g *Gateway) subscription(ctx context.Context, ref string) (subInfo, error) {
	var s subInfo
	err := g.do(ctx, http.MethodGet, "/subscription/"+url.PathEscape(ref), nil, &s)
	return s, err
}
