package store

import (
	"database/sql"
	"errors"
	"time"

	"github.com/32-Enterprise/worker/core"
)

const starSubCols = `user_id, tariff_id, charge_id, created_at, canceled_at`

func scanStarSub(row interface{ Scan(...any) error }) (core.StarSub, error) {
	var s core.StarSub
	var created, canceled int64
	err := row.Scan(&s.UserID, &s.TariffID, &s.ChargeID, &created, &canceled)
	if errors.Is(err, sql.ErrNoRows) {
		return s, core.ErrNotFound
	}
	s.CreatedAt, s.CanceledAt = time.Unix(created, 0).UTC(), fromUnix(canceled)
	return s, err
}

func (t *coreTx) StarSub(userID, tariffID int64) (core.StarSub, error) {
	return scanStarSub(t.q.QueryRowContext(t.ctx,
		"SELECT "+starSubCols+" FROM star_subs WHERE user_id = ? AND tariff_id = ?", userID, tariffID))
}

func (t *coreTx) SaveStarSub(s core.StarSub) error {
	_, err := t.q.ExecContext(t.ctx,
		`INSERT INTO star_subs (`+starSubCols+`) VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (user_id, tariff_id) DO UPDATE SET charge_id = excluded.charge_id, created_at = excluded.created_at,
			canceled_at = excluded.canceled_at`,
		s.UserID, s.TariffID, s.ChargeID, s.CreatedAt.Unix(), zeroUnix(s.CanceledAt))
	return mapErr(err)
}

func (t *coreTx) LiveStarSubs(userID int64) ([]core.StarSub, error) {
	rows, err := t.q.QueryContext(t.ctx,
		"SELECT "+starSubCols+" FROM star_subs WHERE user_id = ? AND canceled_at = 0 ORDER BY tariff_id", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []core.StarSub
	for rows.Next() {
		s, err := scanStarSub(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}
