package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// refEarnedSQL это условие строк истории денег, заработанных на друзьях, по правилу ядра core.RefEarnTypes.
// Виды это константы ядра, поэтому их можно вставить в запрос строкой.
var refEarnedSQL = func() string {
	q := make([]string, len(core.RefEarnTypes))
	for i, t := range core.RefEarnTypes {
		q[i] = "'" + string(t) + "'"
	}
	return "ref_type IN (" + strings.Join(q, ", ") + ")"
}()

// refMoneySQL считает баланс, заработанное на друзьях, выплаченное и замороженное в открытой заявке.
var refMoneySQL = `
	SELECT u.balance,
		(SELECT COALESCE(SUM(amount), 0) FROM ledger WHERE user_id = u.id AND ` + refEarnedSQL + `),
		(SELECT COALESCE(SUM(amount), 0) FROM withdrawals WHERE user_id = u.id AND status = 'paid'),
		(SELECT COALESCE(SUM(amount), 0) FROM withdrawals WHERE user_id = u.id AND status = 'open')
	FROM users u WHERE u.id = ?`

func refMoney(ctx context.Context, q querier, userID int64) (core.RefMoney, error) {
	var m core.RefMoney
	err := q.QueryRowContext(ctx, refMoneySQL, userID).Scan(&m.Balance, &m.Earned, &m.Paid, &m.Pending)
	if errors.Is(err, sql.ErrNoRows) {
		return m, core.ErrNotFound
	}
	return m, err
}

func (s *CoreStore) RefMoney(ctx context.Context, userID int64) (core.RefMoney, error) {
	return refMoney(ctx, s.db.R, userID)
}

func (t *coreTx) RefMoney(userID int64) (core.RefMoney, error) { return refMoney(t.ctx, t.q, userID) }

const withdrawCols = `id, user_id, amount, details, status, reason, admin_tg_id, created_at, decided_at`

func scanWithdrawal(r scanner) (core.Withdrawal, error) {
	var w core.Withdrawal
	var status string
	var created int64
	var decided sql.NullInt64
	if err := r.Scan(&w.ID, &w.UserID, &w.Amount, &w.Details, &status, &w.Reason, &w.AdminTg, &created, &decided); err != nil {
		return w, err
	}
	w.Status, w.CreatedAt, w.DecidedAt = core.WithdrawStatus(status), time.Unix(created, 0).UTC(), unix(decided)
	return w, nil
}

func (t *coreTx) withdrawal(where string, arg any) (core.Withdrawal, error) {
	w, err := scanWithdrawal(t.q.QueryRowContext(t.ctx, "SELECT "+withdrawCols+" FROM withdrawals WHERE "+where, arg))
	if errors.Is(err, sql.ErrNoRows) {
		return w, core.ErrNotFound
	}
	return w, err
}

func (t *coreTx) CreateWithdrawal(w core.Withdrawal) (int64, error) {
	res, err := t.q.ExecContext(t.ctx, "INSERT INTO withdrawals (user_id, amount, details, created_at) VALUES (?, ?, ?, ?)",
		w.UserID, w.Amount, w.Details, w.CreatedAt.Unix())
	if err != nil {
		return 0, mapErr(err)
	}
	return res.LastInsertId()
}

func (t *coreTx) Withdrawal(id int64) (core.Withdrawal, error) { return t.withdrawal("id = ?", id) }

func (t *coreTx) OpenWithdrawal(userID int64) (core.Withdrawal, error) {
	return t.withdrawal("user_id = ? AND status = 'open'", userID)
}

func (t *coreTx) CloseWithdrawal(w core.Withdrawal) (bool, error) {
	res, err := t.q.ExecContext(t.ctx,
		"UPDATE withdrawals SET status = ?, reason = ?, admin_tg_id = ?, decided_at = ? WHERE id = ? AND status = 'open'",
		string(w.Status), w.Reason, w.AdminTg, w.DecidedAt.Unix(), w.ID)
	if err != nil {
		return false, mapErr(err)
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

func (s *CoreStore) UserWithdrawals(ctx context.Context, userID int64, limit int) ([]core.Withdrawal, error) {
	rows, err := s.db.R.QueryContext(ctx, "SELECT "+withdrawCols+" FROM withdrawals WHERE user_id = ? ORDER BY id DESC LIMIT ?",
		userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []core.Withdrawal
	for rows.Next() {
		w, err := scanWithdrawal(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}
