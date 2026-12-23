package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Inspector это обвязка для тестов ядра на SQLite: то, что тесты читают и правят в базе мимо ядра,
// как у фейка core/coretest. Рабочий код её не зовёт.
type Inspector struct{ s *CoreStore }

// NewInspector открывает обвязку тестов над хранилищем ядра.
func NewInspector(s *CoreStore) *Inspector { return &Inspector{s: s} }

// Audit отдаёт журнал действий админов в порядке записи.
func (in *Inspector) Audit(ctx context.Context) ([]core.AuditEntry, error) {
	rows, err := in.s.db.R.QueryContext(ctx, "SELECT admin_tg_id, action, target, details, ip, created_at FROM audit_log ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []core.AuditEntry
	for rows.Next() {
		var a core.AuditEntry
		var details string
		var at int64
		if err := rows.Scan(&a.AdminTg, &a.Action, &a.Target, &details, &a.IP, &at); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(details), &a.Details); err != nil {
			return nil, err
		}
		if len(a.Details) == 0 {
			a.Details = nil
		}
		a.At = time.Unix(at, 0)
		out = append(out, a)
	}
	return out, rows.Err()
}

// Tasks отдаёт все задачи очереди, и выполненные тоже, в порядке появления.
func (in *Inspector) Tasks(ctx context.Context) ([]core.Task, error) {
	return in.tasks(ctx, "SELECT id, kind, payload, attempts, created_at FROM outbox ORDER BY id")
}

func (in *Inspector) tasks(ctx context.Context, query string, args ...any) ([]core.Task, error) {
	rows, err := in.s.db.R.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []core.Task
	for rows.Next() {
		var t core.Task
		var payload string
		var at int64
		if err := rows.Scan(&t.ID, &t.Kind, &payload, &t.Attempts, &at); err != nil {
			return nil, err
		}
		t.Payload, t.CreatedAt = []byte(payload), time.Unix(at, 0)
		out = append(out, t)
	}
	return out, rows.Err()
}

// DropTasks очищает очередь.
func (in *Inspector) DropTasks(ctx context.Context) error {
	_, err := in.s.db.W.ExecContext(ctx, "DELETE FROM outbox")
	return err
}

// Pending считает невыполненные задачи вида kind.
func (in *Inspector) Pending(ctx context.Context, kind string) (int, error) {
	var n int
	err := in.s.db.R.QueryRowContext(ctx, "SELECT COUNT(*) FROM outbox WHERE kind = ? AND done_at IS NULL", kind).Scan(&n)
	return n, err
}

// Payment отдаёт платёж. Нет такого: пустой платёж, как у фейка.
func (in *Inspector) Payment(ctx context.Context, id int64) (core.Payment, error) {
	p, err := (&coreTx{ctx: ctx, q: in.s.db.R}).Payment(id)
	if errors.Is(err, core.ErrNotFound) {
		return core.Payment{}, nil
	}
	return p, err
}

// AllPayments отдаёт все платежи по порядку номеров.
func (in *Inspector) AllPayments(ctx context.Context) ([]core.Payment, error) {
	rows, err := in.s.db.R.QueryContext(ctx, "SELECT "+payCols+" FROM payments ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []core.Payment
	for rows.Next() {
		p, err := scanPayment(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// AllLedger отдаёт всю историю денег всех абонентов в порядке записи.
func (in *Inspector) AllLedger(ctx context.Context) ([]core.LedgerEntry, error) {
	return ledgerRows(ctx, in.s.db.R, "ORDER BY id")
}

// SetUser подменяет строку абонента в обход ядра, баланс тоже (без истории денег).
func (in *Inspector) SetUser(ctx context.Context, u core.User) error {
	_, err := in.s.db.W.ExecContext(ctx,
		`UPDATE users SET tg_id = ?, username = ?, lang = ?, referrer_id = ?, ref_code = ?, balance = ?, trial_used = ?,
		 banned_at = ?, created_at = ?, unreachable_at = ?, screen_msg_id = ?, legal_version = ?, legal_at = ?,
		 email = ?, email_verified_at = ?, mail_off = ?, notify_mail = ? WHERE id = ?`,
		nullID(u.TgID), u.Username, u.Lang, nullID(u.ReferrerID), u.RefCode, u.Balance, u.TrialUsed,
		nullTime(u.BannedAt), u.CreatedAt.Unix(), nullTime(u.UnreachableAt), u.ScreenMsgID, u.LegalVersion, nullTime(u.LegalAt),
		nullStr(u.Email), nullTime(u.EmailVerifiedAt), u.MailOff, u.NotifyMail, u.ID)
	return err
}

// SetSub подменяет подписку в обход сценариев ядра.
func (in *Inspector) SetSub(ctx context.Context, sub core.Subscription) error {
	return in.s.Tx(ctx, func(tx core.Tx) error {
		_, err := tx.SaveSub(sub)
		return err
	})
}

// CampaignOf отдаёт кампанию, за которой закреплён абонент (0, если ни за какой).
func (in *Inspector) CampaignOf(ctx context.Context, userID int64) (int64, error) {
	var id sql.NullInt64
	err := in.s.db.R.QueryRowContext(ctx, "SELECT campaign_id FROM users WHERE id = ?", userID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return id.Int64, err
}

// Connected отдаёт первое подключение абонента: нулевое время, если его нет.
func (in *Inspector) Connected(ctx context.Context, userID int64) (time.Time, error) {
	var at sql.NullInt64
	err := in.s.db.R.QueryRowContext(ctx, "SELECT connected_at FROM users WHERE id = ?", userID).Scan(&at)
	if errors.Is(err, sql.ErrNoRows) || err == nil && !at.Valid {
		return time.Time{}, nil
	}
	return time.Unix(at.Int64, 0).UTC(), err
}

// StoredSetting отдаёт строку настройки в базе.
func (in *Inspector) StoredSetting(ctx context.Context, key string) (string, bool, error) {
	return in.one(ctx, "SELECT value FROM settings WHERE key = ?", key)
}

// StoredText отдаёт правку текста в базе.
func (in *Inspector) StoredText(ctx context.Context, key, lang string) (string, bool, error) {
	return in.one(ctx, "SELECT value FROM texts WHERE key = ? AND lang = ?", key, lang)
}

func (in *Inspector) one(ctx context.Context, query string, args ...any) (string, bool, error) {
	var v string
	err := in.s.db.R.QueryRowContext(ctx, query, args...).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	return v, err == nil, err
}

// AccountLinks отдаёт журнал связываний аккаунтов.
func (in *Inspector) AccountLinks(ctx context.Context) ([]core.AccountLink, error) {
	rows, err := in.s.db.R.QueryContext(ctx, "SELECT user_id, kind, absorbed_id, created_at FROM account_links ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []core.AccountLink
	for rows.Next() {
		var l core.AccountLink
		var at int64
		if err := rows.Scan(&l.UserID, &l.Kind, &l.AbsorbedID, &at); err != nil {
			return nil, err
		}
		l.At = time.Unix(at, 0)
		out = append(out, l)
	}
	return out, rows.Err()
}

// DeleteTariff удаляет тариф, как админ руками в sqlite3: там проверка ссылок по умолчанию выключена,
// поэтому подписки и согласия на этот тариф остаются.
func (in *Inspector) DeleteTariff(ctx context.Context, id int64) error {
	conn, err := in.s.db.W.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, "PRAGMA foreign_keys = OFF"); err != nil {
		return err
	}
	_, err = conn.ExecContext(ctx, "DELETE FROM tariffs WHERE id = ?", id)
	if _, perr := conn.ExecContext(ctx, "PRAGMA foreign_keys = ON"); err == nil {
		err = perr
	}
	return err
}

// Fingerprint это вся база одной строкой, кроме журнала действий, отметок уведомлений и тревог админам:
// отказ в праве пишет только их. Тест прав сверяет отпечатки до отказа и после.
func (in *Inspector) Fingerprint(ctx context.Context) (string, error) {
	names, err := in.list(ctx, `SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%'
		AND name NOT IN ('audit_log', 'notices', 'schema_migrations') ORDER BY name`)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for _, name := range names {
		q := "SELECT * FROM " + name
		if name == "outbox" {
			q += " WHERE kind NOT IN ('notify.admin', 'notify.owner')"
		}
		rows, err := in.rows(ctx, q)
		if err != nil {
			return "", fmt.Errorf("%s: %w", name, err)
		}
		slices.Sort(rows)
		b.WriteString(name + ":\n" + strings.Join(rows, "\n") + "\n")
	}
	return b.String(), nil
}

func (in *Inspector) list(ctx context.Context, query string) ([]string, error) {
	rows, err := in.s.db.R.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// rows отдаёт строки запроса текстом: значения через «|».
func (in *Inspector) rows(ctx context.Context, query string) ([]string, error) {
	rows, err := in.s.db.R.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	vals := make([]any, len(cols))
	ptrs := make([]any, len(cols))
	for i := range vals {
		ptrs[i] = &vals[i]
	}
	var out []string
	for rows.Next() {
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		parts := make([]string, len(vals))
		for i, v := range vals {
			parts[i] = fmt.Sprintf("%v", v)
			if bs, ok := v.([]byte); ok {
				parts[i] = fmt.Sprintf("%x", bs)
			}
		}
		out = append(out, strings.Join(parts, "|"))
	}
	return out, rows.Err()
}
