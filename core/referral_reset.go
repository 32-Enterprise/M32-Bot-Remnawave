package core

import (
	"errors"
	"time"
)

// takeWelcome снимает с приглашённого приветственный бонус, когда после возврата платежа его оплаты стали ниже
// порога (paidEnough): бонус давался за эти деньги. Снимается строкой «возврат», сколько есть на балансе вместе
// с замороженным в открытой заявке на вывод (takeBack), и раньше денег самого платежа. Снятие одно на абонента,
// как и начисление, поэтому новая оплата бонус второй раз не даёт, а следующий возврат его не ищет.
func (c *Core) takeWelcome(tx Tx, userID int64, now time.Time) error {
	bonus, err := tx.AmountByRef(RefRefWelcome, userID)
	if err != nil || bonus <= 0 {
		return err
	}
	if taken, err := tx.AmountByRef(RefRefWelcomeBack, userID); err != nil || taken != 0 {
		return err
	}
	if ok, err := c.paidEnough(tx, userID, 0); err != nil || ok {
		return err
	}
	_, err = c.takeBack(tx, entry{UserID: userID, Reason: ReasonRefund, Ref: RefRefWelcomeBack, RefID: userID}, bonus, reasonOwnRefund, now)
	return err
}

// resetFirstBuy снова делает следующую покупку приглашённого первой, когда после возврата платежа в его покупках
// не осталось настоящих денег: покупки за деньги как будто не было. Бонус за первую покупку тогда придёт и при
// ref.each_percent = 0, а дни за друга снимаются с пригласившего (takeRefDays). Бонус, начисленный до появления долей
// по платежам, с платежом не связан и при возврате не снимается: он остаётся у пригласившего, и второго бонуса
// за первую покупку этого друга нет.
func (c *Core) resetFirstBuy(tx Tx, buyerID int64, now time.Time) error {
	used, err := tx.RefRealUsed(buyerID)
	if err != nil || used > 0 {
		return err
	}
	if kept, err := tx.RefBonusUnsplit(buyerID); err != nil || kept {
		return err
	}
	dropped, err := tx.DropNotice(buyerID, "ref_first_buy", "1")
	if err != nil || !dropped {
		return err
	}
	u, err := tx.User(buyerID)
	if err != nil || u.ReferrerID == 0 {
		return err
	}
	return c.takeRefDays(tx, u, now)
}

// takeRefDays снимает с пригласившего дни подписки за первую покупку приглашённого buyer: срок идущей подписки
// короче, но не раньше этого момента, панель узнаёт очередью. Подписка кончилась: дни уже прошли, снимать нечего.
// Отметки дней стираются всегда, «Друзья» и «Кто сколько привёл» их больше не считают. Пригласившему не пишем,
// снятие видно по сроку (решение владельца).
func (c *Core) takeRefDays(tx Tx, buyer User, now time.Time) error {
	days, err := tx.DropRefDays(buyer.ReferrerID, buyer.ID)
	if err != nil || days <= 0 {
		return err
	}
	sub, err := tx.SubByUser(buyer.ReferrerID)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if !sub.cutFreeDays(days, now) {
		return nil
	}
	if _, err := tx.SaveSub(sub); err != nil {
		return err
	}
	return enqueueSync(tx, sub.ID, now)
}
