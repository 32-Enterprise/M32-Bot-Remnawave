package core

import (
	"errors"
	"time"
)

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
	b.live = b.exists && b.sub.running(now)
	// Скрытый тариф продлевает только тот, у кого он уже есть.
	if !b.tariff.Active && !(b.exists && b.sub.ownTariff(tariffID)) {
		return b, ErrTariffHidden
	}
	// Ждущая смена одна: пока она не включилась или не отменена, ничего больше не покупается.
	if b.exists && b.sub.NextTariffID != 0 {
		return b, planQueued(tx, b.sub)
	}
	b.queue = b.exists && b.sub.switchWaits(tariffID, now)
	b.cost = b.period.Price
	// Докупленные устройства своего тарифа продлеваются за деньги вместе со сроком, пока период продолжается
	// (renewDevices): у закончившегося периода продление новое, без докупленного. У тарифа без лимита устройств
	// за них не платят.
	if b.exists {
		b.cost += renewDevicesCost(c, b.sub, b.tariff, days, now)
	}
	return b, nil
}

// planQueued это отказ, пока ждёт смена тарифа. Подаренную смену отменить нельзя, поэтому отказ называет её тариф
// и день начала (GiftPlanWait): продлить или сменить тариф можно после этого.
func planQueued(tx Tx, s Subscription) error {
	if !s.NextGift {
		return ErrPlanQueued
	}
	t, err := tx.Tariff(s.NextTariffID)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return err
	}
	return &GiftPlanWait{Tariff: t.Name, From: s.ExpiresAt}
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
// за ждущую смену, у подарка его нет. Тариф на месте пробного начинается с чистого счётчика трафика в панели.
func (c *Core) applyBuy(tx Tx, b buyPlan, days int, buyID int64, now time.Time) (Subscription, error) {
	sub, exists, tariffID, userID := b.sub, b.exists, b.tariff.ID, b.buyer.ID
	var err error
	if b.queue {
		// Текущий тариф доживает срок, новый ждёт. Панель не меняется до дня смены.
		price := b.cost
		if b.gift {
			// Подарок: цена подарка запоминается для подписки, но это не деньги к возврату, поэтому смену отменить нельзя.
			price = b.period.Price
		}
		sub.queuePlan(tariffID, days, price, buyID, b.gift, now)
		_, err := tx.SaveSub(sub)
		return sub, err
	}

	if !exists {
		sub = Subscription{UserID: userID, CreatedAt: now}
	}
	trial := sub.Trial
	var fromGrace bool
	if b.gift {
		fromGrace = sub.addGiftDays(tariffID, days, b.period.Price, now)
	} else {
		// Цена подписки это списанное за срок вместе с продлёнными устройствами: по ней возврат платежа срезает
		// ровно купленные дни (cutForRefund).
		fromGrace = sub.addPaidDays(tariffID, days, b.cost, now)
	}
	if sub.ID, err = tx.SaveSub(sub); err != nil {
		return Subscription{}, err
	}
	if trial {
		return sub, enqueueSyncAfterTrial(tx, sub.ID, now)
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
