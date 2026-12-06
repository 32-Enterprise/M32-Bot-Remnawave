package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/32-Enterprise/worker/core"
)

func (s *CoreStore) ScreenPhotos(ctx context.Context) ([]core.ScreenPhoto, error) {
	rows, err := s.db.R.QueryContext(ctx,
		"SELECT screen, length(data), mime, file_id, updated_at FROM screen_photos ORDER BY screen")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []core.ScreenPhoto
	for rows.Next() {
		var p core.ScreenPhoto
		var at int64
		if err := rows.Scan(&p.Screen, &p.Size, &p.Mime, &p.FileID, &at); err != nil {
			return nil, err
		}
		p.UpdatedAt = time.Unix(at, 0).UTC()
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *CoreStore) ScreenPhoto(ctx context.Context, screen string) (core.ScreenPhoto, error) {
	p := core.ScreenPhoto{Screen: screen}
	var at int64
	err := s.db.R.QueryRowContext(ctx, "SELECT data, mime, file_id, updated_at FROM screen_photos WHERE screen = ?", screen).
		Scan(&p.Data, &p.Mime, &p.FileID, &at)
	if errors.Is(err, sql.ErrNoRows) {
		return core.ScreenPhoto{}, core.ErrNotFound
	}
	p.Size, p.UpdatedAt = len(p.Data), time.Unix(at, 0).UTC()
	return p, err
}

func (t *coreTx) SaveScreenPhoto(p core.ScreenPhoto) error {
	_, err := t.q.ExecContext(t.ctx,
		`INSERT INTO screen_photos (screen, data, mime, file_id, updated_at) VALUES (?, ?, ?, ?, ?)
		 ON CONFLICT (screen) DO UPDATE SET data = excluded.data, mime = excluded.mime, file_id = excluded.file_id,
		 updated_at = excluded.updated_at`, p.Screen, p.Data, p.Mime, p.FileID, p.UpdatedAt.Unix())
	return mapErr(err)
}

func (t *coreTx) DeleteScreenPhoto(screen string) error {
	_, err := t.q.ExecContext(t.ctx, "DELETE FROM screen_photos WHERE screen = ?", screen)
	return err
}

func (t *coreTx) SetScreenPhotoFileID(screen, old, fileID string) error {
	_, err := t.q.ExecContext(t.ctx, "UPDATE screen_photos SET file_id = ? WHERE screen = ? AND file_id = ?", fileID, screen, old)
	return err
}
