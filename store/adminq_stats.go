package store

import (
	"context"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// maxStuckUsers это сколько абонентов зависших задач сводка показывает ссылками.
const maxStuckUsers = 20

func (s *CoreStore) StatsData(ctx context.Context, q core.StatsQuery) (core.StatsData, error) {
	d := core.StatsData{Paid: map[int64]map[string]int64{}, Refunded: map[int64]map[string]int64{}, Joins: map[int64]core.Join{}}
	from, to, off := q.From.Unix(), q.To.Unix(), q.OffsetSec
	sums := func(into map[int64]map[string]int64, query string, args ...any) error {
		rows, err := s.db.R.QueryContext(ctx, query, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var day, sum int64
			var gw string
			if err := rows.Scan(&day, &gw, &sum); err != nil {
				return err
			}
			if into[day] == nil {
				into[day] = map[string]int64{}
			}
			into[day][gw] = sum
		}
		return rows.Err()
	}
	if err := sums(d.Paid, `SELECT (paid_at + ?) / 86400, gateway, SUM(amount) FROM payments
		WHERE status IN ('paid', 'refunded') AND paid_at >= ? AND paid_at < ? GROUP BY 1, 2`, off, from, to); err != nil {
		return d, err
	}
	if err := sums(d.Refunded, `SELECT (COALESCE(refunded_at, paid_at) + ?) / 86400, gateway, SUM(amount) FROM payments
		WHERE status = 'refunded' AND COALESCE(refunded_at, paid_at) >= ? AND COALESCE(refunded_at, paid_at) < ? GROUP BY 1, 2`, off, from, to); err != nil {
		return d, err
	}
	one := func(dst *int, query string, args ...any) error {
		return s.db.R.QueryRowContext(ctx, query, args...).Scan(dst)
	}
	for _, c := range []struct {
		dst   *int
		query string
		args  []any
	}{
		{&d.NewUsers, "SELECT COUNT(*) FROM users WHERE created_at >= ? AND created_at < ?", []any{from, to}},
		{&d.Trials, `SELECT COUNT(*) FROM subscriptions s JOIN users u ON u.id = s.user_id
			WHERE u.trial_used = 1 AND s.created_at >= ? AND s.created_at < ?`, []any{from, to}},
		{&d.TrialsPaid, `SELECT COUNT(*) FROM subscriptions s JOIN users u ON u.id = s.user_id
			WHERE u.trial_used = 1 AND s.created_at >= ? AND s.created_at < ? AND EXISTS (SELECT 1 FROM payments p
			WHERE p.user_id = u.id AND p.status IN ('paid', 'refunded') AND p.paid_at >= s.created_at AND p.paid_at < ?)`, []any{from, to, to}},
		{&d.FirstPaid, `SELECT COUNT(*) FROM (SELECT MIN(paid_at) AS m FROM payments WHERE status IN ('paid', 'refunded') GROUP BY user_id)
			WHERE m >= ? AND m < ?`, []any{from, to}},
		{&d.PaidCount, "SELECT COUNT(*) FROM payments WHERE status IN ('paid', 'refunded') AND paid_at >= ? AND paid_at < ?", []any{from, to}},
		{&d.ActiveSubs, "SELECT COUNT(*) FROM subscriptions WHERE status = 'active' AND created_at <= ? AND expires_at > ?", []any{q.At.Unix(), q.At.Unix()}},
		{&d.UsersTotal, "SELECT COUNT(*) FROM users WHERE created_at < ?", []any{to}},
		{&d.Blocked, "SELECT COUNT(*) FROM users WHERE created_at < ? AND unreachable_at IS NOT NULL AND unreachable_at < ?", []any{to, to}},
	} {
		if err := one(c.dst, c.query, c.args...); err != nil {
			return d, err
		}
	}
	rows, err := s.db.R.QueryContext(ctx, `SELECT (created_at + ?) / 3600, COUNT(*), COUNT(connected_at) FROM users
		WHERE created_at >= ? AND created_at < ? GROUP BY 1`, off, from, to)
	if err != nil {
		return d, err
	}
	defer rows.Close()
	for rows.Next() {
		var hour int64
		var j core.Join
		if err := rows.Scan(&hour, &j.New, &j.Connected); err != nil {
			return d, err
		}
		d.Joins[hour] = j
	}
	if err := rows.Err(); err != nil {
		return d, err
	}
	if d.Sources, err = s.sources(ctx, from, to); err != nil {
		return d, err
	}
	st, err := s.Stuck(ctx, q.StuckBefore)
	d.StuckTasks, d.StuckUsers = st.Tasks, st.Users
	return d, err
}

// sources считает новых за [from, to) по источнику: кампания, приглашение без кампании или без метки.
func (s *CoreStore) sources(ctx context.Context, from, to int64) ([]core.Source, error) {
	rows, err := s.db.R.QueryContext(ctx, `SELECT COALESCE(u.campaign_id, 0), COALESCE(c.name, ''),
		u.campaign_id IS NULL AND COALESCE(u.referrer_id, 0) <> 0, COUNT(*), COUNT(u.connected_at),
		COALESCE(SUM(EXISTS (SELECT 1 FROM payments p WHERE p.user_id = u.id AND p.status IN ('paid', 'refunded')
			AND p.paid_at < ?2)), 0)
		FROM users u LEFT JOIN campaigns c ON c.id = u.campaign_id
		WHERE u.created_at >= ?1 AND u.created_at < ?2 GROUP BY 1, 2, 3`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []core.Source
	for rows.Next() {
		var src core.Source
		if err := rows.Scan(&src.CampaignID, &src.Name, &src.Referral, &src.New, &src.Connected, &src.Paid); err != nil {
			return nil, err
		}
		out = append(out, src)
	}
	return out, rows.Err()
}

func (s *CoreStore) Stuck(ctx context.Context, before time.Time) (core.Stuck, error) {
	var st core.Stuck
	err := s.db.R.QueryRowContext(ctx, `SELECT COUNT(*) FROM outbox WHERE done_at IS NULL AND created_at < ? AND kind NOT IN ('notify.admin', 'notify.owner')`,
		before.Unix()).Scan(&st.Tasks)
	if err != nil {
		return st, err
	}
	st.Users, err = s.stuckUsers(ctx, before)
	return st, err
}

// stuckUsers находит абонентов, у которых зависла задача: синхронизация или действие с панелью по подписке
// (отвязка, сброс устройств, перевыпуск ссылки), уведомление, письмо или отмена автоплатежа звёздами.
// У задач без подписки абонент берётся из поля user_id; у подтверждения админу его нет.
func (s *CoreStore) stuckUsers(ctx context.Context, before time.Time) ([]int64, error) {
	rows, err := s.db.R.QueryContext(ctx,
		`SELECT DISTINCT COALESCE(sub.user_id, json_extract(o.payload, '$.user_id'))
		 FROM outbox o LEFT JOIN subscriptions sub ON o.kind IN ('panel.sync_user', 'panel.op') AND sub.id = json_extract(o.payload, '$.sub_id')
		 WHERE o.done_at IS NULL AND o.created_at < ? AND o.kind IN ('panel.sync_user', 'panel.op', 'notify.user', 'notify.confirm', 'notify.mail', 'stars.cancel')
		   AND COALESCE(sub.user_id, json_extract(o.payload, '$.user_id')) IS NOT NULL
		 ORDER BY 1 LIMIT ?`, before.Unix(), maxStuckUsers)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}
