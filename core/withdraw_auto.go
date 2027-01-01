package core

import (
	"errors"
	"time"
)

// Ключи текстов с причиной, по которой возврат платежа сам отклоняет заявку на вывод.
const (
	reasonFriendRefund = "ref.withdraw_reason_friend_refund" // друг вернул платёж, бонус за него снят
	reasonOwnRefund    = "ref.withdraw_reason_refund"        // абонент вернул свой платёж
)

// takeBack снимает с баланса абонента до want копеек строкой e (сумму ставит сама) и отдаёт, сколько снято: баланс
// не уходит ниже нуля, чего не хватило, уже потрачено или выведено. Если не хватает, а у абонента открыта заявка
// на вывод, заявка сначала отклоняется сама с причиной по ключу reason (rejectOpen) и её деньги снимаются вместе
// с остальным: иначе абонент отменил бы заявку и потратил то, что положено снять. Так же отклоняется заявка, которую
// больше не покрывает заработанное (uncovered): баланса хватает, но снятие ушло бы из удержанного или своих денег
// абонента, а заявка вывела бы снятый бонус.
func (c *Core) takeBack(tx Tx, e entry, want int64, reason string, now time.Time) (int64, error) {
	u, err := tx.User(e.UserID)
	if err != nil {
		return 0, err
	}
	reject := u.Balance < want
	if !reject {
		if reject, err = c.uncovered(tx, u.ID, now); err != nil {
			return 0, err
		}
	}
	if reject {
		if u, err = c.rejectOpen(tx, u, reason, now); err != nil {
			return 0, err
		}
	}
	e.Amount = min(u.Balance, want)
	if e.Amount <= 0 {
		return 0, nil
	}
	if _, err := debit(tx, now, e); err != nil {
		return 0, err
	}
	return e.Amount, nil
}

// uncovered говорит, что открытую заявку абонента больше не покрывает заработанное на друзьях без выплаченного
// и удержанного: возврат платежа друга снял бонус, на котором она стояла. Заявка проходила только в пределах
// доступного (RefMoney.Available), и после неё удержанное оставалось на балансе. Выплатить такую заявку значило бы
// вывести удержанный бонус, который ещё могут вернуть, или свои деньги абонента. Открытой заявки нет: false.
func (c *Core) uncovered(tx Tx, userID int64, now time.Time) (bool, error) {
	m, err := c.refMoneyTx(tx, userID, now)
	if err != nil {
		return false, err
	}
	return m.Pending > 0 && m.Earned-m.Paid-m.Pending < m.Held, nil
}

// rejectOpen отклоняет открытую заявку абонента u без админа (AdminTg 0) с причиной по ключу reason на языке
// абонента: деньги заявки возвращаются на баланс, абонент получает то же уведомление, что при отказе админа.
// Журнал действий пишет только действия админов, поэтому админы узнают об отказе событием в теме платежей.
// Отдаёт абонента с новым балансом; открытой заявки нет: его же.
func (c *Core) rejectOpen(tx Tx, u User, reason string, now time.Time) (User, error) {
	w, err := tx.OpenWithdrawal(u.ID)
	if errors.Is(err, ErrNotFound) {
		return u, nil
	}
	if err != nil {
		return u, err
	}
	w.Status, w.Reason, w.AdminTg, w.DecidedAt = WithdrawRejected, c.reasonText(reason, u.Lang), 0, now
	if err := settleWithdrawal(tx, w, now); err != nil {
		return u, err
	}
	vars := withdrawVars(u, w)
	vars["reason"] = w.Reason
	if err := enqueueAdmin(tx, AdminTask{Topic: TopicPayments, Key: "admin.withdraw_auto_rejected", Vars: vars}, now); err != nil {
		return u, err
	}
	return tx.User(u.ID)
}

// reasonText это текст причины по ключу на языке lang. Без редактора текстов (только в тестах) причиной остаётся
// сам ключ: заявка не остаётся без причины.
func (c *Core) reasonText(key, lang string) string {
	if c.texts != nil {
		if s := c.texts.Raw(key, lang); s != "" {
			return s
		}
	}
	return key
}
