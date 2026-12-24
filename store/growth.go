package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/32-Enterprise/worker/core"
)

const giftCols = `id, buyer_id, tariff_id, days, price, code_hash, req_key, created_at, expires_at, claimed_by, claimed_at, refunded_at`

func scanGift(row interface{ Scan(...any) error }) (core.Gift, error) {
	var g core.Gift
	var created, expires int64
	var claimedBy, claimedAt, refundedAt sql.NullInt64
	err := row.Scan(&g.ID, &g.BuyerID, &g.TariffID, &g.Days, &g.Price, &g.CodeHash, &g.ReqKey, &created, &expires,
		&claimedBy, &claimedAt, &refundedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return g, core.ErrNotFound
	}
	if err != nil {
		return g, err
	}
	g.CreatedAt, g.ExpiresAt = time.Unix(created, 0).UTC(), time.Unix(expires, 0).UTC()
	g.ClaimedBy = claimedBy.Int64
	if claimedAt.Valid {
		g.ClaimedAt = time.Unix(claimedAt.Int64, 0).UTC()
	}
	if refundedAt.Valid {
		g.RefundedAt = time.Unix(refundedAt.Int64, 0).UTC()
	}
	return g, nil
}

func (t *coreTx) CreateGift(g core.Gift) (int64, error) {
	res, err := t.q.ExecContext(t.ctx,
		`INSERT INTO gifts (buyer_id, tariff_id, days, price, code_hash, req_key, created_at, expires_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		g.BuyerID, g.TariffID, g.Days, g.Price, g.CodeHash, g.ReqKey, g.CreatedAt.Unix(), g.ExpiresAt.Unix())
	if err != nil {
		return 0, mapErr(err)
	}
	return res.LastInsertId()
}

func (t *coreTx) GiftByHash(hash []byte) (core.Gift, error) {
	return scanGift(t.q.QueryRowContext(t.ctx, "SELECT "+giftCols+" FROM gifts WHERE code_hash = ?", hash))
}

func (t *coreTx) GiftByID(id int64) (core.Gift, error) {
	return scanGift(t.q.QueryRowContext(t.ctx, "SELECT "+giftCols+" FROM gifts WHERE id = ?", id))
}

func (t *coreTx) OpenGifts(buyerID int64) ([]core.Gift, error) {
	rows, err := t.q.QueryContext(t.ctx, "SELECT "+giftCols+` FROM gifts WHERE buyer_id = ? AND claimed_by IS NULL AND refunded_at IS NULL ORDER BY id DESC`, buyerID)
	if err != nil {
		return nil, err
	}
	return scanGifts(rows)
}

func (t *coreTx) ClaimGiftRow(id, userID int64, at time.Time) (bool, error) {
	res, err := t.q.ExecContext(t.ctx,
		`UPDATE gifts SET claimed_by = ?, claimed_at = ? WHERE id = ? AND claimed_by IS NULL AND refunded_at IS NULL`,
		userID, at.Unix(), id)
	return changed(res, err)
}

func (t *coreTx) RefundGiftRow(id int64, at time.Time) (bool, error) {
	res, err := t.q.ExecContext(t.ctx,
		`UPDATE gifts SET refunded_at = ? WHERE id = ? AND claimed_by IS NULL AND refunded_at IS NULL`, at.Unix(), id)
	return changed(res, err)
}

func (t *coreTx) DueGifts(before time.Time, limit int) ([]core.Gift, error) {
	rows, err := t.q.QueryContext(t.ctx,
		"SELECT "+giftCols+` FROM gifts WHERE claimed_by IS NULL AND refunded_at IS NULL AND expires_at <= ? ORDER BY expires_at, id LIMIT ?`,
		before.Unix(), limit)
	if err != nil {
		return nil, err
	}
	return scanGifts(rows)
}

func scanGifts(rows *sql.Rows) ([]core.Gift, error) {
	defer rows.Close()
	var out []core.Gift
	for rows.Next() {
		g, err := scanGift(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func (s *CoreStore) GiftsByBuyer(ctx context.Context, buyerID int64, limit int) ([]core.Gift, error) {
	rows, err := s.db.R.QueryContext(ctx,
		"SELECT "+giftCols+" FROM gifts WHERE buyer_id = ? ORDER BY id DESC LIMIT ?", buyerID, limit)
	if err != nil {
		return nil, err
	}
	return scanGifts(rows)
}

const campaignCols = `id, code, name, partner_percent, active, created_at`

func scanCampaign(row interface{ Scan(...any) error }) (core.Campaign, error) {
	var c core.Campaign
	var created int64
	err := row.Scan(&c.ID, &c.Code, &c.Name, &c.PartnerPercent, &c.Active, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return c, core.ErrNotFound
	}
	c.CreatedAt = time.Unix(created, 0).UTC()
	return c, err
}

// PruneLimits удаляет счётчики попыток с этим началом ключа, окно которых кончилось раньше before.
func (t *coreTx) PruneLimits(prefix string, before time.Time) error {
	like := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(prefix) + "%"
	_, err := t.q.ExecContext(t.ctx, `DELETE FROM login_fails WHERE key LIKE ? ESCAPE '\' AND until < ?`, like, before.Unix())
	return err
}

// SaveCampaign создаёт кампанию или меняет её имя, долю и признак «включена». Код после создания не меняется:
// по нему уже раздали ссылки.
func (t *coreTx) SaveCampaign(c core.Campaign) (int64, error) {
	if c.ID == 0 {
		res, err := t.q.ExecContext(t.ctx,
			`INSERT INTO campaigns (code, name, partner_percent, active, created_at) VALUES (?, ?, ?, ?, ?)`,
			c.Code, c.Name, c.PartnerPercent, c.Active, c.CreatedAt.Unix())
		if err != nil {
			return 0, mapErr(err)
		}
		return res.LastInsertId()
	}
	res, err := t.q.ExecContext(t.ctx, `UPDATE campaigns SET name = ?, partner_percent = ?, active = ? WHERE id = ?`,
		c.Name, c.PartnerPercent, c.Active, c.ID)
	if err != nil {
		return 0, mapErr(err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return 0, core.ErrNotFound
	}
	return c.ID, nil
}

func (t *coreTx) CampaignByCode(code string) (core.Campaign, error) {
	return scanCampaign(t.q.QueryRowContext(t.ctx, "SELECT "+campaignCols+" FROM campaigns WHERE code = ?", code))
}

func (t *coreTx) PinCampaign(userID, campaignID int64) error {
	_, err := t.q.ExecContext(t.ctx, `UPDATE users SET campaign_id = ? WHERE id = ? AND campaign_id IS NULL`, campaignID, userID)
	return mapErr(err)
}

func (t *coreTx) AddCampaignHit(campaignID, day int64) error {
	_, err := t.q.ExecContext(t.ctx,
		`INSERT INTO campaign_hits (campaign_id, day, hits) VALUES (?, ?, 1)
		 ON CONFLICT (campaign_id, day) DO UPDATE SET hits = hits + 1`, campaignID, day)
	return mapErr(err)
}

func (s *CoreStore) UserCampaign(ctx context.Context, userID int64) (core.Campaign, error) {
	return scanCampaign(s.db.R.QueryRowContext(ctx,
		"SELECT "+campaignCols+" FROM campaigns WHERE id = (SELECT campaign_id FROM users WHERE id = ?)", userID))
}

func (s *CoreStore) Campaigns(ctx context.Context) ([]core.Campaign, error) {
	rows, err := s.db.R.QueryContext(ctx, "SELECT "+campaignCols+" FROM campaigns ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []core.Campaign
	for rows.Next() {
		c, err := scanCampaign(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *CoreStore) CampaignByID(ctx context.Context, id int64) (core.Campaign, error) {
	return scanCampaign(s.db.R.QueryRowContext(ctx, "SELECT "+campaignCols+" FROM campaigns WHERE id = ?", id))
}

// CampaignCounts считает цифры кампании запросом по периоду: счётчиков отдельно нет, поэтому они не расходятся с платежами.
func (s *CoreStore) CampaignCounts(ctx context.Context, q core.CampaignQuery) (core.CampaignCounts, error) {
	var d core.CampaignCounts
	from, to := q.From.Unix(), q.To.Unix()
	fromDay, toDay := (from+int64(q.OffsetSec))/86400, (to+int64(q.OffsetSec)+86399)/86400
	id := q.CampaignID
	for _, c := range []struct {
		dst   []any
		query string
		args  []any
	}{
		{[]any{&d.Hits}, `SELECT COALESCE(SUM(hits), 0) FROM campaign_hits WHERE campaign_id = ? AND day >= ? AND day < ?`,
			[]any{id, fromDay, toDay}},
		{[]any{&d.New}, `SELECT COUNT(*) FROM users WHERE campaign_id = ? AND created_at >= ? AND created_at < ?`,
			[]any{id, from, to}},
		{[]any{&d.Trials}, `SELECT COUNT(*) FROM subscriptions s JOIN users u ON u.id = s.user_id
			WHERE u.campaign_id = ? AND u.trial_used = 1 AND s.created_at >= ? AND s.created_at < ?`, []any{id, from, to}},
		{[]any{&d.Payments, &d.Gross}, `SELECT COUNT(*), COALESCE(SUM(p.amount), 0) FROM payments p JOIN users u ON u.id = p.user_id
			WHERE u.campaign_id = ? AND p.status IN ('paid', 'refunded') AND p.paid_at >= ? AND p.paid_at < ?`, []any{id, from, to}},
		{[]any{&d.Refunded}, `SELECT COALESCE(SUM(p.amount), 0) FROM payments p JOIN users u ON u.id = p.user_id
			WHERE u.campaign_id = ? AND p.status = 'refunded'
			  AND COALESCE(p.refunded_at, p.paid_at) >= ? AND COALESCE(p.refunded_at, p.paid_at) < ?`, []any{id, from, to}},
	} {
		if err := s.db.R.QueryRowContext(ctx, c.query, c.args...).Scan(c.dst...); err != nil {
			return d, err
		}
	}
	return d, nil
}

// PayFunnel считает показатели оплат на момент now. Неудачная покупка это недостача, после которой за сутки не пришла
// оплата. Пока с недостачи не прошли сутки, она «ещё может оплатить», а не неудача. Отметка «buy_short» ставится ядром.
func (s *CoreStore) PayFunnel(ctx context.Context, from, to, now time.Time) (core.PayFunnel, error) {
	var d core.PayFunnel
	f, t, n := from.Unix(), to.Unix(), now.Unix()
	const unpaid = `AND NOT EXISTS (SELECT 1 FROM payments p WHERE p.user_id = n.user_id AND p.status IN ('paid', 'refunded')
			AND p.paid_at >= n.sent_at AND p.paid_at < n.sent_at + 86400)`
	for _, c := range []struct {
		dst   []any
		query string
	}{
		{[]any{&d.Created, &d.Paid}, `SELECT COUNT(*), COALESCE(SUM(status IN ('paid', 'refunded')), 0) FROM payments
			WHERE created_at >= ?1 AND created_at < ?2`},
		{[]any{&d.Refunds, &d.RefundSum}, `SELECT COUNT(*), COALESCE(SUM(amount), 0) FROM payments WHERE status = 'refunded'
			AND COALESCE(refunded_at, paid_at) >= ?1 AND COALESCE(refunded_at, paid_at) < ?2`},
		{[]any{&d.Failed}, `SELECT COUNT(*) FROM notices n WHERE n.kind = 'buy_short' AND n.sent_at >= ?1 AND n.sent_at < ?2
			AND n.sent_at <= ?3 - 86400 ` + unpaid},
		{[]any{&d.Pending}, `SELECT COUNT(*) FROM notices n WHERE n.kind = 'buy_short' AND n.sent_at >= ?1 AND n.sent_at < ?2
			AND n.sent_at > ?3 - 86400 ` + unpaid},
	} {
		if err := s.db.R.QueryRowContext(ctx, c.query, f, t, n).Scan(c.dst...); err != nil {
			return d, err
		}
	}
	return d, nil
}
