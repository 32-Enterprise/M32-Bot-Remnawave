package core

import (
	"context"
	"errors"
	"time"
)

// Buy списывает цену срока с баланса и выдаёт или продлевает подписку одной транзакцией.
// Панель получит изменения через очередь, поэтому её недоступность покупке не мешает.
//
// Тот же тариф продлевается от даты окончания, если подписка живая, иначе от сегодня.
// Пробный период заменяется купленным тарифом, оставшиеся дни сохраняются.
// Другой тариф при живой подписке не продаётся: смена тарифа с пересчётом будет позже.
func (c *Core) Buy(ctx context.Context, userID, tariffID int64, days int) (Subscription, error) {
	if err := c.serving(ctx, userID); err != nil {
		return Subscription{}, err
	}
	if err := c.legalOK(ctx, userID); err != nil {
		return Subscription{}, err
	}
	var out Subscription
	err := c.tx(ctx, func(tx Tx) error {
		var err error
		now := c.clock.Now()
		if out, err = c.buyTx(tx, userID, tariffID, days, "", now); err != nil {
			return err
		}
		if err := buyReceipt(tx, userID, days, out, now); err != nil {
			return err
		}
		// Купил сам: запомненная корзина больше не нужна, иначе следующее пополнение купило бы ещё раз.
		return tx.DeletePendingBuy(userID)
	})
	return out, err
}

// buyPlan это проверенная покупка: кто, что, за сколько и что у него уже есть.
type buyPlan struct {
	buyer  User
	tariff Tariff
	period Period
	sub    Subscription
	exists bool  // у абонента есть подписка
	live   bool  // и она ещё идёт
	queue  bool  // другой тариф при живой платной подписке: включится со следующего периода
	cost   int64 // к списанию: цена срока и докупленные устройства за этот срок
	gift   bool  // срок пришёл подарком: денег не списывали
}

// planBuy проверяет покупку без списания. Её зовут покупка и расчёт цены, поэтому правила одни.
func planBuy(c *Core, tx Tx, userID, tariffID int64, days int, now time.Time) (buyPlan, error) {
	var b buyPlan
	var err error
	if b.buyer, err = activeUser(tx, userID); err != nil {
		return b, err
	}
	if b.tariff, err = tx.Tariff(tariffID); err != nil {
		return b, err
	}
	var ok bool
	if b.period, ok = b.tariff.period(days); !ok {
		return b, ErrNoPeriod
	}
	b.sub, err = tx.SubByUser(userID)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return b, err
	}
	b.exists = err == nil
	b.live = b.exists && b.sub.Status == SubActive && b.sub.ExpiresAt.After(now)
	same := b.exists && !b.sub.Trial && b.sub.TariffID == tariffID

	// Скрытый тариф продлевает только тот, у кого он уже есть.
	if !b.tariff.Active && !same {
		return b, ErrTariffHidden
	}
	// Ждущая смена одна: пока она не включилась или не отменена, ничего больше не покупается.
	if b.exists && b.sub.NextTariffID != 0 {
		return b, ErrPlanQueued
	}
	b.queue = b.live && !b.sub.Trial && !same
	b.cost = b.period.Price
	// Устройства, которые заканчиваются раньше подаренных дней, при продлении не оплачиваются: они уже не продлятся.
	if same && b.sub.ExtraDevicesUntil.IsZero() {
		b.cost += devicesCost(c, b.sub.ExtraDevices, days)
	}
	return b, nil
}

// buyTx это покупка внутри уже открытой транзакции. key это ключ повтора списания: ключ запроса или событие,
// которое вызвало покупку (корзина, продление, списание автоплатежа); тот же ключ у абонента дважды не списывает.
func (c *Core) buyTx(tx Tx, userID, tariffID int64, days int, key string, now time.Time) (Subscription, error) {
	b, err := planBuy(c, tx, userID, tariffID, days, now)
	if err != nil {
		return Subscription{}, err
	}
	buyer, t := b.buyer, b.tariff

	var buyID int64
	if b.cost > 0 {
		buy, err := debit(tx, now, entry{UserID: userID, Amount: b.cost, Reason: ReasonBuy, Ref: RefTariff, Comment: t.Name, Key: key})
		if err != nil {
			return Subscription{}, needMoney(tx, userID, b.cost, err)
		}
		buyID = buy.ID
		// За ждущую смену бонус платится в день смены: до него её можно отменить с возвратом.
		if !b.queue {
			if err := c.referralBonus(tx, buyer, RefRefBuy, buy.ID, b.cost, now); err != nil {
				return Subscription{}, err
			}
		}
	}
	return c.applyBuy(tx, b, days, buyID, now)
}

// applyBuy включает купленный срок: ждущая смена при другом тарифе, иначе продление или новая подписка.
// Её зовут покупка с баланса и получение подарка: деньги к этому моменту уже разобраны. buyID это списание
// за ждущую смену, у подарка его нет.
func (c *Core) applyBuy(tx Tx, b buyPlan, days int, buyID int64, now time.Time) (Subscription, error) {
	sub, exists, tariffID, userID := b.sub, b.exists, b.tariff.ID, b.buyer.ID
	var err error
	if b.queue {
		// Текущий тариф доживает срок, новый ждёт. Панель не меняется до дня смены.
		sub.NextTariffID, sub.NextDays, sub.NextPrice, sub.NextBuyID, sub.UpdatedAt = tariffID, days, b.cost, buyID, now
		if b.gift {
			// Подарок: цена подарка запоминается для подписки, но это не деньги к возврату, поэтому смену отменить нельзя.
			sub.NextPrice, sub.NextGift = b.period.Price, true
		}
		_, err := tx.SaveSub(sub)
		return sub, err
	}

	if !exists {
		sub = Subscription{UserID: userID, CreatedAt: now}
	}
	fromGrace := sub.InGrace(now)
	if fromGrace && sub.TariffID != tariffID { // докупленное живёт на своём тарифе и на другой не переезжает
		sub.ExtraTrafficBytes, sub.ExtraTrafficUntil, sub.ExtraDevices, sub.ExtraDevicesUntil = 0, time.Time{}, 0, time.Time{}
	}
	base := renewBase(&sub, now, days)
	sub.TariffID, sub.PeriodDays, sub.Price, sub.Trial, sub.Imported = tariffID, days, b.period.Price, false, false
	sub.AfterTariffID, sub.AfterDays = 0, 0
	sub.ExpiresAt = base.Add(time.Duration(days) * day)
	sub.Status, sub.UpdatedAt = SubActive, now
	if sub.ID, err = tx.SaveSub(sub); err != nil {
		return Subscription{}, err
	}
	return sub, syncRenewed(tx, sub, fromGrace, now)
}

// needMoney превращает «не хватает денег» в ошибку с недостающей суммой.
func needMoney(tx Tx, userID, price int64, err error) error {
	if !errors.Is(err, ErrNotEnoughMoney) {
		return err
	}
	u, uerr := tx.User(userID)
	if uerr != nil {
		return err
	}
	return &NeedMoney{Missing: price - u.Balance, Price: price, Balance: u.Balance}
}
