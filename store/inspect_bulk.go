package store

import (
	"context"

	"github.com/32-Enterprise/worker/core"
)

// BulkUsers заводит абонентов одной транзакцией мимо ядра: Telegram ID, ник, код рефералки и время прихода.
// Нужна тестам на большой базе, где регистрация по одному шла бы минутами.
func (in *Inspector) BulkUsers(ctx context.Context, users []core.User) error {
	tx, err := in.s.db.W.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	ins, err := tx.PrepareContext(ctx, "INSERT INTO users (tg_id, username, ref_code, created_at) VALUES (?, ?, ?, ?)")
	if err != nil {
		return err
	}
	defer ins.Close()
	for _, u := range users {
		if _, err := ins.ExecContext(ctx, u.TgID, u.Username, u.RefCode, u.CreatedAt.Unix()); err != nil {
			return err
		}
	}
	return tx.Commit()
}
