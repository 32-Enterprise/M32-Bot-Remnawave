package core

import (
	"errors"
	"strconv"
	"time"
)

// Режимы бонуса за друга (настройка ref.reward). Работает только выбранный: в режиме денег проценты и суммы
// ref.first_percent, ref.first_fixed, ref.each_percent, ref.welcome_bonus с порогом ref.min_paid, в режиме дней
// только ref.days.
const (
	RefRewardMoney = "money"
	RefRewardDays  = "days"
)

// RefReward это режим бонуса за друга: RefRewardDays, если владелец выбрал дни, иначе RefRewardMoney.
// По нему бот и кабинет говорят о деньгах или о днях.
func (c *Core) RefReward() string {
	if c.cfg.String("ref.reward") == RefRewardDays {
		return RefRewardDays
	}
	return RefRewardMoney
}

// RefDays это сколько дней подписки получит пригласивший за первую покупку друга: ref.days в режиме дней,
// в режиме денег 0. По нему подсказка приглашения в боте и Mini App говорит о днях.
func (c *Core) RefDays() int {
	if c.RefReward() != RefRewardDays {
		return 0
	}
	return int(c.cfg.Int("ref.days"))
}

// daysBonus это бонус режима дней за покупку приглашённого: дни пригласившему за первую покупку друга,
// который платил настоящими деньгами. Порог ref.min_paid тут не действует, это денежный ключ. Первая покупка
// отмечается один раз (ref_first_buy), поэтому повторная оплата и вторая покупка дней не дают.
func (c *Core) daysBonus(tx Tx, buyer User, now time.Time) error {
	paid, err := tx.PaidSum(buyer.ID)
	if err != nil || paid <= 0 {
		return err
	}
	first, err := tx.AddNotice(buyer.ID, "ref_first_buy", "1", now)
	if err != nil || !first {
		return err
	}
	return c.refDays(tx, buyer, now)
}

// trialBonus это бонус пригласившему за платный пробный друга. В режиме денег пробный как обычная покупка.
// В режиме дней пробный не первая покупка: дни ждут покупки тарифа, право на них не сгорает. Настоящие деньги
// пробного всё равно учитываются (realPart): после смены режима на деньги они не дадут процента второй раз.
func (c *Core) trialBonus(tx Tx, buyer User, buyID, price int64, now time.Time) error {
	if c.RefReward() != RefRewardDays {
		return c.referralBonus(tx, buyer, RefRefBuy, buyID, price, now)
	}
	if buyer.ReferrerID == 0 || buyer.ReferrerID == buyer.ID || !c.Feature(FeatureReferrals) {
		return nil
	}
	_, err := realPart(tx, buyer.ID, price)
	return err
}

// refDays продлевает подписку пригласившего на ref.days дней за первую покупку приглашённого: живую от даты
// окончания, истёкшую от сегодня, панель узнаёт очередью. Без подписки дней нет. Выдача отмечается ref_days
// с номером приглашённого и днями: по отметкам список «Кто сколько привёл» считает, сколько дней начислено.
func (c *Core) refDays(tx Tx, buyer User, now time.Time) error {
	days := c.RefDays()
	if days <= 0 {
		return nil
	}
	sub, err := tx.SubByUser(buyer.ReferrerID)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	fromGrace := sub.addFreeDays(days, now)
	if _, err := tx.SaveSub(sub); err != nil {
		return err
	}
	if err := syncRenewed(tx, sub, fromGrace, now); err != nil {
		return err
	}
	if _, err := tx.AddNotice(buyer.ReferrerID, "ref_days", itoa(buyer.ID)+":"+strconv.Itoa(days), now); err != nil {
		return err
	}
	return enqueueNotify(tx, NotifyTask{UserID: buyer.ReferrerID, Key: "notify.ref_days",
		Vars: map[string]string{"days": strconv.Itoa(days), "until": sub.ExpiresAt.Format("02.01.2006")}}, now)
}
