package core

import (
	"context"
	"errors"
	"time"
)

// NextRenew это следующее продление подписки тем же сроком: сколько оно стоит и когда за него спишут.
type NextRenew struct {
	// Amount это цена продления тем же сроком, копейки: цена купленного срока своего тарифа, даже скрытого,
	// и докупленные устройства, столько и спишет продление (renewPrice). 0: тем же сроком не продлить: подписка
	// пробная или перенесённая из панели, у тарифа нет этого срока или самого тарифа.
	Amount int64
	// At это когда спишут. Автоплатёж: в начале своего окна перед окончанием, повтор после отказа не раньше
	// следующей попытки, окно уже идёт: сейчас; касса, которая ведёт подписку сама, списывает в конце срока.
	// Автопродление с баланса: в конце срока. Нуль: продление не запланировано: автопродление и автоплатёж
	// выключены, следующий период уже оплачен сменой тарифа или срок вышел и с баланса подписку не продлить.
	At time.Time
	// Autopay: спишет автоплатёж, иначе баланс.
	Autopay bool
}

// RenewOf считает следующее продление подписки по правилам, по которым его проводят автоплатёж (chargeOne)
// и автопродление с баланса (AutoRenewDue).
func (c *Core) RenewOf(ctx context.Context, s Subscription) (NextRenew, error) {
	var n NextRenew
	if s.Trial || s.Imported {
		return n, nil
	}
	err := c.store.Tx(ctx, func(tx Tx) error {
		now := c.clock.Now()
		t, err := tx.Tariff(s.TariffID)
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		p, ok := t.period(s.PeriodDays)
		if !ok {
			return nil
		}
		n.Amount = c.renewPrice(t, p, s, true, now)
		if s.NextTariffID != 0 || !s.Live(now) {
			return nil
		}
		cs, covers, err := autopayCovers(tx, s)
		if err != nil {
			return err
		}
		switch {
		case covers && !cs.Scheduled:
			n.At, n.Autopay = s.ExpiresAt.Add(-c.autopayWindow(s.PeriodDays)), true
			if cs.NextAt.After(n.At) {
				n.At = cs.NextAt
			}
			if now.After(n.At) {
				n.At = now
			}
		case covers && s.running(now):
			n.At, n.Autopay = s.ExpiresAt, true
		case s.AutoRenew && s.running(now):
			n.At = s.ExpiresAt
		}
		return nil
	})
	return n, err
}

// autopayWindow это за сколько до окончания автоплатёж списывает за подписку на periodDays дней:
// recurring.before_hours, но не больше половины срока, чтобы одна подписка не продлилась дважды подряд.
func (c *Core) autopayWindow(periodDays int) time.Duration {
	before := time.Duration(c.cfg.Int("recurring.before_hours")) * time.Hour
	return min(before, daysOf(periodDays)/2)
}
