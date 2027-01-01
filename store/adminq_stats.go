package store

import (
	"context"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// maxStuckUsers это сколько абонентов зависших задач сводка показывает ссылками.
const maxStuckUsers = 20

// migratedSub это условие «подписка s перенесена из панели или из другого бота»: отметка переноса, а после покупки
// тарифа снимок лимитов панели, он остаётся. Смотрим сброс трафика (own_reset), он в снимке есть всегда: своё имя
// в панели (own_username) бывает и без переноса, у отвязавшего Telegram.
const migratedSub = `(s.imported = 1 OR s.own_reset <> '')`

// trialSub это условие «в этой подписке абонент взял пробный»: пробный взят, а подписка не перенесена.
const trialSub = `u.trial_used = 1 AND NOT ` + migratedSub

// newUser это условие «абонент u пришёл сам»: перенесённого без даты регистрации в источнике перенос заводит тем же
// моментом, что и его перенесённую подписку, такой в новые не входит.
const newUser = `NOT EXISTS (SELECT 1 FROM subscriptions s WHERE s.user_id = u.id AND ` + migratedSub + ` AND s.created_at <= u.created_at)`

// refundRows это возвраты зачисленных платежей за [?1, ?2), секунды. Возврат остатка (сумма платежа без частичных
// возвратов) идёт в день возврата, у старой записи без refunded_at в день оплаты. Частичные возвраты (их сумма) идут
// в день последнего из них, а если оплату зачислили позже, в день оплаты. Столбцы: id и user_id платежа, gateway,
// at, back (копейки).
const refundRows = `SELECT id, user_id, gateway, COALESCE(refunded_at, paid_at) AS at, amount - part_refunded AS back
	FROM payments WHERE status = 'refunded' AND paid_at IS NOT NULL
	  AND COALESCE(refunded_at, paid_at) >= ?1 AND COALESCE(refunded_at, paid_at) < ?2
	UNION ALL
	SELECT id, user_id, gateway, MAX(part_refunded_at, paid_at), part_refunded
	FROM payments WHERE status IN ('paid', 'refunded') AND paid_at IS NOT NULL AND part_refunded > 0
	  AND MAX(part_refunded_at, paid_at) >= ?1 AND MAX(part_refunded_at, paid_at) < ?2`

func (s *CoreStore) StatsData(ctx context.Context, q core.StatsQuery) (core.StatsData, error) {
	d := core.StatsData{Paid: map[int64]map[string]int64{}, Refunded: map[int64]map[string]int64{}}
	from, to := q.From.Unix(), q.To.Unix()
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
			into[day][gw] += sum
		}
		return rows.Err()
	}
	// Части периода с одним смещением пояса: у дней после перехода на летнее время и обратно смещение своё.
	for i, z := range q.Zones {
		start, end := z.From.Unix(), to
		if i+1 < len(q.Zones) {
			end = q.Zones[i+1].From.Unix()
		}
		if err := sums(d.Paid, `SELECT (paid_at + ?3) / ?4, gateway, SUM(amount) FROM payments
			WHERE status IN ('paid', 'refunded') AND paid_at >= ?1 AND paid_at < ?2 GROUP BY 1, 2`, start, end, z.OffsetSec, q.SlotSec()); err != nil {
			return d, err
		}
		if err := sums(d.Refunded, `SELECT (at + ?3) / ?4, gateway, SUM(back) FROM (`+refundRows+`) GROUP BY 1, 2`,
			start, end, z.OffsetSec, q.SlotSec()); err != nil {
			return d, err
		}
	}
	one := func(dst *int, query string, args ...any) error {
		return s.db.R.QueryRowContext(ctx, query, args...).Scan(dst)
	}
	for _, c := range []struct {
		dst   *int
		query string
		args  []any
	}{
		{&d.NewUsers, "SELECT COUNT(*) FROM users u WHERE u.created_at >= ? AND u.created_at < ? AND " + newUser, []any{from, to}},
		{&d.Trials, `SELECT COUNT(*) FROM subscriptions s JOIN users u ON u.id = s.user_id
			WHERE ` + trialSub + ` AND s.created_at >= ? AND s.created_at < ?`, []any{from, to}},
		{&d.TrialsPaid, `SELECT COUNT(*) FROM subscriptions s JOIN users u ON u.id = s.user_id
			WHERE ` + trialSub + ` AND s.created_at >= ? AND s.created_at < ? AND EXISTS (SELECT 1 FROM payments p
			WHERE p.user_id = u.id AND p.status IN ('paid', 'refunded') AND p.paid_at > s.created_at AND p.paid_at < ?)`, []any{from, to, to}},
		{&d.FirstPaid, `SELECT COUNT(*) FROM (SELECT MIN(paid_at) AS m FROM payments WHERE status IN ('paid', 'refunded') GROUP BY user_id)
			WHERE m >= ? AND m < ?`, []any{from, to}},
		{&d.PaidCount, "SELECT COUNT(*) FROM payments WHERE status IN ('paid', 'refunded') AND paid_at >= ? AND paid_at < ?", []any{from, to}},
		{&d.ActiveSubs, `SELECT COUNT(*) FROM subscriptions WHERE created_at <= ?1 AND expires_at > ?1
			AND (status = 'active' OR expires_at <= ?2)`, []any{q.At.Unix(), q.Now.Unix()}},
	} {
		if err := one(c.dst, c.query, c.args...); err != nil {
			return d, err
		}
	}
	st, err := s.Stuck(ctx, q.StuckBefore)
	d.StuckTasks, d.StuckUsers = st.Tasks, st.Users
	return d, err
}

func (s *CoreStore) Stuck(ctx context.Context, before time.Time) (core.Stuck, error) {
	var st core.Stuck
	kinds, err := s.stuckKinds(ctx, before)
	if err != nil {
		return st, err
	}
	users, err := s.stuckKindUsers(ctx, before)
	if err != nil {
		return st, err
	}
	for _, k := range kinds {
		k.Users = users[k.Kind]
		st.Tasks += k.Tasks
		st.Kinds = append(st.Kinds, k)
	}
	st.Users, err = s.stuckUsers(ctx, before)
	return st, err
}

// stuckKinds считает зависшие задачи по видам, виды по имени. Массовая задача без попыток не зависла, как в stuckTasksSQL.
func (s *CoreStore) stuckKinds(ctx context.Context, before time.Time) ([]core.StuckKind, error) {
	rows, err := s.db.R.QueryContext(ctx, `SELECT kind, COUNT(*) FROM outbox WHERE done_at IS NULL AND created_at < ?
		AND (bulk = 0 OR attempts > 0) AND kind NOT IN ('notify.admin', 'notify.owner') GROUP BY kind ORDER BY kind`, before.Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []core.StuckKind
	for rows.Next() {
		var k core.StuckKind
		if err := rows.Scan(&k.Kind, &k.Tasks); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

// stuckUserRows это абоненты зависших задач (столбцы kind и uid): синхронизация или действие с панелью по подписке
// (отвязка, сброс устройств, перевыпуск ссылки), уведомление, письмо или отмена автоплатежа звёздами. У задач без
// подписки абонент берётся из поля user_id; у подтверждения админу его нет. Параметр: граница created_at, секунды.
const stuckUserRows = `SELECT DISTINCT o.kind, COALESCE(sub.user_id, json_extract(o.payload, '$.user_id')) AS uid
	FROM outbox o LEFT JOIN subscriptions sub ON o.kind IN ('panel.sync_user', 'panel.op') AND sub.id = json_extract(o.payload, '$.sub_id')
	WHERE o.done_at IS NULL AND o.created_at < ? AND (o.bulk = 0 OR o.attempts > 0) AND o.kind IN ('panel.sync_user', 'panel.op', 'notify.user', 'notify.confirm', 'notify.mail', 'stars.cancel')
	  AND COALESCE(sub.user_id, json_extract(o.payload, '$.user_id')) IS NOT NULL`

// stuckUsers находит абонентов зависших задач всех видов: не больше maxStuckUsers с меньшими номерами.
func (s *CoreStore) stuckUsers(ctx context.Context, before time.Time) ([]int64, error) {
	rows, err := s.db.R.QueryContext(ctx, `SELECT DISTINCT uid FROM (`+stuckUserRows+`) ORDER BY 1 LIMIT ?`, before.Unix(), maxStuckUsers)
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

// stuckKindUsers находит абонентов зависших задач по видам: у вида не больше maxStuckUsers с меньшими номерами.
func (s *CoreStore) stuckKindUsers(ctx context.Context, before time.Time) (map[string][]int64, error) {
	rows, err := s.db.R.QueryContext(ctx, `SELECT kind, uid FROM (
		SELECT kind, uid, ROW_NUMBER() OVER (PARTITION BY kind ORDER BY uid) AS n FROM (`+stuckUserRows+`))
		WHERE n <= ? ORDER BY kind, uid`, before.Unix(), maxStuckUsers)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]int64{}
	for rows.Next() {
		var kind string
		var id int64
		if err := rows.Scan(&kind, &id); err != nil {
			return nil, err
		}
		out[kind] = append(out[kind], id)
	}
	return out, rows.Err()
}
