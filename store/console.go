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
