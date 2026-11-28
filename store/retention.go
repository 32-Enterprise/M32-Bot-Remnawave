package store

import (
	"context"
	"time"
)

func (s *CoreStore) DeviceNames(ctx context.Context, userID int64) (map[string]string, error) {
	return (&coreTx{ctx: ctx, q: s.db.R}).DeviceNames(userID)
}

func (t *coreTx) DeviceNames(userID int64) (map[string]string, error) {
	rows, err := t.q.QueryContext(t.ctx, "SELECT hwid, name FROM device_names WHERE user_id = ?", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var hwid, name string
		if err := rows.Scan(&hwid, &name); err != nil {
			return nil, err
		}
		out[hwid] = name
	}
	return out, rows.Err()
}

func (t *coreTx) SetDeviceName(userID int64, hwid, name string, at time.Time) error {
	_, err := t.q.ExecContext(t.ctx,
		`INSERT INTO device_names (user_id, hwid, name, updated_at) VALUES (?, ?, ?, ?)
		 ON CONFLICT (user_id, hwid) DO UPDATE SET name = excluded.name, updated_at = excluded.updated_at`,
		userID, hwid, name, at.Unix())
	return mapErr(err)
}

func (t *coreTx) DeleteDeviceNames(userID int64, hwid string) error {
	var err error
	if hwid == "" {
		_, err = t.q.ExecContext(t.ctx, "DELETE FROM device_names WHERE user_id = ?", userID)
	} else {
		_, err = t.q.ExecContext(t.ctx, "DELETE FROM device_names WHERE user_id = ? AND hwid = ?", userID, hwid)
	}
	return err
}
