package core

import "context"

// Recurrer это касса, которая умеет автоплатёж: сохранить способ оплаты, списать по нему и отозвать его.
// Способ оплаты это строка, которую выдала касса (номер способа, RebillId, токен), номера карты в ней нет.
// Все такие кассы работают в рублях: сумма платежа у кассы равна сумме платежа у нас.
type Recurrer interface {
	// CreateSaving как Create, но просит кассу сохранить способ оплаты. Способ придёт в событии
	// об оплате (GatewayEvent.Method) или в ответе Status.
	CreateSaving(ctx context.Context, p Payment) (Invoice, error)
	// Charge списывает p.Amount по сохранённому способу без участия абонента. key это ключ идемпотентности:
	// повтор вызова с тем же ключом не списывает второй раз. Ответ «принято» не значит «списано»:
	// оплату подтверждает только вебхук или сверка. Отказ кассы приходит как ChargeResult.Declined,
	// недоступность кассы как error. Текст ошибки не содержит способа оплаты.
	Charge(ctx context.Context, method string, p Payment, key string) (ChargeResult, error)
	// Revoke отзывает способ у кассы. Если касса способ уже забыла, это не ошибка.
	// Касса, у которой отзыва нет, ничего не делает: способ перестаёт использоваться у нас.
	Revoke(ctx context.Context, method string) error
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

// recurrer отдаёт кассу, если она умеет автоплатёж.
func (c *Core) recurrer(name string) (Recurrer, bool) {
	g, ok := c.gateway(name)
	if !ok {
		return nil, false
	}
	r, ok := g.(Recurrer)
	return r, ok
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
		if _, ok := c.recurrer(g.Name); ok {
			out = append(out, g)
		}
	}
	return out
}
