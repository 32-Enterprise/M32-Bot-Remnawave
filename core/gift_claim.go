package core

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"
)

// Защита от перебора кодов подарков: неверные попытки считаются на абонента и на IP запроса (если он известен).
// Общего предела на всех нет: он дал бы одному перебирающему закрыть получение подарков всем. Срабатывание предела
// шлёт владельцу тревогу не чаще раза в час.
const (
	giftTries   = 10
	giftIPTries = 30
	giftWindow  = 10 * time.Minute
)

var giftCodeRe = regexp.MustCompile(`^[a-z2-7]{26}$`)

// GiftClaim это итог получения подарка. Queued: у получателя была живая подписка другого тарифа, подарок встал
// ждущей сменой и включится, когда она закончится.
type GiftClaim struct {
	Gift       Gift
	TariffName string
	Sub        Subscription
	Queued     bool
}

// planGift собирает покупку из подарка: цена и срок взяты из записи подарка, а не из тарифа, поэтому правка цены
// или срока после покупки подарок не меняет. Тариф может быть скрыт: подарок уже оплачен.
func planGift(tx Tx, userID int64, g Gift, now time.Time) (buyPlan, error) {
	var b buyPlan
	var err error
	if b.buyer, err = activeUser(tx, userID); err != nil {
		return b, err
	}
	if b.tariff, err = tx.Tariff(g.TariffID); err != nil {
		return b, err
	}
	b.period = Period{Days: g.Days, Price: g.Price}
	b.gift = true
	b.sub, err = tx.SubByUser(userID)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return b, err
	}
	b.exists = err == nil
	b.live = b.exists && b.sub.Status == SubActive && b.sub.ExpiresAt.After(now)
	same := b.exists && !b.sub.Trial && b.sub.TariffID == g.TariffID
	// Ждущая смена одна. Тот же тариф её не трогает и просто продлевается, другой подождёт: подарок остаётся целым.
	if b.exists && b.sub.NextTariffID != 0 && !same {
		return b, ErrPlanQueued
	}
	b.queue = b.live && !b.sub.Trial && !same
	// Денег подарок не списывает, поэтому в ждущей смене нечего возвращать на баланс получателя.
	return b, nil
}

// ClaimGift отдаёт получателю подарок по коду из ссылки. В одной транзакции: подарок помечается полученным,
// дни добавляются как при покупке этого тарифа на этот срок без списания, пригласившему покупателя начисляется
// бонус, покупатель получает сообщение. Второй раз и чужие попытки отказ, дни не добавляются.
func (c *Core) ClaimGift(ctx context.Context, userID int64, code string) (GiftClaim, error) {
	if err := c.serving(ctx, userID); err != nil {
		return GiftClaim{}, err
	}
	if err := c.legalOK(ctx, userID); err != nil {
		return GiftClaim{}, err
	}
	code = strings.ToLower(strings.TrimSpace(code))
	now := c.clock.Now()
	keys := []string{"gift:" + itoa(userID)}
	if ip := ipOf(ctx); ip != "" {
		keys = append(keys, "gift:ip:"+ip)
	}
	if err := c.tx(ctx, func(tx Tx) error {
		for i, k := range keys {
			max := giftTries
			if i > 0 {
				max = giftIPTries
			}
			if err := countTry(tx, k, max, giftWindow, now); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		if errors.Is(err, ErrTooManyTries) {
			c.giftAlarm(ctx, now)
		}
		return GiftClaim{}, err
	}
	if !giftCodeRe.MatchString(code) {
		return GiftClaim{}, ErrGiftNotFound
	}

	var out GiftClaim
	err := c.tx(ctx, func(tx Tx) error {
		g, err := tx.GiftByHash(giftHash(code))
		if errors.Is(err, ErrNotFound) {
			return ErrGiftNotFound
		}
		if err != nil {
			return err
		}
		switch {
		case g.ClaimedBy != 0:
			return ErrGiftClaimed
		case !g.RefundedAt.IsZero() || !now.Before(g.ExpiresAt):
			return ErrGiftGone
		case g.BuyerID == userID:
			return ErrGiftSelf
		}
		b, err := planGift(tx, userID, g, now)
		if err != nil {
			return err
		}
		// Запомненный выбор больше не нужен: подарок уже дал подписку.
		if err := tx.DeletePendingBuy(userID); err != nil {
			return err
		}
		if ok, err := tx.ClaimGiftRow(g.ID, userID, now); err != nil {
			return err
		} else if !ok {
			return ErrGiftClaimed
		}
		if out.Sub, err = c.applyBuy(tx, b, g.Days, 0, now); err != nil {
			return err
		}
		if err := c.endGiftedDevices(tx, b, &out.Sub, now); err != nil {
			return err
		}
		g.ClaimedBy, g.ClaimedAt = userID, now
		out.Gift, out.TariffName, out.Queued = g, b.tariff.Name, b.queue
		if err := c.giftBonus(tx, g, now); err != nil {
			return err
		}
		if err := enqueueNotify(tx, NotifyTask{UserID: g.BuyerID, Key: "notify.gift_claimed",
			Vars: map[string]string{"tariff": b.tariff.Name, "days": itoa(int64(g.Days))}}, now); err != nil {
			return err
		}
		// Удачная попытка не в счёт.
		for _, k := range keys {
			if err := untry(tx, k); err != nil {
				return err
			}
		}
		return nil
	})
	return out, err
}

// giftBonus начисляет пригласившему покупателя бонус за подарок. Он платится, когда подарок забрали: до этого
// подарок может вернуться деньгами, и бонус за возвращённые деньги был бы бесплатным.
func (c *Core) giftBonus(tx Tx, g Gift, now time.Time) error {
	buyer, err := tx.User(g.BuyerID)
	if err != nil {
		return err
	}
	return c.referralBonus(tx, buyer, RefRefGift, g.ID, g.Price, now)
}

// giftLinkRe находит код в ссылке подарка из сообщения: «…?start=g_<код>».
var giftLinkRe = regexp.MustCompile(`(?i)g_([a-z2-7]{26})\b`)

// GiftCodeFrom достаёт код подарка из того, что вставил человек: сам код или ссылка из сообщения. Ничего похожего
// на ссылку нет: отдаёт текст как есть, дальше его отвергнет проверка кода.
func GiftCodeFrom(text string) string {
	text = strings.TrimSpace(text)
	if m := giftLinkRe.FindStringSubmatch(text); m != nil {
		return m[1]
	}
	return text
}

// endGiftedDevices ограничивает докупленные устройства оплаченным периодом: подарок того же тарифа продлевает
// подписку, но не устройства. Они заканчиваются, когда кончается срок, за который заплачено, а подаренные дни идут
// с лимитами тарифа. Если срок уже ограничен прошлым подарком, он остаётся прежним.
func (c *Core) endGiftedDevices(tx Tx, b buyPlan, sub *Subscription, now time.Time) error {
	same := b.exists && !b.sub.Trial && b.sub.TariffID == b.tariff.ID
	if !same || !(b.live || b.sub.InGrace(now)) || b.queue || sub.ExtraDevices == 0 {
		return nil
	}
	until := b.sub.ExtraDevicesUntil
	if until.IsZero() {
		until = b.sub.ExpiresAt
	}
	sub.ExtraDevicesUntil, sub.UpdatedAt = until, now
	_, err := tx.SaveSub(*sub)
	return err
}

// giftAlarm сообщает владельцу, что коды подарков перебирают: один раз за час.
func (c *Core) giftAlarm(ctx context.Context, now time.Time) {
	_ = c.tx(ctx, func(tx Tx) error {
		first, err := tx.AddNotice(0, "gift_bruteforce", now.Truncate(time.Hour).Format(time.RFC3339), now)
		if err != nil || !first {
			return err
		}
		return c.alert(tx, "admin.gift_bruteforce", nil, now)
	})
}
