package core

import "time"

// RefShare это доля бонуса за друга, пришедшая с одного оплаченного платежа друга: деньги этого платежа пошли
// в покупку, за которую начислен бонус. Возврат платежа снимает с пригласившего все доли за него.
type RefShare struct {
	LedgerID  int64 // строка бонуса пригласившему, по ней видно, кому начислено
	PaymentID int64 // платёж друга
	Bonus     int64 // доля бонуса, копейки
}

// RefShareTx это доли бонусов за друга по платежам внутри транзакции.
type RefShareTx interface {
	// PaidPayments отдаёт оплаченные платежи абонента в порядке оплаты: по времени оплаты, затем по номеру.
	PaidPayments(userID int64) ([]Payment, error)
	// AddRefShare записывает долю бонуса за платёж. Доля больше нуля, строка бонуса и платёж есть.
	AddRefShare(s RefShare) error
	// RefShares отдаёт доли бонусов за платёж с пригласившим (UserID строки бонуса).
	RefShares(paymentID int64) ([]RefShareOf, error)
	// RefBonusUnsplit говорит, что пригласившему уже начислен бонус за покупку или подарок абонента buyerID без долей
	// по платежам: его начислила версия, которая долей ещё не писала.
	RefBonusUnsplit(buyerID int64) (bool, error)
	// AmountByRef отдаёт сумму строки истории вида t с номером события refID. Нет такой строки: 0.
	AmountByRef(t RefType, refID int64) (int64, error)
	// DropNotice стирает отметку. false: её не было.
	DropNotice(userID int64, kind, ref string) (bool, error)
	// DropRefDays стирает отметки ref_days пригласившего за приглашённого buyerID («номер приглашённого:дни»)
	// и отдаёт, сколько дней в них было.
	DropRefDays(referrerID, buyerID int64) (int, error)
}

// RefShareOf это доля бонуса за платёж вместе с тем, кому начислен бонус.
type RefShareOf struct {
	RefShare
	UserID int64
}

// realMoney это настоящие деньги покупки: сколько их (part), из каких оплаченных платежей они взяты (slices) и последний
// оплаченный платёж покупателя (last, 0 если оплат нет).
type realMoney struct {
	part   int64
	slices []paySlice
	last   int64
}

// paySlice это сколько настоящих денег покупки взято из одного оплаченного платежа.
type paySlice struct {
	paymentID, amount int64
}

// paidSlices делит отрезок [from, from+n) настоящих денег абонента по его оплаченным платежам в порядке оплаты:
// деньги платежей идут в покупки по очереди, первым самый ранний. Возврат платежа по той же очереди узнаёт,
// сколько его денег уже ушло в покупки.
func paidSlices(pays []Payment, from, n int64) []paySlice {
	var out []paySlice
	var start int64
	for _, p := range pays {
		lo, hi := max(start, from), min(start+p.Amount, from+n)
		if hi > lo {
			out = append(out, paySlice{p.ID, hi - lo})
		}
		start += p.Amount
	}
	return out
}

// spentOf это сколько денег платежа id ушло в покупки, если всего ушло used.
func spentOf(pays []Payment, used, id int64) int64 {
	for _, s := range paidSlices(pays, 0, used) {
		if s.paymentID == id {
			return s.amount
		}
	}
	return 0
}

// refSpent это сколько денег платежа p ушло в покупки по очереди оплат, пока он ещё оплачен.
func refSpent(tx Tx, p Payment) (int64, error) {
	pays, err := tx.PaidPayments(p.UserID)
	if err != nil {
		return 0, err
	}
	used, err := tx.RefRealUsed(p.UserID)
	if err != nil {
		return 0, err
	}
	return spentOf(pays, used, p.ID), nil
}

// addRefShares делит бонус строки l по платежам пропорционально взятым из них деньгам, остаток от деления у последней
// доли. Бонус без настоящих денег покупки (фиксированный за первую покупку на деньги админа) целиком приходится
// на последний оплаченный платёж: без его денег друг не прошёл бы порог.
func addRefShares(tx Tx, l LedgerEntry, m realMoney) error {
	slices, part := m.slices, m.part
	if len(slices) == 0 {
		if m.last == 0 {
			return nil
		}
		slices, part = []paySlice{{m.last, 1}}, 1
	}
	rest := l.Amount
	for i, s := range slices {
		share := l.Amount * s.amount / part
		if i == len(slices)-1 {
			share = rest
		}
		rest -= share
		if share <= 0 {
			continue
		}
		if err := tx.AddRefShare(RefShare{LedgerID: l.ID, PaymentID: s.paymentID, Bonus: share}); err != nil {
			return err
		}
	}
	return nil
}

// unwindRef отменяет рефералку возвращённого платежа p: деньги платежа, ушедшие в покупки (spent), больше
// не считаются потраченными настоящими деньгами, бонусы пригласившему за этот платёж снимаются (takeRefBonus),
// приглашённый ниже порога теряет приветственный бонус (takeWelcome). Если в покупках друга не осталось настоящих
// денег, следующая его покупка снова первая, а дни за друга снимаются (resetFirstBuy).
func (c *Core) unwindRef(tx Tx, p Payment, spent int64, now time.Time) error {
	if spent > 0 {
		if err := tx.AddRefRealUsed(p.UserID, -spent); err != nil {
			return err
		}
	}
	shares, err := tx.RefShares(p.ID)
	if err != nil {
		return err
	}
	if len(shares) > 0 {
		if err := c.takeRefBonus(tx, p, shares, now); err != nil {
			return err
		}
	}
	if err := c.takeWelcome(tx, p.UserID, now); err != nil {
		return err
	}
	if spent == 0 && len(shares) == 0 {
		return nil
	}
	return c.resetFirstBuy(tx, p.UserID, now)
}

// takeRefBonus снимает с пригласившего бонусы за возвращённый платёж друга одной строкой истории «бонус за друга снят»
// (номер события это платёж). Деньги, замороженные в открытой заявке на вывод, снимаются тоже: заявка отклоняется
// сама (takeBack). Баланс не уходит ниже нуля: чего не хватило, уже потрачено или выведено, и на эту недостачу
// меньше «заработано на друзьях» (доли возвращённых платежей вычитаются из заработанного), поэтому «можно вывести»
// не вырастет, пока она не покрыта новыми бонусами.
func (c *Core) takeRefBonus(tx Tx, p Payment, shares []RefShareOf, now time.Time) error {
	// У друга один пригласивший, поэтому все доли за платёж у одного абонента. Если бы их было больше, остальным
	// снятое пошло бы недостачей: строка снятия за платёж одна.
	who, sum := shares[0].UserID, int64(0)
	for _, s := range shares {
		if s.UserID == who {
			sum += s.Bonus
		}
	}
	_, err := c.takeBack(tx, entry{UserID: who, Reason: ReasonRefBack, Ref: RefRefBack, RefID: p.ID}, sum, reasonFriendRefund, now)
	return err
}
