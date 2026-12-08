package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/32-Enterprise/worker/core"
)

func (s *CoreStore) Designs(ctx context.Context) ([]core.Design, error) {
	rows, err := s.db.R.QueryContext(ctx,
		"SELECT sha, size, files, unpacked, by_tg_id, created_at FROM designs ORDER BY created_at DESC, sha")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []core.Design
	for rows.Next() {
		var d core.Design
		var at int64
		if err := rows.Scan(&d.SHA, &d.Size, &d.Files, &d.Unpacked, &d.ByTg, &at); err != nil {
			return nil, err
		}
		d.CreatedAt = time.Unix(at, 0).UTC()
		out = append(out, d)
	}
	return out, rows.Err()
}

func (s *CoreStore) DesignData(ctx context.Context, sha string) ([]byte, error) {
	var data []byte
	err := s.db.R.QueryRowContext(ctx, "SELECT data FROM designs WHERE sha = ?", sha).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, core.ErrNotFound
	}
	return data, err
}

func (t *coreTx) SaveDesign(d core.Design) error {
	_, err := t.q.ExecContext(t.ctx,
		`INSERT INTO designs (sha, data, size, files, unpacked, by_tg_id, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT (sha) DO NOTHING`, d.SHA, d.Data, d.Size, d.Files, d.Unpacked, d.ByTg, d.CreatedAt.Unix())
	return mapErr(err)
}

func (t *coreTx) HasDesign(sha string) (bool, error) {
	var n int
	err := t.q.QueryRowContext(t.ctx, "SELECT count(*) FROM designs WHERE sha = ?", sha).Scan(&n)
	return n > 0, err
}
