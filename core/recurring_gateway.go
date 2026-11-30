package core

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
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
	CreateSubscription(ctx context.Context, p Payment, days int) (Invoice, error)
	// Revoke отменяет подписку у кассы по её номеру. Если её уже нет, это не ошибка.
	Revoke(ctx context.Context, ref string) error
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

// RecurringGateways отдаёт кассы, которыми можно оплатить с автоплатежом: видимые и умеющие сохранять способ.
func (c *Core) RecurringGateways() []GatewayInfo {
	if !c.RecurringOn() {
		return nil
	}
	var out []GatewayInfo
	for _, g := range c.Gateways() {
		_, rec := c.recurrer(g.Name)
		_, sub := c.subscriber(g.Name)
		if rec || sub {
			out = append(out, g)
		}
	}
	return out
}
