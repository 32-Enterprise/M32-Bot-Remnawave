package core

import (
	"errors"
	"time"
)

// coverRest покрывает остаток возврата платежа rest, который не покрыл баланс. Сначала отменяется ждущая смена тарифа
// (closePlan), потом незабранные подарки (closeGifts): это купленное на баланс, что ещё можно отменить с возвратом
// денег. Чего не хватило, срезается днями подписки (cutForRefund).
func (c *Core) coverRest(tx Tx, userID, rest int64, now time.Time) error {
	if rest <= 0 {
		return nil
	}
	sub, err := tx.SubByUser(userID)
	hasSub := err == nil
	if err != nil && !errors.Is(err, ErrNotFound) {
		return err
	}
	if hasSub {
		if rest, err = c.closePlan(tx, &sub, rest, now); err != nil {
			return err
		}
	}
	if rest, err = c.closeGifts(tx, userID, rest, now); err != nil || rest <= 0 || !hasSub {
		return err
	}
	if !sub.cutForRefund(rest, now) {
		return nil
	}
	if _, err := tx.SaveSub(sub); err != nil {
		return err
	}
	return enqueueSync(tx, sub.ID, now)
}

// closePlan отменяет ждущую смену тарифа, оплаченную с баланса, в счёт остатка возврата rest: до начала смену можно
// отменить с возвратом её цены на баланс (CancelPlanOnce), поэтому цена покрывает остаток, а на баланс возвращается
// только то, что сверх него, той же строкой отмены смены. Подаренная смена не деньги абонента, её не трогают.
// Панель про ждущую смену не знает, синхронизация не нужна. Отдаёт, сколько остатка не покрыто.
func (c *Core) closePlan(tx Tx, sub *Subscription, rest int64, now time.Time) (int64, error) {
	if rest <= 0 || sub.NextTariffID == 0 || sub.NextGift || sub.NextPrice <= 0 {
		return rest, nil
	}
	price, buyID := sub.NextPrice, sub.NextBuyID
	sub.clearPlan(now)
	if _, err := tx.SaveSub(*sub); err != nil {
		return rest, err
	}
	task := NotifyTask{UserID: sub.UserID, Key: "notify.plan_closed"}
	if over := price - rest; over > 0 {
		// Ключ повтора тот же, что у отмены смены абонентом: одну оплату возвращают один раз.
		if _, err := credit(tx, now, entry{UserID: sub.UserID, Amount: over, Reason: ReasonRefund, Ref: RefPlanCancel,
			Comment: "смена тарифа отменена возвратом платежа", Key: idKey(buyID)}); err != nil {
			return rest, err
		}
		task = NotifyTask{UserID: sub.UserID, Key: "notify.plan_closed_rest", Vars: map[string]string{"amount": itoa(over)}}
	}
	return rest - price, enqueueNotify(tx, task, now)
}

// closeGifts закрывает незабранные подарки покупателя, начиная с новых, пока не покроет невозвращённый остаток:
// незабранный подарок можно отменить с возвратом цены на баланс (CancelGift), поэтому цена покрывает остаток,
// а на баланс возвращается только то, что сверх него, строкой возврата подарка. Отдаёт, сколько осталось.
func (c *Core) closeGifts(tx Tx, userID, rest int64, now time.Time) (int64, error) {
	if rest <= 0 {
		return rest, nil
	}
	open, err := tx.OpenGifts(userID)
	if err != nil {
		return rest, err
	}
	for _, g := range open {
		if rest <= 0 {
			break
		}
		ok, err := tx.RefundGiftRow(g.ID, now)
		if err != nil {
			return rest, err
		}
		if !ok {
			continue
		}
		task := NotifyTask{UserID: userID, Key: "notify.gift_closed"}
		if over := g.Price - rest; over > 0 {
			if _, err := credit(tx, now, entry{UserID: userID, Amount: over, Reason: ReasonRefund, Ref: RefGiftRefund,
				RefID: g.ID, Comment: "подарок отменён возвратом платежа"}); err != nil {
				return rest, err
			}
			task = NotifyTask{UserID: userID, Key: "notify.gift_closed_rest", Vars: map[string]string{"amount": itoa(over)}}
		}
		rest -= g.Price
		if err := enqueueNotify(tx, task, now); err != nil {
			return rest, err
		}
	}
	return rest, nil
}
