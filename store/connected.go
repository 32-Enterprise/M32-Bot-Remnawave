package store

import (
	"context"
	"time"

	"github.com/32-Enterprise/worker/core"
)

func (s *CoreStore) ConnectedCandidates(ctx context.Context, since, now time.Time, limit int) ([]core.ConnectedCandidate, error) {
	rows, err := s.db.R.QueryContext(ctx, `SELECT u.id, s.panel_uuid FROM users u JOIN subscriptions s ON s.user_id = u.id
		WHERE u.connected_at IS NULL AND s.panel_uuid <> ''
		  AND ((s.status = 'active' AND s.expires_at > ?) OR u.created_at >= ?)
		ORDER BY u.id DESC LIMIT ?`, now.Unix(), since.Unix(), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []core.ConnectedCandidate
	for rows.Next() {
		var c core.ConnectedCandidate
		if err := rows.Scan(&c.UserID, &c.Ref); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (t *coreTx) SetConnected(userID int64, at time.Time) error {
	res, err := t.q.ExecContext(t.ctx, "UPDATE users SET connected_at = COALESCE(connected_at, ?) WHERE id = ?", at.Unix(), userID)
	if err != nil {
		return mapErr(err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return core.ErrNotFound
	}
	return nil
}
