package core

import (
	"context"
	"errors"
	"slices"
	"time"
)

// buyTraffic докупает пакет трафика из настройки addons.traffic к живой платной подписке.
// Пакет добавляется к лимиту тарифа и живёт, пока идёт подписка: при смене тарифа и окончании он сгорает.
func (c *Core) buyTraffic(ctx context.Context, userID, gb int64, key string) (Subscription, bool, error) {
	price, ok := trafficPacks(c.cfg.String("addons.traffic"))[gb]
	var off error
	if !ok {
		off = ErrAddonOff
	}
	return c.addon(ctx, userID, RefTraffic, key, off, func(sub *Subscription, t Tariff, now time.Time) (int64, error) {
		if t.TrafficBytes <= 0 {
			return 0, ErrUnlimited
		}
		// Пакет живёт до конца текущего периода. Пакет прошлого периода, ещё не сгоревший после
		// продления, продлевается вместе с новым: два срока у одного числа не хранятся.
		sub.ExtraTrafficBytes += gb * gib
		sub.ExtraTrafficUntil = sub.ExpiresAt
		return price, nil
	})
}

// buyDevice докупает одно устройство до конца текущего периода: цена за 30 дней пропорционально оставшимся дням.
// Устройство переходит в следующий период, продление стоит с ним дороже.
func (c *Core) buyDevice(ctx context.Context, userID int64, key string) (Subscription, bool, error) {
	var off error
	if c.cfg.Int("addons.device_month") <= 0 {
		off = ErrAddonOff
	}
	return c.addon(ctx, userID, RefDevice, key, off, func(sub *Subscription, t Tariff, now time.Time) (int64, error) {
		if t.Devices <= 0 {
			return 0, ErrUnlimited
		}
		if sub.ExtraDevices >= maxExtraDevices {
			return 0, ErrInvalid
		}
		days := int((deviceEnd(*sub).Sub(now) + day - 1) / day) // неполный день считается целым
		sub.ExtraDevices++
		return devicesCost(c, 1, days), nil
	})
}

// addon это общая часть докупки: живая платная подписка, цена списывается, панель догоняет через очередь.
// off это отказ докупки по настройкам (выключена): он идёт после проверок входа, техработы и оферта важнее.
func (c *Core) addon(ctx context.Context, userID int64, kind RefType, key string, off error,
	apply func(sub *Subscription, t Tariff, now time.Time) (int64, error)) (Subscription, bool, error) {
	var out Subscription
	err := c.asUser(ctx, userID, userAct{kind: string(kind), legal: true, active: true}, key, func(tx Tx, _ User, now time.Time) (bool, error) {
		if off != nil {
			return false, off
		}
		sub, err := tx.SubByUser(userID)
		if err != nil && !errors.Is(err, ErrNotFound) {
			return false, err
		}
		if err != nil || sub.Trial || sub.Imported || sub.Status != SubActive || !sub.ExpiresAt.After(now) {
			return false, ErrNoSub
		}
		t, err := tx.Tariff(sub.TariffID)
		if err != nil {
			return false, err
		}
		price, err := apply(&sub, t, now)
		if err != nil {
			return false, err
		}
		if price > 0 {
			if _, err := debit(tx, now, entry{UserID: userID, Amount: price, Reason: ReasonBuy, Ref: kind, Comment: t.Name,
				Key: requestKey(string(kind), key)}); err != nil {
				return false, needMoney(tx, userID, price, err)
			}
		}
		sub.UpdatedAt = now
		if _, err := tx.SaveSub(sub); err != nil {
			return false, err
		}
		out = sub
		return true, enqueueSync(tx, sub.ID, now)
	})
	if errors.Is(err, errReplayed) {
		cur, serr := c.store.SubByUser(ctx, userID)
		return cur, true, serr
	}
	return out, false, err
}

// TrafficPack это пакет трафика: гигабайты и цена в копейках.
type TrafficPack struct {
	GB    int64
	Price int64
}

// AddonOffer это то, что абонент может докупить сейчас. Пусто: докупать нечего.
type AddonOffer struct {
	Traffic     []TrafficPack // пакеты по возрастанию; пусто, если тариф безлимитный или пакетов нет
	DevicePrice int64         // цена устройства до конца периода; 0, если докупить нельзя
}

// Addons считает, что абонент может докупить к своей подписке и почём. Цены те же, что спишут BuyTraffic и BuyDevice.
func (c *Core) Addons(ctx context.Context, userID int64) (AddonOffer, error) {
	var out AddonOffer
	err := c.store.Tx(ctx, func(tx Tx) error {
		now := c.clock.Now()
		sub, err := tx.SubByUser(userID)
		if err != nil && !errors.Is(err, ErrNotFound) {
			return err
		}
		if err != nil || sub.Trial || sub.Imported || sub.Status != SubActive || !sub.ExpiresAt.After(now) {
			return nil
		}
		t, err := tx.Tariff(sub.TariffID)
		if err != nil {
			return err
		}
		if t.TrafficBytes > 0 {
			for gb, price := range trafficPacks(c.cfg.String("addons.traffic")) {
				out.Traffic = append(out.Traffic, TrafficPack{GB: gb, Price: price})
			}
			slices.SortFunc(out.Traffic, func(a, b TrafficPack) int { return int(a.GB - b.GB) })
		}
		if t.Devices > 0 && sub.ExtraDevices < maxExtraDevices {
			out.DevicePrice = devicesCost(c, 1, int((deviceEnd(sub).Sub(now)+day-1)/day))
		}
		return nil
	})
	return out, err
}

// deviceEnd это до какого момента живёт докупленное устройство: до конца подписки или раньше, если дальше идут
// подаренные дни, за которые устройства не оплачены.
func deviceEnd(s Subscription) time.Time {
	if !s.ExtraDevicesUntil.IsZero() && s.ExtraDevicesUntil.Before(s.ExpiresAt) {
		return s.ExtraDevicesUntil
	}
	return s.ExpiresAt
}
