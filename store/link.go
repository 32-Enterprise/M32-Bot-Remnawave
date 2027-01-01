package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/32-Enterprise/worker/core"
)

func (t *coreTx) SetUserEmail(userID int64, email string, verifiedAt time.Time) error {
	return t.execOne("UPDATE users SET email = ?, email_verified_at = ? WHERE id = ?", email, verifiedAt.Unix(), userID)
}

func (t *coreTx) SetUserTg(userID, tgID int64, username string) error {
	return t.execOne("UPDATE users SET tg_id = ?, username = ?, unreachable_at = NULL, screen_msg_id = 0 WHERE id = ?", tgID, username, userID)
}

func (t *coreTx) UserFootprint(userID int64) (core.Footprint, error) {
	var f core.Footprint
	err := t.q.QueryRowContext(t.ctx, `
		SELECT u.balance,
		       (SELECT COUNT(*) FROM ledger WHERE user_id = u.id),
		       (SELECT COUNT(*) FROM subscriptions WHERE user_id = u.id),
		       (SELECT COUNT(*) FROM payments WHERE user_id = u.id),
		       (SELECT COUNT(*) FROM gifts WHERE buyer_id = u.id OR claimed_by = u.id),
		       (SELECT COUNT(*) FROM users WHERE referrer_id = u.id)
		FROM users u WHERE u.id = ?`, userID).Scan(&f.Balance, &f.Ledger, &f.Subs, &f.Payments, &f.Gifts, &f.Invited)
	if errors.Is(err, sql.ErrNoRows) {
		return f, core.ErrNotFound
	}
	return f, err
}

// AbsorbUser вливает пустой аккаунт from в into. Всё, что у from есть кроме пустоты, переносится или стирается:
// приглашённые им идут к into, пробный период и промокоды запоминаются, сообщения поддержки и журнал связываний
// переписываются на into, сессии, коды, ссылки и отметки стираются. Затем from удаляется.
func (t *coreTx) AbsorbUser(into, from int64) error {
	steps := []struct {
		q    string
		args []any
	}{
		// Свой пригласивший у влитого переходит к результату, если у того пригласившего нет (но не он сам себе).
		{"UPDATE users SET referrer_id = (SELECT referrer_id FROM users WHERE id = ?1) WHERE id = ?2 AND referrer_id IS NULL AND (SELECT referrer_id FROM users WHERE id = ?1) IS NOT NULL AND (SELECT referrer_id FROM users WHERE id = ?1) <> ?2", []any{from, into}},
		{"UPDATE users SET referrer_id = ? WHERE referrer_id = ? AND id <> ?", []any{into, from, into}},
		{"UPDATE users SET trial_used = 1 WHERE id = ? AND (SELECT trial_used FROM users WHERE id = ?) = 1", []any{into, from}},
		{"INSERT OR IGNORE INTO promo_uses (promo_id, user_id, used_at) SELECT promo_id, ?, used_at FROM promo_uses WHERE user_id = ?", []any{into, from}},
		{"DELETE FROM promo_uses WHERE user_id = ?", []any{from}},
		{"UPDATE support_msgs SET user_id = ? WHERE user_id = ?", []any{into, from}},
		{"UPDATE account_links SET user_id = ? WHERE user_id = ?", []any{into, from}},
		{"DELETE FROM user_sessions WHERE user_id = ?", []any{from}},
		{"DELETE FROM pending_buys WHERE user_id = ?", []any{from}},
		{"DELETE FROM device_names WHERE user_id = ?", []any{from}},
		{"DELETE FROM email_codes WHERE user_id = ?", []any{from}},
		{"DELETE FROM tg_links WHERE user_id = ?", []any{from}},
		{"DELETE FROM notices WHERE user_id = ?", []any{from}},
		{"INSERT INTO user_id_floor (id, floor) VALUES (1, ?1) ON CONFLICT (id) DO UPDATE SET floor = MAX(floor, ?1)", []any{from}},
		{"DELETE FROM users WHERE id = ?", []any{from}},
	}
	for _, s := range steps {
		if _, err := t.q.ExecContext(t.ctx, s.q, s.args...); err != nil {
			return mapErr(err)
		}
	}
	return nil
}

func (t *coreTx) AddAccountLink(l core.AccountLink) error {
	_, err := t.q.ExecContext(t.ctx, "INSERT INTO account_links (user_id, kind, absorbed_id, created_at) VALUES (?, ?, ?, ?)",
		l.UserID, l.Kind, l.AbsorbedID, l.At.Unix())
	return mapErr(err)
}

const tgLinkCols = `id, nonce_hash, user_id, tg_id, created_at, expires_at, used_at`

func scanTgLink(r scanner) (core.TgLink, error) {
	var l core.TgLink
	var created, expires int64
	var used sql.NullInt64
	if err := r.Scan(&l.ID, &l.NonceHash, &l.UserID, &l.TgID, &created, &expires, &used); err != nil {
		return l, err
	}
	l.CreatedAt, l.ExpiresAt, l.UsedAt = time.Unix(created, 0).UTC(), time.Unix(expires, 0).UTC(), unix(used)
	return l, nil
}

func (t *coreTx) tgLink(where string, arg any) (core.TgLink, error) {
	l, err := scanTgLink(t.q.QueryRowContext(t.ctx, "SELECT "+tgLinkCols+" FROM tg_links WHERE "+where, arg))
	if errors.Is(err, sql.ErrNoRows) {
		return l, core.ErrNotFound
	}
	return l, err
}

func (t *coreTx) TgLink(id int64) (core.TgLink, error) { return t.tgLink("id = ?", id) }

func (t *coreTx) TgLinkByNonce(hash []byte) (core.TgLink, error) {
	return t.tgLink("nonce_hash = ?", hash)
}

func (t *coreTx) CreateTgLink(l core.TgLink) (int64, error) {
	res, err := t.q.ExecContext(t.ctx, "INSERT INTO tg_links (nonce_hash, user_id, created_at, expires_at) VALUES (?, ?, ?, ?)",
		l.NonceHash, l.UserID, l.CreatedAt.Unix(), l.ExpiresAt.Unix())
	if err != nil {
		return 0, mapErr(err)
	}
	return res.LastInsertId()
}

func (t *coreTx) SaveTgLink(l core.TgLink) error {
	return t.execOne("UPDATE tg_links SET tg_id = ?, used_at = ? WHERE id = ?", l.TgID, nullTime(l.UsedAt), l.ID)
}

func (t *coreTx) CloseTgLinks(userID int64, at time.Time) error {
	_, err := t.q.ExecContext(t.ctx, "UPDATE tg_links SET used_at = ? WHERE user_id = ? AND used_at IS NULL", at.Unix(), userID)
	return err
}

func (t *coreTx) LastAccountLink(userID int64) (core.AccountLink, error) {
	l := core.AccountLink{UserID: userID}
	var at int64
	err := t.q.QueryRowContext(t.ctx, "SELECT kind, absorbed_id, created_at FROM account_links WHERE user_id = ? ORDER BY id DESC LIMIT 1", userID).Scan(&l.Kind, &l.AbsorbedID, &at)
	if errors.Is(err, sql.ErrNoRows) {
		return l, core.ErrNotFound
	}
	l.At = time.Unix(at, 0).UTC()
	return l, err
}

// AbsorbedInto читает с читающего соединения. Записи без влитого аккаунта (absorbed_id 0) не в счёт.
func (s *CoreStore) AbsorbedInto(ctx context.Context, from int64) (int64, error) {
	var into int64
	err := s.db.R.QueryRowContext(ctx, "SELECT user_id FROM account_links WHERE absorbed_id = ? AND absorbed_id <> 0 ORDER BY id DESC LIMIT 1", from).Scan(&into)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, core.ErrNotFound
	}
	return into, err
}

func (t *coreTx) ClearUserTg(userID int64) error {
	return t.execOne("UPDATE users SET tg_id = NULL, username = '', unreachable_at = NULL, screen_msg_id = 0 WHERE id = ?", userID)
}

func (t *coreTx) HasAutopayConsent(userID int64) (bool, error) {
	var n int
	err := t.q.QueryRowContext(t.ctx, `SELECT (SELECT COUNT(*) FROM recurring WHERE user_id = ?1) + (SELECT COUNT(*) FROM recurring_offers WHERE user_id = ?1)`, userID).Scan(&n)
	return n > 0, err
}
