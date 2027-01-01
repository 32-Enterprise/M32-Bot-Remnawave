package core

import (
	"context"
	"math"
	"time"
)

const day = 24 * time.Hour

// daysOf это n дней длительностью. time.Duration вмещает около 292 лет: срок длиннее считается этим пределом,
// дата окончания уходит вперёд, а не в прошлое.
func daysOf(n int) time.Duration {
	const most = int(math.MaxInt64 / int64(day))
	return time.Duration(min(n, most)) * day
}

// Sub отдаёт подписку абонента. Нет подписки: ErrNotFound.
func (c *Core) Sub(ctx context.Context, userID int64) (Subscription, error) {
	return c.store.SubByUser(ctx, userID)
}

// activeUser берёт абонента и отказывает, если он забанен.
func activeUser(tx Tx, userID int64) (User, error) {
	u, err := tx.User(userID)
	if err != nil {
		return u, err
	}
	if !u.BannedAt.IsZero() {
		return u, ErrBanned
	}
	return u, nil
}

// Tariff отдаёт тариф по id, в том числе скрытый: абонент с ним видит, что купил. Version в нём для формы правки.
func (c *Core) Tariff(ctx context.Context, id int64) (Tariff, error) {
	var t Tariff
	err := c.store.Tx(ctx, func(tx Tx) error {
		var err error
		t, err = tx.Tariff(id)
		return err
	})
	if err != nil {
		return t, err
	}
	t.Version = tariffPrint(t)
	return t, nil
}

// EndingSoon говорит, что подписка скоро кончится: идёт мягкий доступ или срок идёт, следующий тариф не оплачен
// и до конца не больше дней, чем наибольший порог напоминаний remind.days (с этого дня бот напоминает о продлении).
// Напоминания выключены: скоро кончается только мягкий доступ.
func (c *Core) EndingSoon(s Subscription) bool {
	now := c.clock.Now()
	if s.InGrace(now) {
		return true
	}
	marks := remindDays(c.cfg.String("remind.days"))
	if len(marks) == 0 || !s.running(now) || s.NextTariffID != 0 {
		return false
	}
	return !s.ExpiresAt.After(now.Add(time.Duration(marks[len(marks)-1]) * day))
}
