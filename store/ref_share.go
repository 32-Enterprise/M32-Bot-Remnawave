package store

import (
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
