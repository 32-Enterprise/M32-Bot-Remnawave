package store

import (
	"strconv"

	"github.com/32-Enterprise/worker/core"
)

// refBackOf это снятое с бонусов за друзей абонента user (выражение SQL): доли бонусов за платежи друзей,
// которые потом вернули.
func refBackOf(user string) string {
	return `(SELECT COALESCE(SUM(b.bonus), 0) FROM ref_bonus_pays b JOIN ledger l ON l.id = b.ledger_id
		JOIN payments p ON p.id = b.payment_id WHERE l.user_id = ` + user + ` AND p.status = 'refunded')`
}

// refEarnedOf это заработанное на друзьях абонентом user (выражение SQL) по правилу core.RefEarnTypes: бонусы
// за покупки и подарки друзей без снятого за возвращённые платежи. Одно правило для «Друзей», «Кто сколько привёл»
// и вывода.
func refEarnedOf(user string) string {
	return `((SELECT COALESCE(SUM(amount), 0) FROM ledger WHERE user_id = ` + user + ` AND ` + refEarnedSQL + `) - ` +
		refBackOf(user) + `)`
}

// refNetSQL это бонус строки истории l без долей за возвращённые платежи друзей.
const refNetSQL = `l.amount - COALESCE((SELECT SUM(b.bonus) FROM ref_bonus_pays b JOIN payments p ON p.id = b.payment_id
	WHERE b.ledger_id = l.id AND p.status = 'refunded'), 0)`

func (t *coreTx) PaidPayments(userID int64) ([]core.Payment, error) {
	rows, err := t.q.QueryContext(t.ctx,
		"SELECT "+payCols+" FROM payments WHERE user_id = ? AND status = 'paid' ORDER BY paid_at, id", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []core.Payment
	for rows.Next() {
		p, err := scanPayment(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (t *coreTx) AddRefShare(s core.RefShare) error {
	_, err := t.q.ExecContext(t.ctx, "INSERT INTO ref_bonus_pays (ledger_id, payment_id, bonus) VALUES (?, ?, ?)",
		s.LedgerID, s.PaymentID, s.Bonus)
	return mapErr(err)
}

func (t *coreTx) RefShares(paymentID int64) ([]core.RefShareOf, error) {
	rows, err := t.q.QueryContext(t.ctx, `SELECT b.ledger_id, b.payment_id, b.bonus, l.user_id
		FROM ref_bonus_pays b JOIN ledger l ON l.id = b.ledger_id WHERE b.payment_id = ? ORDER BY b.ledger_id`, paymentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []core.RefShareOf
	for rows.Next() {
		var s core.RefShareOf
		if err := rows.Scan(&s.LedgerID, &s.PaymentID, &s.Bonus, &s.UserID); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (t *coreTx) RefBonusUnsplit(buyerID int64) (bool, error) {
	var yes bool
	err := t.q.QueryRowContext(t.ctx, `SELECT EXISTS (SELECT 1 FROM ledger l
		WHERE (l.ref_type = 'ref_buy' AND l.ref_id IN (SELECT id FROM ledger WHERE user_id = ?1)
			OR l.ref_type = 'ref_gift' AND l.ref_id IN (SELECT id FROM gifts WHERE buyer_id = ?1))
		AND NOT EXISTS (SELECT 1 FROM ref_bonus_pays b WHERE b.ledger_id = l.id))`, buyerID).Scan(&yes)
	return yes, err
}

func (t *coreTx) AmountByRef(kind core.RefType, refID int64) (int64, error) {
	var sum int64
	err := t.q.QueryRowContext(t.ctx, "SELECT COALESCE(SUM(amount), 0) FROM ledger WHERE ref_type = ? AND ref_id = ?",
		string(kind), refID).Scan(&sum)
	return sum, err
}

func (t *coreTx) DropNotice(userID int64, kind, ref string) (bool, error) {
	res, err := t.q.ExecContext(t.ctx, "DELETE FROM notices WHERE user_id = ? AND kind = ? AND ref = ?", userID, kind, ref)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

// refDaysOf это отметки ref_days пригласившего ?1 за приглашённого с префиксом ?2 («номер:»).
const refDaysOf = "FROM notices WHERE user_id = ?1 AND kind = 'ref_days' AND substr(ref, 1, length(?2)) = ?2"

func (t *coreTx) DropRefDays(referrerID, buyerID int64) (int, error) {
	prefix := strconv.FormatInt(buyerID, 10) + ":"
	var days int
	err := t.q.QueryRowContext(t.ctx,
		"SELECT COALESCE(SUM(CAST(substr(ref, length(?2) + 1) AS INTEGER)), 0) "+refDaysOf, referrerID, prefix).Scan(&days)
	if err != nil {
		return 0, err
	}
	_, err = t.q.ExecContext(t.ctx, "DELETE "+refDaysOf, referrerID, prefix)
	return days, err
}
