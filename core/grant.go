package core

import (
	"context"
	"errors"
	"time"
)

// maxGrantDays это предел дней за одну выдачу: опечатка «3000» не подарит восемь лет.
const maxGrantDays = 365

// GrantDays продлевает текущую подписку абонента на days дней от имени админа. Нужно право grant.
// Живая подписка продлевается от даты окончания, истёкшая от сегодня. Без подписки дни не выдаются:
// тариф выбирает админ в админке. Когда дни выдаёт помощник, владелец получает тревогу.
func (c *Core) GrantDays(ctx context.Context, actor Actor, userID int64, days int) (Subscription, error) {
	return c.grantDays(ctx, actor, userID, days, "")
}

// GrantDaysOnce это GrantDays по ключу повтора из админки или кнопки бота: повтор с тем же ключом не продлевает
// второй раз и не пишет в журнал, отдаёт подписку как есть и replayed true.
func (c *Core) GrantDaysOnce(ctx context.Context, actor Actor, userID int64, days int, key string) (Subscription, bool, error) {
	if err := CheckRequestKey(key); err != nil {
		return Subscription{}, false, err
	}
	sub, err := c.grantDays(ctx, actor, userID, days, key)
	if !errors.Is(err, errReplayed) {
		return sub, false, err
	}
	sub, err = c.store.SubByUser(ctx, userID)
	return sub, true, err
}

func (c *Core) grantDays(ctx context.Context, actor Actor, userID int64, days int, key string) (Subscription, error) {
	if days < 1 || days > maxGrantDays {
		return Subscription{}, ErrInvalid
	}
	var out Subscription
	err := c.asAdmin(ctx, actor, PermGrant, "sub.grant_days", func(tx Tx, a Admin, now time.Time) (string, map[string]string, error) {
		if err := seen(tx, userID, "grant", key); err != nil {
			return "", nil, err
		}
		sub, err := tx.SubByUser(userID)
		if errors.Is(err, ErrNotFound) {
			return "", nil, ErrNoSub
		}
		if err != nil {
			return "", nil, err
		}
		fromGrace := sub.InGrace(now)
		endPaidDevices(&sub, now)
		base := renewBase(&sub, now, days)
		sub.ExpiresAt = base.Add(time.Duration(days) * day)
		sub.Status, sub.UpdatedAt = SubActive, now
		if _, err := tx.SaveSub(sub); err != nil {
			return "", nil, err
		}
		if err := syncRenewed(tx, sub, fromGrace, now); err != nil {
			return "", nil, err
		}
		if !a.Owner {
			vars := map[string]string{"admin": itoa(a.TgID), "user_id": itoa(userID), "days": itoa(int64(days))}
			if err := c.alert(tx, "admin.helper_days", vars, now); err != nil {
				return "", nil, err
			}
		}
		if err := c.ownerWeb(ctx, tx, a, "grant.days", "абонент "+itoa(userID)+", "+itoa(int64(days))+" дн.", now); err != nil {
			return "", nil, err
		}
		out = sub
		return userTarget(userID), map[string]string{"days": itoa(int64(days))}, claim(tx, userID, "grant", key, now)
	})
	return out, err
}

// endPaidDevices ограничивает докупленные устройства оплаченным сроком перед бесплатным продлением (дни от админа,
// промокод): эти дни идут с лимитами тарифа. Срок, уже ограниченный раньше, остаётся прежним.
func endPaidDevices(sub *Subscription, now time.Time) {
	live := sub.Status == SubActive && sub.ExpiresAt.After(now)
	if sub.ExtraDevices == 0 || !sub.ExtraDevicesUntil.IsZero() || !(live || sub.InGrace(now)) {
		return
	}
	sub.ExtraDevicesUntil = sub.ExpiresAt
}
