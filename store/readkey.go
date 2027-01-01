package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/32-Enterprise/worker/core"
)

const readKeyCols = `id, name, ip, created_at, seen_at, disabled_at`

func scanReadKey(r scanner) (core.ReadKey, error) {
	var k core.ReadKey
	var created int64
	var seen, disabled sql.NullInt64
	if err := r.Scan(&k.ID, &k.Name, &k.IP, &created, &seen, &disabled); err != nil {
		return k, err
	}
	k.CreatedAt, k.SeenAt, k.DisabledAt = time.Unix(created, 0).UTC(), unix(seen), unix(disabled)
	return k, nil
}

func (s *CoreStore) ReadKeys(ctx context.Context) ([]core.ReadKey, error) {
	rows, err := s.db.R.QueryContext(ctx, "SELECT "+readKeyCols+" FROM read_keys ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []core.ReadKey
	for rows.Next() {
		k, err := scanReadKey(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

func (s *CoreStore) ReadKeyByHash(ctx context.Context, hash []byte) (core.ReadKey, error) {
	k, err := scanReadKey(s.db.R.QueryRowContext(ctx, "SELECT "+readKeyCols+" FROM read_keys WHERE token_hash = ?", hash))
	if errors.Is(err, sql.ErrNoRows) {
		return k, core.ErrNotFound
	}
	return k, err
}

func (s *CoreStore) ReadKeyByID(ctx context.Context, id int64) (core.ReadKey, error) {
	return (&coreTx{ctx: ctx, q: s.db.R}).ReadKey(id)
}

func (t *coreTx) CreateReadKey(hash []byte, k core.ReadKey) (int64, error) {
	res, err := t.q.ExecContext(t.ctx, "INSERT INTO read_keys (token_hash, name, ip, created_at) VALUES (?, ?, ?, ?)",
		hash, k.Name, k.IP, k.CreatedAt.Unix())
	if err != nil {
		return 0, mapErr(err)
	}
	return res.LastInsertId()
}

func (t *coreTx) ReadKey(id int64) (core.ReadKey, error) {
	k, err := scanReadKey(t.q.QueryRowContext(t.ctx, "SELECT "+readKeyCols+" FROM read_keys WHERE id = ?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return k, core.ErrNotFound
	}
	return k, err
}

func (t *coreTx) TouchReadKey(id int64, at time.Time) error {
	_, err := t.q.ExecContext(t.ctx, "UPDATE read_keys SET seen_at = ? WHERE id = ?", at.Unix(), id)
	return err
}

func (t *coreTx) DisableReadKey(id int64, at time.Time) error {
	_, err := t.q.ExecContext(t.ctx, "UPDATE read_keys SET disabled_at = ? WHERE id = ? AND disabled_at IS NULL", at.Unix(), id)
	return err
}
