package core

import (
	"errors"
	"time"
)

// takeWelcome снимает с приглашённого приветственный бонус, когда после возврата платежа его оплаты стали ниже
// порога (paidEnough): бонус давался за эти деньги. Снимается строкой «возврат», сколько есть на балансе, и раньше
// денег самого платежа. Снятие одно на абонента, как и начисление, поэтому новая оплата бонус второй раз не даёт.
func (c *Core) takeWelcome(tx Tx, userID int64, now time.Time) error {
	bonus, err := tx.AmountByRef(RefRefWelcome, userID)
	if err != nil || bonus <= 0 {
		return err
	}
	if ok, err := c.paidEnough(tx, userID); err != nil || ok {
		return err
	}
	u, err := tx.User(userID)
	if err != nil {
		return err
	}
	take := min(u.Balance, bonus)
	if take <= 0 {
		return nil
	}
	_, err = debit(tx, now, entry{UserID: userID, Amount: take, Reason: ReasonRefund, Ref: RefRefWelcomeBack, RefID: userID})
	if errors.Is(err, ErrDuplicate) {
		return nil
	}
	return err
}

// resetFirstBuy снова делает следующую покупку приглашённого первой, когда после возврата платежа в его покупках
// не осталось настоящих денег: покупки за деньги как будто не было. Бонус за первую покупку тогда придёт и при
// ref.each_percent = 0, а дни за друга снимаются с пригласившего (takeRefDays).
func (c *Core) resetFirstBuy(tx Tx, buyerID int64, now time.Time) error {
	used, err := tx.RefRealUsed(buyerID)
	if err != nil || used > 0 {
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
