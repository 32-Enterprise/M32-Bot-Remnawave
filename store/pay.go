package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// payStatus читает статус платежа. «На проверке» (core.PayReview) в базе это failed с отметкой review: набор значений
// status закреплён проверкой столбца, а пересобирать таблицу платежей ради него незачем. У остальных review = 0.
const payStatus = `CASE WHEN review = 1 THEN 'review' ELSE status END`

// payStatusRow это статус платежа в столбцах базы: status и review.
func payStatusRow(s core.PayStatus) (string, bool) {
	if s == core.PayReview {
		return string(core.PayFailed), true
	}
	return string(s), false
}

const payCols = `id, user_id, gateway, amount, ext_amount, ext_currency, recurring, ` + payStatus + `, external_id, created_at, paid_at, source, refunded_at,
	part_refunded, part_refunded_ext, part_refunded_at`

func scanPayment(r scanner) (core.Payment, error) {
	var p core.Payment
	var status string
	var ext sql.NullString
	var created int64
	var paid, refunded, partAt sql.NullInt64
	err := r.Scan(&p.ID, &p.UserID, &p.Gateway, &p.Amount, &p.ExtAmount, &p.ExtCurrency, &p.Recurring, &status, &ext, &created, &paid, &p.Source, &refunded,
		&p.PartRefunded, &p.PartRefundedExt, &partAt)
	if err != nil {
		return p, err
	}
	p.Status = core.PayStatus(status)
	p.ExternalID = ext.String
	p.CreatedAt = time.Unix(created, 0).UTC()
	if paid.Valid {
		p.PaidAt = time.Unix(paid.Int64, 0).UTC()
	}
	p.RefundedAt, p.PartRefundedAt = unix(refunded), unix(partAt)
	return p, nil
}

// nullText превращает пустую строку в NULL: уникальный ключ (касса, номер) не мешает платежам без номера.
func nullText(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func (s *CoreStore) PendingPayments(ctx context.Context, before time.Time) ([]core.Payment, error) {
	rows, err := s.db.R.QueryContext(ctx,
		"SELECT "+payCols+" FROM payments WHERE status = 'pending' AND created_at < ? ORDER BY id", before.Unix())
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

func (t *coreTx) CreatePayment(p core.Payment) (int64, error) {
	// Номер выше и наибольшего из платежей, и границы, которую поднимает восстановление из бэкапа: номера, которые
	// уже знают кассы, новым платежам не выдаются.
	res, err := t.q.ExecContext(t.ctx,
		`INSERT INTO payments (id, user_id, gateway, amount, ext_amount, ext_currency, recurring, status, external_id, created_at, source)
		 VALUES (MAX((SELECT COALESCE(MAX(id), 0) FROM payments), (SELECT COALESCE(MAX(floor), 0) FROM payment_id_floor)) + 1,
		         ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.UserID, p.Gateway, p.Amount, p.ExtAmount, p.ExtCurrency, p.Recurring, string(p.Status), nullText(p.ExternalID), p.CreatedAt.Unix(), p.Source)
	if err != nil {
		return 0, mapErr(err)
	}
	return res.LastInsertId()
}

func (t *coreTx) PaidSum(userID int64) (int64, error) {
	var sum int64
	err := t.q.QueryRowContext(t.ctx,
		"SELECT COALESCE(SUM(amount), 0) FROM payments WHERE user_id = ? AND status = 'paid'", userID).Scan(&sum)
	return sum, err
}

func (t *coreTx) RefRealUsed(userID int64) (int64, error) {
	var used int64
	err := t.q.QueryRowContext(t.ctx, "SELECT ref_real_used FROM users WHERE id = ?", userID).Scan(&used)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, core.ErrNotFound
	}
	return used, err
}

func (t *coreTx) AddRefRealUsed(userID, amount int64) error {
	_, err := t.q.ExecContext(t.ctx, "UPDATE users SET ref_real_used = ref_real_used + ? WHERE id = ?", amount, userID)
	return err
}

func (t *coreTx) Payment(id int64) (core.Payment, error) {
	p, err := scanPayment(t.q.QueryRowContext(t.ctx, "SELECT "+payCols+" FROM payments WHERE id = ?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return p, core.ErrNotFound
	}
	return p, err
}

func (t *coreTx) PaymentByExt(gateway, externalID string) (core.Payment, error) {
	p, err := scanPayment(t.q.QueryRowContext(t.ctx,
		"SELECT "+payCols+" FROM payments WHERE gateway = ? AND external_id = ?", gateway, externalID))
	if errors.Is(err, sql.ErrNoRows) {
		return p, core.ErrNotFound
	}
	return p, err
}

func (t *coreTx) SetPaymentExt(id int64, externalID string, extAmount int64, extCurrency string) error {
	_, err := t.q.ExecContext(t.ctx,
		"UPDATE payments SET external_id = ?, ext_amount = ?, ext_currency = ? WHERE id = ?",
		nullText(externalID), extAmount, extCurrency, id)
	return mapErr(err)
}

// MarkReview ставит на проверку только неоплаченный платёж, повтор затронет 0 строк.
func (t *coreTx) MarkReview(id int64) (bool, error) {
	res, err := t.q.ExecContext(t.ctx,
		"UPDATE payments SET status = 'failed', review = 1 WHERE id = ? AND status IN ('pending', 'expired', 'failed') AND review = 0", id)
	return changed(res, err)
}

// MarkPaid это условное обновление в «оплачен». Поздняя оплата истёкшего платежа и верная сумма после
// проверки тоже зачисляются, а второй вызов и возвращённый платёж затронут 0 строк.
func (t *coreTx) MarkPaid(id int64, externalID string, at time.Time) (bool, error) {
	res, err := t.q.ExecContext(t.ctx,
		`UPDATE payments SET status = 'paid', review = 0, paid_at = ?, external_id = COALESCE(?, external_id)
		 WHERE id = ? AND status IN ('pending', 'expired', 'failed')`, at.Unix(), nullText(externalID), id)
	if err != nil {
		return false, mapErr(err)
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// MarkPartRefund записывает сумму частичных возвратов, только если она больше записанной: повтор уведомления
// и накопленная сумма не по порядку затронут 0 строк. Возвращённый целиком платёж не меняется.
func (t *coreTx) MarkPartRefund(id, back, backExt int64, at time.Time) (bool, error) {
	res, err := t.q.ExecContext(t.ctx,
		`UPDATE payments SET part_refunded = ?, part_refunded_ext = ?, part_refunded_at = ?
		 WHERE id = ? AND part_refunded_ext < ? AND status <> 'refunded'`, back, backExt, at.Unix(), id, backExt)
	return changed(res, err)
}

func (t *coreTx) SetPaymentStatus(id int64, from, to core.PayStatus) (bool, error) {
	toStatus, toReview := payStatusRow(to)
	fromStatus, fromReview := payStatusRow(from)
	res, err := t.q.ExecContext(t.ctx, "UPDATE payments SET status = ?, review = ? WHERE id = ? AND status = ? AND review = ?",
		toStatus, toReview, id, fromStatus, fromReview)
	return changed(res, err)
}

// MarkRefunded переводит оплаченный платёж в «возвращён» и запоминает когда: по этому дню сводка вычитает возврат.
func (t *coreTx) MarkRefunded(id int64, at time.Time) (bool, error) {
	res, err := t.q.ExecContext(t.ctx,
		"UPDATE payments SET status = 'refunded', refunded_at = ? WHERE id = ? AND status = 'paid'", at.Unix(), id)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}
