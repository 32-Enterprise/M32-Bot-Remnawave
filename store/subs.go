package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/32-Enterprise/worker/core"
)

const subCols = `id, user_id, tariff_id, period_days, price, trial, panel_uuid, sub_url,
	expires_at, auto_renew, status, created_at, updated_at,
	next_tariff_id, next_days, next_price, extra_traffic_bytes, extra_devices,
	next_buy_id, extra_traffic_until, imported, own_username, own_traffic_bytes, own_devices, own_reset, own_squads,
	grace_until, grace_ended_at, grace_squads, grace_squads_kept,
	next_gift, extra_devices_until, after_tariff_id, after_days, paid_days, paid_price`

func (s *CoreStore) SubByUser(ctx context.Context, userID int64) (core.Subscription, error) {
	return (&coreTx{ctx: ctx, q: s.db.R}).SubByUser(userID)
}

func (t *coreTx) Sub(id int64) (core.Subscription, error) {
	sub, err := scanSub(t.q.QueryRowContext(t.ctx, "SELECT "+subCols+" FROM subscriptions WHERE id = ?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return sub, core.ErrNotFound
	}
	return sub, err
}

func (t *coreTx) SubByUser(userID int64) (core.Subscription, error) {
	sub, err := scanSub(t.q.QueryRowContext(t.ctx, "SELECT "+subCols+" FROM subscriptions WHERE user_id = ?", userID))
	if errors.Is(err, sql.ErrNoRows) {
		return sub, core.ErrNotFound
	}
	return sub, err
}

func (t *coreTx) PanelNameTaken(name string, subID int64) (bool, error) {
	var yes bool
	err := t.q.QueryRowContext(t.ctx, "SELECT EXISTS (SELECT 1 FROM subscriptions WHERE own_username = ? AND id <> ?)", name, subID).Scan(&yes)
	return yes, err
}

func (t *coreTx) SubByPanel(ref string) (core.Subscription, error) {
	if ref == "" {
		return core.Subscription{}, core.ErrNotFound
	}
	sub, err := scanSub(t.q.QueryRowContext(t.ctx, "SELECT "+subCols+" FROM subscriptions WHERE panel_uuid = ?", ref))
	if errors.Is(err, sql.ErrNoRows) {
		return sub, core.ErrNotFound
	}
	return sub, err
}

// SaveSub создаёт подписку (ID == 0) или обновляет её. Вторая подписка того же абонента даёт ErrDuplicate.
func (t *coreTx) SaveSub(s core.Subscription) (int64, error) {
	if s.ID == 0 {
		res, err := t.q.ExecContext(t.ctx,
			`INSERT INTO subscriptions (user_id, tariff_id, period_days, price, trial, panel_uuid, sub_url,
				expires_at, auto_renew, status, created_at, updated_at,
				next_tariff_id, next_days, next_price, extra_traffic_bytes, extra_devices,
				next_buy_id, extra_traffic_until, imported, own_username, own_traffic_bytes, own_devices, own_reset, own_squads, grace_until, grace_ended_at, grace_squads, grace_squads_kept,
				next_gift, extra_devices_until, after_tariff_id, after_days, paid_days, paid_price)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			s.UserID, nullID(s.TariffID), s.PeriodDays, s.Price, s.Trial, s.PanelUUID, s.SubURL,
			s.ExpiresAt.Unix(), s.AutoRenew, string(s.Status), s.CreatedAt.Unix(), s.UpdatedAt.Unix(),
			s.NextTariffID, s.NextDays, s.NextPrice, s.ExtraTrafficBytes, s.ExtraDevices,
			s.NextBuyID, zeroUnix(s.ExtraTrafficUntil), s.Imported, s.Own.Username, s.Own.TrafficBytes, s.Own.Devices, s.Own.Reset, squadsJSON(s.Own.Squads),
			zeroUnix(s.GraceUntil), zeroUnix(s.GraceEndedAt), squadsJSON(s.GraceSquads), s.GraceSquadsKept,
			s.NextGift, zeroUnix(s.ExtraDevicesUntil), s.AfterTariffID, s.AfterDays, s.PaidDays, s.PaidPrice)
		if err != nil {
			return 0, mapErr(err)
		}
		return res.LastInsertId()
	}
	res, err := t.q.ExecContext(t.ctx,
		`UPDATE subscriptions SET tariff_id = ?, period_days = ?, price = ?, trial = ?, panel_uuid = ?, sub_url = ?,
			expires_at = ?, auto_renew = ?, status = ?, updated_at = ?,
			next_tariff_id = ?, next_days = ?, next_price = ?, extra_traffic_bytes = ?, extra_devices = ?,
			next_buy_id = ?, extra_traffic_until = ?, imported = ?, own_username = ?, own_traffic_bytes = ?, own_devices = ?, own_reset = ?, own_squads = ?,
			grace_until = ?, grace_ended_at = ?, grace_squads = ?, grace_squads_kept = ?,
			next_gift = ?, extra_devices_until = ?, after_tariff_id = ?, after_days = ?, paid_days = ?, paid_price = ?
		 WHERE id = ?`,
		nullID(s.TariffID), s.PeriodDays, s.Price, s.Trial, s.PanelUUID, s.SubURL,
		s.ExpiresAt.Unix(), s.AutoRenew, string(s.Status), s.UpdatedAt.Unix(),
		s.NextTariffID, s.NextDays, s.NextPrice, s.ExtraTrafficBytes, s.ExtraDevices,
		s.NextBuyID, zeroUnix(s.ExtraTrafficUntil), s.Imported, s.Own.Username, s.Own.TrafficBytes, s.Own.Devices, s.Own.Reset, squadsJSON(s.Own.Squads),
		zeroUnix(s.GraceUntil), zeroUnix(s.GraceEndedAt), squadsJSON(s.GraceSquads), s.GraceSquadsKept,
		s.NextGift, zeroUnix(s.ExtraDevicesUntil), s.AfterTariffID, s.AfterDays, s.PaidDays, s.PaidPrice, s.ID)
	if err != nil {
		return 0, mapErr(err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return 0, core.ErrNotFound
	}
	return s.ID, nil
}

func (t *coreTx) ActiveSubsUntil(until time.Time) ([]core.Subscription, error) {
	rows, err := t.q.QueryContext(t.ctx,
		"SELECT "+subCols+" FROM subscriptions WHERE status = 'active' AND expires_at <= ? ORDER BY id", until.Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []core.Subscription
	for rows.Next() {
		s, err := scanSub(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (t *coreTx) ActiveSubsOfTariff(tariffID int64) ([]core.Subscription, error) {
	rows, err := t.q.QueryContext(t.ctx,
		"SELECT "+subCols+" FROM subscriptions WHERE status = 'active' AND tariff_id = ? ORDER BY id", tariffID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []core.Subscription
	for rows.Next() {
		s, err := scanSub(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (t *coreTx) ActiveTrialSubs() ([]core.Subscription, error) {
	rows, err := t.q.QueryContext(t.ctx,
		"SELECT "+subCols+" FROM subscriptions WHERE status = 'active' AND trial = 1 ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []core.Subscription
	for rows.Next() {
		s, err := scanSub(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (t *coreTx) ExtraTrafficEnded(until time.Time) ([]core.Subscription, error) {
	rows, err := t.q.QueryContext(t.ctx,
		"SELECT "+subCols+" FROM subscriptions WHERE status = 'active' AND extra_traffic_bytes > 0 AND extra_traffic_until <= ? ORDER BY id", until.Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []core.Subscription
	for rows.Next() {
		s, err := scanSub(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// ExtraDevicesEnded отдаёт активные подписки, у которых докупленные устройства закончились раньше конца подписки.
func (t *coreTx) ExtraDevicesEnded(until time.Time) ([]core.Subscription, error) {
	rows, err := t.q.QueryContext(t.ctx,
		"SELECT "+subCols+" FROM subscriptions WHERE status = 'active' AND extra_devices > 0 AND extra_devices_until > 0 AND extra_devices_until <= ? ORDER BY id", until.Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []core.Subscription
	for rows.Next() {
		s, err := scanSub(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (t *coreTx) SetTrialUsed(userID int64) error {
	res, err := t.q.ExecContext(t.ctx, "UPDATE users SET trial_used = 1 WHERE id = ?", userID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return core.ErrNotFound
	}
	return nil
}

func scanSub(r scanner) (core.Subscription, error) {
	var s core.Subscription
	var tariff sql.NullInt64
	var status string
	var expires, created, updated int64
	var ownSquads, graceSquads string
	var extraUntil, graceUntil, graceEnded, devicesUntil int64
	err := r.Scan(&s.ID, &s.UserID, &tariff, &s.PeriodDays, &s.Price, &s.Trial, &s.PanelUUID, &s.SubURL,
		&expires, &s.AutoRenew, &status, &created, &updated,
		&s.NextTariffID, &s.NextDays, &s.NextPrice, &s.ExtraTrafficBytes, &s.ExtraDevices,
		&s.NextBuyID, &extraUntil, &s.Imported, &s.Own.Username, &s.Own.TrafficBytes, &s.Own.Devices, &s.Own.Reset, &ownSquads, &graceUntil, &graceEnded, &graceSquads, &s.GraceSquadsKept,
		&s.NextGift, &devicesUntil, &s.AfterTariffID, &s.AfterDays, &s.PaidDays, &s.PaidPrice)
	if err != nil {
		return s, err
	}
	s.TariffID = tariff.Int64
	s.Status = core.SubStatus(status)
	s.ExpiresAt = time.Unix(expires, 0).UTC()
	s.CreatedAt = time.Unix(created, 0).UTC()
	s.UpdatedAt = time.Unix(updated, 0).UTC()
	if extraUntil != 0 {
		s.ExtraTrafficUntil = time.Unix(extraUntil, 0).UTC()
	}
	if devicesUntil != 0 {
		s.ExtraDevicesUntil = time.Unix(devicesUntil, 0).UTC()
	}
	if graceUntil != 0 {
		s.GraceUntil = time.Unix(graceUntil, 0).UTC()
	}
	if graceEnded != 0 {
		s.GraceEndedAt = time.Unix(graceEnded, 0).UTC()
	}
	if err := json.Unmarshal([]byte(ownSquads), &s.Own.Squads); err != nil {
		return s, err
	}
	if err := json.Unmarshal([]byte(graceSquads), &s.GraceSquads); err != nil {
		return s, err
	}
	return s, nil
}

// zeroUnix пишет время секундами, пустое время нулём (колонка NOT NULL DEFAULT 0).
func zeroUnix(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.Unix()
}

// squadsJSON пишет сквады строкой JSON. Ошибки быть не может: срез строк всегда кодируется.
func squadsJSON(s []string) string {
	b, _ := json.Marshal(nonNil(s))
	return string(b)
}
