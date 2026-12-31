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

// refHeldSQL это удержанные бонусы абонента ?1: заработанное на друзьях строками позже границы ?2 без снятых долей.
var refHeldSQL = `WITH held AS (
		SELECT l.id, l.created_at AS at, ` + refNetSQL + ` AS net
		FROM ledger l WHERE l.user_id = ?1 AND ` + refEarnedSQL + ` AND l.created_at > ?2)`

// refMoneySQL считает баланс, заработанное на друзьях, выплаченное, замороженное в открытой заявке и удержанное.
var refMoneySQL = refHeldSQL + `
	SELECT u.balance, ` + refEarnedOf("u.id") + `,
		(SELECT COALESCE(SUM(amount), 0) FROM withdrawals WHERE user_id = u.id AND status = 'paid'),
		(SELECT COALESCE(SUM(amount), 0) FROM withdrawals WHERE user_id = u.id AND status = 'open'),
		(SELECT COALESCE(SUM(net), 0) FROM held WHERE net > 0)
	FROM users u WHERE u.id = ?1`

// refHoldsSQL отдаёт удержанные бонусы по одному, ранние первыми.
var refHoldsSQL = refHeldSQL + ` SELECT at, net FROM held WHERE net > 0 ORDER BY at, id`

func refMoney(ctx context.Context, q querier, userID int64, heldAfter time.Time) (core.RefMoney, error) {
	var m core.RefMoney
	err := q.QueryRowContext(ctx, refMoneySQL, userID, heldAfter.Unix()).
		Scan(&m.Balance, &m.Earned, &m.Paid, &m.Pending, &m.Held)
	if errors.Is(err, sql.ErrNoRows) {
		return m, core.ErrNotFound
	}
	if err != nil {
		return m, err
	}
	rows, err := q.QueryContext(ctx, refHoldsSQL, userID, heldAfter.Unix())
	if err != nil {
		return m, err
	}
	defer rows.Close()
	for rows.Next() {
		var at int64
		var h core.RefHold
		if err := rows.Scan(&at, &h.Amount); err != nil {
			return m, err
		}
		h.At = time.Unix(at, 0).UTC()
		m.Holds = append(m.Holds, h)
	}
	return m, rows.Err()
}

func (s *CoreStore) RefMoney(ctx context.Context, userID int64, heldAfter time.Time) (core.RefMoney, error) {
	return refMoney(ctx, s.db.R, userID, heldAfter)
}

func (t *coreTx) RefMoney(userID int64, heldAfter time.Time) (core.RefMoney, error) {
	return refMoney(t.ctx, t.q, userID, heldAfter)
}

const withdrawCols = `id, user_id, amount, details, status, reason, admin_tg_id, created_at, taken_at, decided_at`

// scanWithdrawal читает столбцы withdrawCols и после них столбцы more.
func scanWithdrawal(r scanner, more ...any) (core.Withdrawal, error) {
	var w core.Withdrawal
	var status string
	var created int64
	var taken, decided sql.NullInt64
	dest := append([]any{&w.ID, &w.UserID, &w.Amount, &w.Details, &status, &w.Reason, &w.AdminTg, &created, &taken, &decided}, more...)
	if err := r.Scan(dest...); err != nil {
		return w, err
	}
	w.Status, w.CreatedAt = core.WithdrawStatus(status), time.Unix(created, 0).UTC()
	w.TakenAt, w.DecidedAt = unix(taken), unix(decided)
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

func (t *coreTx) TakeWithdrawal(id int64, at time.Time) (bool, error) {
	res, err := t.q.ExecContext(t.ctx, "UPDATE withdrawals SET taken_at = ? WHERE id = ? AND status = 'open' AND taken_at IS NULL",
		at.Unix(), id)
	if err != nil {
		return false, mapErr(err)
	}
	n, err := res.RowsAffected()
	return n == 1, err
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

// Withdrawals ищет заявки с абонентами, новые первыми. Number ищет номер заявки или Telegram ID абонента,
// UsernamePrefix начало имени без учёта регистра, знаки LIKE в нём не маска.
func (s *CoreStore) Withdrawals(ctx context.Context, f core.WithdrawFilter, limit int) ([]core.WithdrawRow, error) {
	where, args := []string{"1 = 1"}, []any{}
	add := func(cond string, v ...any) { where, args = append(where, cond), append(args, v...) }
	if f.After > 0 {
		add("w.id < ?", f.After)
	}
	if f.ID > 0 {
		add("w.id = ?", f.ID)
	}
	if f.Status != "" {
		add("w.status = ?", string(f.Status))
	}
	if f.Number > 0 {
		add("(w.id = ? OR u.tg_id = ?)", f.Number, f.Number)
	}
	if f.UsernamePrefix != "" {
		add(`u.username LIKE ? ESCAPE '\'`, escapeLike(f.UsernamePrefix)+"%")
	}
	cols := "w." + strings.ReplaceAll(withdrawCols, ", ", ", w.")
	rows, err := s.db.R.QueryContext(ctx, "SELECT "+cols+", COALESCE(u.tg_id, 0), u.username, COALESCE(u.email, '') "+
		"FROM withdrawals w JOIN users u ON u.id = w.user_id WHERE "+strings.Join(where, " AND ")+" ORDER BY w.id DESC LIMIT ?",
		append(args, limit)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []core.WithdrawRow
	for rows.Next() {
		var r core.WithdrawRow
		if r.Withdrawal, err = scanWithdrawal(rows, &r.TgID, &r.Username, &r.Email); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// OpenWithdrawals считает открытые заявки по индексу withdrawals_status.
func (s *CoreStore) OpenWithdrawals(ctx context.Context) (core.PendingPays, error) {
	var out core.PendingPays
	var oldest sql.NullInt64
	err := s.db.R.QueryRowContext(ctx, "SELECT COUNT(*), COALESCE(SUM(amount), 0), MIN(created_at) FROM withdrawals WHERE status = 'open'").
		Scan(&out.Count, &out.Amount, &oldest)
	out.Oldest = unix(oldest)
	return out, err
}
