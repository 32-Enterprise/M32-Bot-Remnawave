package core

import (
	"errors"
	"strconv"
	"time"
)

// priceRaised говорит, что выбор подорожал с тех пор, как абонент видел его цену. Молча купить дороже нельзя: выбор
// стирается, деньги остаются на балансе, а абонент получает новую цену и решает сам. У выбора, сделанного до
// обновления, цены нет (0): он покупается по текущей.
func (c *Core) priceRaised(tx Tx, pb PendingBuy, now time.Time) (bool, error) {
	if pb.Price == 0 {
		return false, nil
	}
	price, days := int64(0), pb.Days
	if pb.Trial {
		if offer, on := c.PaidTrial(); on {
			price, days = offer.Price, offer.Days
		}
	} else {
		b, err := planBuy(c, tx, pb.UserID, pb.TariffID, pb.Days, now)
		if err != nil {
			return false, err
		}
		price = b.cost
	}
	if price <= pb.Price {
		return false, nil
	}
	if err := tx.DeletePendingBuy(pb.UserID); err != nil {
		return false, err
	}
	return true, enqueueNotify(tx, NotifyTask{UserID: pb.UserID, Key: "notify.price_changed",
		Vars: map[string]string{"days": strconv.Itoa(days), "amount": itoa(price), "was": itoa(pb.Price)}}, now)
}

// agreePrice записывает в выбор сумму автоплатежа, на которую абонент согласился при оплате: продление стоит столько
// же, сколько покупка (renewPrice), и эту цену он видел последней. У платного пробного это цена тарифа после него,
// цену самого пробного она не меняет.
func agreePrice(tx Tx, o ConsentOffer) error {
	pb, err := tx.PendingBuy(o.UserID)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	if err != nil || o.Trial || pb.Trial || pb.TariffID != o.TariffID || pb.Days != o.Days {
		return err
	}
	pb.Price = o.Amount
	return tx.SetPendingBuy(pb)
}
