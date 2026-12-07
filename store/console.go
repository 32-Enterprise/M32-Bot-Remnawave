package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/32-Enterprise/worker/core"
)

func (s *CoreStore) PendingPays(ctx context.Context, before time.Time) (core.PendingPays, error) {
	var out core.PendingPays
	var oldest sql.NullInt64
	err := s.db.R.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(amount), 0), MIN(created_at) FROM payments
		WHERE status = 'pending' AND created_at <= ?`, before.Unix()).Scan(&out.Count, &out.Amount, &oldest)
	out.Oldest = unix(oldest)
	return out, err
}

func (s *CoreStore) ActiveSubs(ctx context.Context, at time.Time) (int, error) {
	var n int
	err := s.db.R.QueryRowContext(ctx, `SELECT COUNT(*) FROM subscriptions
		WHERE status = 'active' AND created_at <= ? AND expires_at > ?`, at.Unix(), at.Unix()).Scan(&n)
	return n, err
}

func (s *CoreStore) BroadcastRunning(ctx context.Context) (bool, error) {
	var on bool
	err := s.db.R.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM broadcasts WHERE status = 'running')`).Scan(&on)
	return on, err
}

func (s *CoreStore) WaitingRequests(ctx context.Context, now time.Time) ([]core.Confirm, error) {
	rows, err := s.db.R.QueryContext(ctx,
		"SELECT "+confirmCols+" FROM confirms WHERE by_tg_id > 0 AND answer IS NULL AND expires_at > ? ORDER BY id", now.Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []core.Confirm
	for rows.Next() {
		cf, err := scanConfirm(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, cf)
	}
	return out, rows.Err()
}

func (s *CoreStore) ChatBound(ctx context.Context) (bool, error) {
	var bound bool
	err := s.db.R.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM admin_chat WHERE id = 1 AND chat_id IS NOT NULL AND chat_id != 0)`).Scan(&bound)
	return bound, err
}
