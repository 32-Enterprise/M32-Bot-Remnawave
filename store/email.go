package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/32-Enterprise/worker/core"
)

const emailCodeCols = `id, purpose, email, user_id, salt, attempts, created_at, expires_at, used_at`

func scanEmailCode(r scanner) (core.EmailCode, error) {
	var c core.EmailCode
	var user, used sql.NullInt64
	var created, expires int64
	if err := r.Scan(&c.ID, &c.Purpose, &c.Email, &user, &c.Salt, &c.Attempts, &created, &expires, &used); err != nil {
		return c, err
	}
	c.UserID = user.Int64
	c.CreatedAt, c.ExpiresAt, c.UsedAt = time.Unix(created, 0).UTC(), time.Unix(expires, 0).UTC(), unix(used)
	return c, nil
}

func (t *coreTx) CreateEmailCode(c core.EmailCode) (int64, error) {
	res, err := t.q.ExecContext(t.ctx,
		`INSERT INTO email_codes (purpose, email, user_id, salt, created_at, expires_at) VALUES (?, ?, ?, ?, ?, ?)`,
		c.Purpose, c.Email, nullID(c.UserID), c.Salt, c.CreatedAt.Unix(), c.ExpiresAt.Unix())
	if err != nil {
		return 0, mapErr(err)
	}
	return res.LastInsertId()
}

func (t *coreTx) LiveEmailCodes(email, purpose string, userID int64, now time.Time) ([]core.EmailCode, error) {
	rows, err := t.q.QueryContext(t.ctx,
		"SELECT "+emailCodeCols+" FROM email_codes WHERE email = ? AND purpose = ? AND COALESCE(user_id, 0) = ? AND used_at IS NULL AND expires_at > ? ORDER BY id",
		email, purpose, userID, now.Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []core.EmailCode
	for rows.Next() {
		c, err := scanEmailCode(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (t *coreTx) SaveEmailCode(c core.EmailCode) error {
	_, err := t.q.ExecContext(t.ctx, "UPDATE email_codes SET attempts = ?, used_at = ? WHERE id = ?", c.Attempts, nullTime(c.UsedAt), c.ID)
	return err
}

func (t *coreTx) SeenIP(userID int64, ip string) (bool, error) {
	if ip == "" {
		return false, nil
	}
	var one int
	err := t.q.QueryRowContext(t.ctx, "SELECT 1 FROM user_sessions WHERE user_id = ? AND ip = ? LIMIT 1", userID, ip).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// EmailCode читает код с читающего соединения.
func (s *CoreStore) EmailCode(ctx context.Context, id int64) (core.EmailCode, error) {
	c, err := scanEmailCode(s.db.R.QueryRowContext(ctx, "SELECT "+emailCodeCols+" FROM email_codes WHERE id = ?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return c, core.ErrNotFound
	}
	return c, err
}
