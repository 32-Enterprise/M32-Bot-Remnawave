package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"

	"github.com/32-Enterprise/worker/core"
)

// CoreStore реализует core.Store на SQLite.
type CoreStore struct{ db *DB }

// NewCoreStore возвращает хранилище ядра поверх базы.
func NewCoreStore(db *DB) *CoreStore { return &CoreStore{db: db} }

var _ core.Store = (*CoreStore)(nil)

// Tx открывает транзакцию на соединении записи. Ошибка из fn откатывает всё.
func (s *CoreStore) Tx(ctx context.Context, fn func(core.Tx) error) error {
	tx, err := s.db.W.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(&coreTx{ctx: ctx, q: tx}); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *CoreStore) User(ctx context.Context, id int64) (core.User, error) {
	return (&coreTx{ctx: ctx, q: s.db.R}).User(id)
}

func (s *CoreStore) UserByTg(ctx context.Context, tgID int64) (core.User, error) {
	return (&coreTx{ctx: ctx, q: s.db.R}).UserByTg(tgID)
}

func (s *CoreStore) Ledger(ctx context.Context, userID int64, limit int) ([]core.LedgerEntry, error) {
	return ledgerRows(ctx, s.db.R, "WHERE user_id = ? ORDER BY id DESC LIMIT ?", userID, limit)
}

// ledgerRows читает строки истории денег; tail это условие и порядок запроса.
func ledgerRows(ctx context.Context, q querier, tail string, args ...any) ([]core.LedgerEntry, error) {
	rows, err := q.QueryContext(ctx,
		"SELECT id, user_id, amount, reason, ref_type, ref_id, admin_id, ref_key, comment, created_at FROM ledger "+tail, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []core.LedgerEntry
	for rows.Next() {
		var e core.LedgerEntry
		var reason, refType string
		var refID, adminID sql.NullInt64
		var key sql.NullString
		var created int64
		if err := rows.Scan(&e.ID, &e.UserID, &e.Amount, &reason, &refType, &refID, &adminID, &key, &e.Comment, &created); err != nil {
			return nil, err
		}
		e.Reason, e.RefType = core.Reason(reason), core.RefType(refType)
		e.RefID, e.AdminID, e.Key = refID.Int64, adminID.Int64, key.String
		e.CreatedAt = time.Unix(created, 0).UTC()
		out = append(out, e)
	}
	return out, rows.Err()
}

// querier это то общее, что есть у *sql.DB и *sql.Tx.
type querier interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

type coreTx struct {
	ctx context.Context
	q   querier
}

const userCols = `id, tg_id, username, lang, referrer_id, ref_code, balance, trial_used, banned_at, created_at, unreachable_at, screen_msg_id, legal_version, legal_at, email, email_verified_at, mail_off, notify_mail`

func (t *coreTx) User(id int64) (core.User, error) {
	return scanUser(t.q.QueryRowContext(t.ctx, "SELECT "+userCols+" FROM users WHERE id = ?", id))
}

func (t *coreTx) UserByTg(tgID int64) (core.User, error) {
	return scanUser(t.q.QueryRowContext(t.ctx, "SELECT "+userCols+" FROM users WHERE tg_id = ?", tgID))
}

// UserByEmail находит абонента по почте (нижний регистр). Пустая почта никого не находит.
func (t *coreTx) UserByEmail(email string) (core.User, error) {
	if email == "" {
		return core.User{}, core.ErrNotFound
	}
	return scanUser(t.q.QueryRowContext(t.ctx, "SELECT "+userCols+" FROM users WHERE email = ?", email))
}

func (t *coreTx) UserByRef(code string) (core.User, error) {
	return scanUser(t.q.QueryRowContext(t.ctx, "SELECT "+userCols+" FROM users WHERE ref_code = ? AND ref_code <> ''", code))
}

// userExtra это колонки абонента, которые в базе допускают NULL или лежат отдельно от остальных.
type userExtra struct {
	tg, referrer, banned, unreachable, legalAt, emailAt sql.NullInt64
	email                                               sql.NullString
}

// fill переносит прочитанное в абонента.
func (x userExtra) fill(u *core.User, created int64) {
	u.TgID = x.tg.Int64
	u.ReferrerID = x.referrer.Int64
	u.BannedAt, u.UnreachableAt, u.LegalAt, u.EmailVerifiedAt = unix(x.banned), unix(x.unreachable), unix(x.legalAt), unix(x.emailAt)
	u.Email = x.email.String
	u.CreatedAt = time.Unix(created, 0).UTC()
}

func scanUser(row *sql.Row) (core.User, error) {
	var u core.User
	var x userExtra
	var created int64
	err := row.Scan(&u.ID, &x.tg, &u.Username, &u.Lang, &x.referrer, &u.RefCode, &u.Balance, &u.TrialUsed, &x.banned, &created,
		&x.unreachable, &u.ScreenMsgID, &u.LegalVersion, &x.legalAt, &x.email, &x.emailAt, &u.MailOff, &u.NotifyMail)
	if errors.Is(err, sql.ErrNoRows) {
		return u, core.ErrNotFound
	}
	if err != nil {
		return u, err
	}
	x.fill(&u, created)
	return u, nil
}

func (t *coreTx) CreateUser(u core.User) (int64, error) {
	// Номер выше и наибольшего из живых абонентов, и границы, которую оставили влитые аккаунты: номера не переиспользуются.
	res, err := t.q.ExecContext(t.ctx,
		`INSERT INTO users (id, tg_id, username, lang, referrer_id, ref_code, created_at, email, email_verified_at)
		 VALUES (MAX((SELECT COALESCE(MAX(id), 0) FROM users), (SELECT COALESCE(MAX(floor), 0) FROM user_id_floor)) + 1, ?, ?, ?, ?, ?, ?, ?, ?)`,
		nullID(u.TgID), u.Username, u.Lang, nullID(u.ReferrerID), u.RefCode, u.CreatedAt.Unix(), nullStr(u.Email), nullTime(u.EmailVerifiedAt))
	if err != nil {
		return 0, mapErr(err)
	}
	return res.LastInsertId()
}

// AddLedger пишет строку истории и меняет кэш баланса. Обе записи идут в одной транзакции.
func (t *coreTx) AddLedger(e core.LedgerEntry) (int64, error) {
	res, err := t.q.ExecContext(t.ctx,
		`INSERT INTO ledger (user_id, amount, reason, ref_type, ref_id, admin_id, ref_key, comment, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		e.UserID, e.Amount, string(e.Reason), string(e.RefType), nullID(e.RefID), nullID(e.AdminID), nullStr(e.Key), e.Comment,
		e.CreatedAt.Unix())
	if err != nil {
		return 0, mapErr(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	upd, err := t.q.ExecContext(t.ctx, "UPDATE users SET balance = balance + ? WHERE id = ?", e.Amount, e.UserID)
	if err != nil {
		// Единственная проверка на users.balance это «не меньше нуля».
		if errors.Is(mapErr(err), core.ErrInvalid) {
			return 0, core.ErrNotEnoughMoney
		}
		return 0, mapErr(err)
	}
	if n, _ := upd.RowsAffected(); n != 1 {
		return 0, core.ErrNotFound
	}
	return id, nil
}

// nullStr превращает пустую строку в NULL.
func nullStr(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// nullID превращает 0 в NULL: так в базе видно, что ссылки нет.
func nullID(id int64) any {
	if id == 0 {
		return nil
	}
	return id
}

// mapErr переводит ошибки ограничений SQLite в ошибки ядра.
func mapErr(err error) error {
	var se *sqlite.Error
	if !errors.As(err, &se) {
		return err
	}
	switch se.Code() {
	case sqlite3.SQLITE_CONSTRAINT_UNIQUE, sqlite3.SQLITE_CONSTRAINT_PRIMARYKEY:
		return core.ErrDuplicate
	case sqlite3.SQLITE_CONSTRAINT_CHECK:
		return core.ErrInvalid
	case sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY:
		return core.ErrNotFound
	}
	return err
}
