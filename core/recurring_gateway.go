package core

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"
)

// Recurrer это касса, которая умеет автоплатёж: сохранить способ оплаты, списать по нему и отозвать его.
// Способ оплаты это строка, которую выдала касса (номер способа, RebillId, токен), номера карты в ней нет.
// Все такие кассы работают в рублях: сумма платежа у кассы равна сумме платежа у нас.
type Recurrer interface {
	// CreateSaving как Create, но просит кассу сохранить способ оплаты. Способ придёт в событии
	// об оплате (GatewayEvent.Method) или в ответе Status.
	CreateSaving(ctx context.Context, p Payment) (Invoice, error)
	// Charge списывает p.Amount по сохранённому способу без участия абонента. key это ключ идемпотентности:
	// повтор вызова с тем же ключом не списывает второй раз, пустой ключ касса не принимает. Ответ «принято»
	// не значит «списано»: оплату подтверждает только вебхук или сверка. Отказ кассы приходит как
	// ChargeResult.Declined, недоступность кассы как error. Текст ошибки не содержит способа оплаты.
	// hooks это проверки ядра: касса спрашивает hooks.Allow прямо перед запросом списания и не списывает
	// без «да»; пустые hooks значат «списывать нельзя».
	Charge(ctx context.Context, method string, p Payment, key string, hooks ChargeHooks) (ChargeResult, error)
	// Revoke отзывает способ у кассы. Если касса способ уже забыла, это не ошибка.
	// Касса, у которой отзыва нет, ничего не делает: способ перестаёт использоваться у нас.
	Revoke(ctx context.Context, method string) error
}

// Subscriber это касса, у которой автоплатёж это подписка на стороне кассы: она сама списывает раз в период,
// а мы принимаем её уведомления о списаниях (как у автоплатежа звёздами). Сумма подписки у кассы равна полной цене
// продления, при её изменении подписка отменяется и абонента просят оформить заново.
type Subscriber interface {
	// CreateSubscription оформляет подписку: ссылка, по которой абонент подтверждает её и платит первый период.
	// p.Amount это сумма каждого списания, days период. Номер подписки касса вернёт в уведомлении (GatewayEvent.Method).
	// Касса, которая выдаёт номер подписки сразу, отдаёт его в Invoice.ExternalID: первое списание придёт с ним
	// в GatewayEvent.Subscription и своим номером в ExternalID, без нашего номера платежа, и ядро зачтёт его этому платежу.
	CreateSubscription(ctx context.Context, p Payment, days int) (Invoice, error)
	// Revoke отменяет подписку у кассы по её номеру. Если её уже нет, это не ошибка.
	Revoke(ctx context.Context, ref string) error
}

// SubscriptionLimits это касса-подписка, которая оформляет не любой срок и не любую сумму (Platega: интервал «день»
// до 31, сумма целыми рублями). Интерфейс необязательный: касса без него оформляет любые.
type SubscriptionLimits interface {
	// Subscribes говорит, оформит ли касса подписку на days дней с суммой amount копеек за период.
	Subscribes(days int, amount int64) bool
}

// SubscriptionChecker это касса-подписка, которая по запросу говорит, списывала ли она по подписке. Сверка
// спрашивает её, когда срок абонента прошёл, а уведомления о продлении не было. Интерфейс необязательный: кассу
// без него сверка не спрашивает.
type SubscriptionChecker interface {
	// ChargedSince говорит, было ли успешное списание по подписке ref позже since.
	ChargedSince(ctx context.Context, ref string, since time.Time) (bool, error)
}

// subscribes говорит, оформит ли касса g подписку на срок и сумму. Касса без пределов оформит любые.
func subscribes(g Gateway, days int, amount int64) bool {
	l, ok := g.(SubscriptionLimits)
	return !ok || l.Subscribes(days, amount)
}

// ChargeHooks это проверки ядра на один вызов Charge. Нулевое значение списание запрещает: касса, которую позвали
// без проверок, денег не берёт.
type ChargeHooks struct {
	// Allowed перечитывает согласие. true: списывать можно. false: согласие отключено, касса не списывает
	// и отвечает отказом. Ошибка: проверить не вышло (сбой базы), касса не списывает и отдаёт ошибку,
	// попытка ждёт и повторится, отказом она не считается.
	Allowed func() (bool, error)
	// RecordExt записывает номер платежа кассы до списания. Касса без ключа повтора, у которой списание идёт
	// в несколько запросов (Т-Банк: Init и Charge), зовёт его между ними. Ошибка значит «не списывать»: денег
	// не взято, ядро повторит попытку заново. Записанный номер ядро уже не повторяет, а сверяет статус у кассы.
	RecordExt func(ext string) error
}

// ErrNoChargeHooks это отказ кассы списывать без проверок ядра.
var ErrNoChargeHooks = errors.New("списание без проверок ядра не идёт")

// ConsentOff это причина отказа кассы, когда ядро запретило списание: согласие отключено.
const ConsentOff = "согласие отключено"

// Allow спрашивает ядро, можно ли списывать. Без проверки: ErrNoChargeHooks, списывать нельзя.
func (h ChargeHooks) Allow() (bool, error) {
	if h.Allowed == nil {
		return false, ErrNoChargeHooks
	}
	return h.Allowed()
}

// Record записывает номер платежа кассы до списания. Без записи: ErrNoChargeHooks, списывать нельзя.
func (h ChargeHooks) Record(ext string) error {
	if h.RecordExt == nil {
		return ErrNoChargeHooks
	}
	return h.RecordExt(ext)
}

// ChargeResult это ответ кассы на списание.
type ChargeResult struct {
	ExternalID string // номер платежа в кассе, если касса его выдала
	Declined   bool   // касса отказала в списании
	Reason     string // причина отказа для журнала, без данных абонента
}

// MethodSealer шифрует способ оплаты ключом настроек. Реализует его settings.Settings.
type MethodSealer interface {
	SealMethod(plain string) (string, error)
	OpenMethod(stored string) (string, error)
}

// revoker отдаёт кассу, которая умеет отозвать способ оплаты или подписку.
func (c *Core) revoker(name string) (interface {
	Revoke(context.Context, string) error
}, bool) {
	g, ok := c.gateway(name)
	if !ok {
		return nil, false
	}
	r, ok := g.(interface {
		Revoke(context.Context, string) error
	})
	return r, ok
}

// refHash это хэш номера подписки кассы: по нему находится согласие, сам номер лежит только зашифрованным.
func refHash(gateway, ref string) string {
	sum := sha256.Sum256([]byte("recurring-ref/" + gateway + "/" + ref))
	return hex.EncodeToString(sum[:])
}

// recurrer отдаёт кассу, если она умеет автоплатёж.
func (c *Core) recurrer(name string) (Recurrer, bool) {
	g, ok := c.gateway(name)
	if !ok {
		return nil, false
	}
	r, ok := g.(Recurrer)
	return r, ok
}

// subscriber отдаёт кассу, если автоплатёж у неё подписка на стороне кассы.
func (c *Core) subscriber(name string) (Subscriber, bool) {
	g, ok := c.gateway(name)
	if !ok {
		return nil, false
	}
	s, ok := g.(Subscriber)
	return s, ok
}

// RecurringOn говорит, включён ли автоплатёж: настройка и ключ шифрования способов оплаты.
func (c *Core) RecurringOn() bool { return c.cfg.Bool("recurring.enabled") && c.methods != nil }

// RecurringGateways отдаёт кассы, которыми можно оплатить с автоплатежом срок days с суммой продления amount:
// видимые, умеющие сохранять способ или вести подписку. Касса-подписка с пределами видна, только если оформит
// такой срок и сумму.
func (c *Core) RecurringGateways(days int, amount int64) []GatewayInfo {
	return c.recurringGateways(func(g Gateway) bool { return subscribes(g, days, amount) })
}

// AutopayGateways отдаёт кассы с автоплатежом для запомненного выбора абонента: срок выбора и сумма продления
// из условий согласия. Выбора нет или условий нет (срок слишком короткий, тарифа нет): кассы с автоплатежом без
// проверки срока и суммы, отказ абонент увидит в условиях. Выбор это платный пробный (он дешевле продления,
// одной суммой подписку на него не оформить, planPayment) или другой тариф, пока идёт текущий (switchQueued):
// кассы-подписки не видны.
func (c *Core) AutopayGateways(ctx context.Context, userID int64) []GatewayInfo {
	all := func(Gateway) bool { return true }
	pb, ok := c.PendingChoice(ctx, userID)
	if !ok {
		return c.recurringGateways(all)
	}
	if queued, err := c.switchQueued(ctx, userID, pb.TariffID); pb.Trial || queued || err != nil {
		return c.recurringGateways(func(Gateway) bool { return false })
	}
	_, amount, err := c.consentTerms(ctx, userID, pb.TariffID, pb.Days)
	if err != nil {
		return c.recurringGateways(all)
	}
	return c.RecurringGateways(pb.Days, amount)
}

// switchQueued говорит, что тариф tariffID абонент сейчас купит ждущей сменой: идёт другой тариф, не пробный.
// Подписку кассы на такой тариф не оформить: касса списывает раз в срок от первого списания, а тариф включится
// только после текущего.
func (c *Core) switchQueued(ctx context.Context, userID, tariffID int64) (bool, error) {
	var sub Subscription
	err := c.store.Tx(ctx, func(tx Tx) error {
		var err error
		sub, err = tx.SubByUser(userID)
		return err
	})
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	return err == nil && sub.switchWaits(tariffID, c.clock.Now()), err
}

// recurringGateways отдаёт видимые кассы с автоплатежом: умеющие сохранять способ и кассы-подписки, которые
// пропускает fits.
func (c *Core) recurringGateways(fits func(Gateway) bool) []GatewayInfo {
	if !c.RecurringOn() {
		return nil
	}
	var out []GatewayInfo
	for _, info := range c.Gateways() {
		g, _ := c.gateway(info.Name)
		_, rec := g.(Recurrer)
		_, sub := g.(Subscriber)
		if rec || (sub && fits(g)) {
			out = append(out, info)
		}
	}
	return out
}

// payPlan это путь счёта в кассе: чем касса его создаёт, сумма платежа и признак платежа подписки.
type payPlan struct {
	create    func(context.Context, Payment) (Invoice, error)
	amount    int64
	recurring bool
}

// planPayment выбирает путь счёта: обычный, с сохранением способа (Recurrer) или подписка кассы (Subscriber).
// Подписка списывает сумму за каждый период, первый тоже: это цена продления из согласия, а не сумма пополнения.
// Платёж подписки помечается Recurring: пока он ждёт, номер кассы у него это номер подписки.
func planPayment(g Gateway, offer *ConsentOffer, amount int64) (payPlan, error) {
	plan := payPlan{create: g.Create, amount: amount}
	if offer == nil {
		return plan, nil
	}
	switch r := g.(type) {
	case Recurrer:
		plan.create = r.CreateSaving
	case Subscriber:
		// Платный пробный дешевле продления, одной суммой его не оформить. Касса с пределами не оформит любой срок.
		if offer.Trial || !subscribes(g, offer.Days, offer.Amount) {
			return payPlan{}, ErrNotRecurring
		}
		days := offer.Days
		plan = payPlan{amount: offer.Amount, recurring: true,
			create: func(ctx context.Context, p Payment) (Invoice, error) { return r.CreateSubscription(ctx, p, days) }}
	default:
		return payPlan{}, ErrNotRecurring
	}
	return plan, nil
}
