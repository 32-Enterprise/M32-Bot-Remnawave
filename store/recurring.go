package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/32-Enterprise/worker/core"
)

const consentCols = `id, user_id, gateway, method_enc, tariff_id, days, amount, terms, status, why, fails, next_at, created_at, paused_at, revoked_at, scheduled, ref_hash`

func scanConsent(row interface{ Scan(...any) error }) (core.Consent, error) {
	var c core.Consent
	var status string
	var next, created, paused, revoked int64
	err := row.Scan(&c.ID, &c.UserID, &c.Gateway, &c.MethodEnc, &c.TariffID, &c.Days, &c.Amount, &c.Terms, &status, &c.Why,
		&c.Fails, &next, &created, &paused, &revoked, &c.Scheduled, &c.RefHash)
	if errors.Is(err, sql.ErrNoRows) {
		return c, core.ErrNotFound
	}
	if err != nil {
		return c, err
	}
	c.Status = core.ConsentStatus(status)
	c.NextAt, c.CreatedAt = fromUnix(next), time.Unix(created, 0).UTC()
	c.PausedAt, c.RevokedAt = fromUnix(paused), fromUnix(revoked)
	return c, nil
}

// fromUnix превращает 0 в нулевое время.
func fromUnix(v int64) time.Time {
	if v == 0 {
		return time.Time{}
	}
	return time.Unix(v, 0).UTC()
}

func (s *CoreStore) UserConsents(ctx context.Context, userID int64) ([]core.Consent, error) {
	rows, err := s.db.R.QueryContext(ctx, "SELECT "+consentCols+" FROM recurring WHERE user_id = ? ORDER BY id DESC", userID)
	if err != nil {
		return nil, err
	}
	return scanConsents(rows)
}

func scanConsents(rows *sql.Rows) ([]core.Consent, error) {
	defer rows.Close()
	var out []core.Consent
	for rows.Next() {
		c, err := scanConsent(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (t *coreTx) SaveOffer(o core.ConsentOffer) error {
	_, err := t.q.ExecContext(t.ctx,
		`INSERT INTO recurring_offers (payment_id, user_id, tariff_id, days, amount, terms, trial, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT (payment_id) DO UPDATE SET tariff_id = excluded.tariff_id, days = excluded.days,
			amount = excluded.amount, terms = excluded.terms, trial = excluded.trial, created_at = excluded.created_at`,
		o.PaymentID, o.UserID, o.TariffID, o.Days, o.Amount, o.Terms, o.Trial, o.CreatedAt.Unix())
	return mapErr(err)
}

func (t *coreTx) OfferByPayment(paymentID int64) (core.ConsentOffer, error) {
	var o core.ConsentOffer
	var created int64
	err := t.q.QueryRowContext(t.ctx,
		`SELECT payment_id, user_id, tariff_id, days, amount, terms, trial, created_at FROM recurring_offers WHERE payment_id = ?`,
		paymentID).Scan(&o.PaymentID, &o.UserID, &o.TariffID, &o.Days, &o.Amount, &o.Terms, &o.Trial, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return o, core.ErrNotFound
	}
	o.CreatedAt = time.Unix(created, 0).UTC()
	return o, err
}

func (t *coreTx) DeleteOffer(paymentID int64) error {
	_, err := t.q.ExecContext(t.ctx, "DELETE FROM recurring_offers WHERE payment_id = ?", paymentID)
	return err
}

func (t *coreTx) CreateConsent(c core.Consent) (int64, error) {
	res, err := t.q.ExecContext(t.ctx,
		`INSERT INTO recurring (user_id, gateway, method_enc, tariff_id, days, amount, terms, status, why, fails, next_at,
			created_at, paused_at, revoked_at, scheduled, ref_hash) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.UserID, c.Gateway, c.MethodEnc, c.TariffID, c.Days, c.Amount, c.Terms, string(c.Status), c.Why, c.Fails,
		zeroUnix(c.NextAt), c.CreatedAt.Unix(), zeroUnix(c.PausedAt), zeroUnix(c.RevokedAt), c.Scheduled, c.RefHash)
	if err != nil {
		return 0, mapErr(err)
	}
	return res.LastInsertId()
}

func (t *coreTx) Consent(id int64) (core.Consent, error) {
	return scanConsent(t.q.QueryRowContext(t.ctx, "SELECT "+consentCols+" FROM recurring WHERE id = ?", id))
}

func (t *coreTx) LiveConsent(userID int64) (core.Consent, error) {
	return scanConsent(t.q.QueryRowContext(t.ctx,
		"SELECT "+consentCols+" FROM recurring WHERE user_id = ? AND status <> 'revoked'", userID))
}

func (t *coreTx) SaveConsent(c core.Consent) error {
	res, err := t.q.ExecContext(t.ctx,
		`UPDATE recurring SET gateway = ?, method_enc = ?, tariff_id = ?, days = ?, amount = ?, status = ?, why = ?,
			fails = ?, next_at = ?, paused_at = ?, revoked_at = ? WHERE id = ?`,
		c.Gateway, c.MethodEnc, c.TariffID, c.Days, c.Amount, string(c.Status), c.Why, c.Fails,
		zeroUnix(c.NextAt), zeroUnix(c.PausedAt), zeroUnix(c.RevokedAt), c.ID)
	if err != nil {
		return mapErr(err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return core.ErrNotFound
	}
	return nil
}

func (t *coreTx) LiveConsents() ([]core.Consent, error) {
	rows, err := t.q.QueryContext(t.ctx, "SELECT "+consentCols+" FROM recurring WHERE status <> 'revoked' ORDER BY id")
	if err != nil {
		return nil, err
	}
	return scanConsents(rows)
}

const attemptCols = `id, recurring_id, period, n, payment_id, status, renewed, created_at`

func scanAttempt(row interface{ Scan(...any) error }) (core.ChargeAttempt, error) {
	var a core.ChargeAttempt
	var period, created int64
	var status string
	err := row.Scan(&a.ID, &a.ConsentID, &period, &a.N, &a.PaymentID, &status, &a.Renewed, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return a, core.ErrNotFound
	}
	a.Period, a.Status, a.CreatedAt = time.Unix(period, 0).UTC(), core.AttemptStatus(status), time.Unix(created, 0).UTC()
	return a, err
}

func (t *coreTx) AddAttempt(a core.ChargeAttempt) (int64, error) {
	res, err := t.q.ExecContext(t.ctx,
		`INSERT INTO recurring_attempts (recurring_id, period, n, payment_id, status, renewed, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		a.ConsentID, a.Period.Unix(), a.N, a.PaymentID, string(a.Status), a.Renewed, a.CreatedAt.Unix())
	if err != nil {
		return 0, mapErr(err)
	}
	return res.LastInsertId()
}

func (t *coreTx) SaveAttempt(a core.ChargeAttempt) error {
	_, err := t.q.ExecContext(t.ctx, `UPDATE recurring_attempts SET payment_id = ?, status = ?, renewed = ? WHERE id = ?`,
		a.PaymentID, string(a.Status), a.Renewed, a.ID)
	return mapErr(err)
}

func (t *coreTx) AttemptByPayment(paymentID int64) (core.ChargeAttempt, error) {
	return scanAttempt(t.q.QueryRowContext(t.ctx,
		"SELECT "+attemptCols+" FROM recurring_attempts WHERE payment_id = ? AND payment_id <> 0", paymentID))
}

func (t *coreTx) LastAttempt(consentID int64, period time.Time) (core.ChargeAttempt, error) {
	return scanAttempt(t.q.QueryRowContext(t.ctx,
		"SELECT "+attemptCols+" FROM recurring_attempts WHERE recurring_id = ? AND period = ? ORDER BY n DESC LIMIT 1",
		consentID, period.Unix()))
}

func (t *coreTx) PendingAttempts() ([]core.ChargeAttempt, error) {
	rows, err := t.q.QueryContext(t.ctx, "SELECT "+attemptCols+" FROM recurring_attempts WHERE status = 'pending' OR (status = 'paid' AND renewed = 0) ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []core.ChargeAttempt
	for rows.Next() {
		a, err := scanAttempt(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (t *coreTx) RevokedWithMethod() ([]core.Consent, error) {
	rows, err := t.q.QueryContext(t.ctx, "SELECT "+consentCols+" FROM recurring WHERE status = 'revoked' AND method_enc <> '' ORDER BY id")
	if err != nil {
		return nil, err
	}
	return scanConsents(rows)
}

func (t *coreTx) OldOffers(before time.Time) ([]core.ConsentOffer, error) {
	rows, err := t.q.QueryContext(t.ctx,
		`SELECT payment_id, user_id, tariff_id, days, amount, terms, trial, created_at FROM recurring_offers WHERE created_at < ? ORDER BY payment_id`,
		before.Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []core.ConsentOffer
	for rows.Next() {
		var o core.ConsentOffer
		var created int64
		if err := rows.Scan(&o.PaymentID, &o.UserID, &o.TariffID, &o.Days, &o.Amount, &o.Terms, &o.Trial, &created); err != nil {
			return nil, err
		}
		o.CreatedAt = time.Unix(created, 0).UTC()
		out = append(out, o)
	}
	return out, rows.Err()
}

func (t *coreTx) ConsentByRef(gateway, refHash string) (core.Consent, error) {
	if refHash == "" {
		return core.Consent{}, core.ErrNotFound
	}
	return scanConsent(t.q.QueryRowContext(t.ctx,
		"SELECT "+consentCols+" FROM recurring WHERE gateway = ? AND ref_hash = ? ORDER BY id DESC LIMIT 1", gateway, refHash))
}
