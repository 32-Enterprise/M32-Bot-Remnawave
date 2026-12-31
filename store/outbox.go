package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Enqueue кладёт задачу в очередь в той же транзакции, что и изменение, ради которого она появилась.
func (t *coreTx) Enqueue(kind string, payload []byte, at time.Time) (int64, error) {
	res, err := t.q.ExecContext(t.ctx,
		"INSERT INTO outbox (kind, payload, next_at, created_at) VALUES (?, ?, ?, ?)",
		kind, string(payload), at.Unix(), at.Unix())
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (t *coreTx) EnqueueBulk(kind string, payload []byte, at time.Time) error {
	_, err := t.q.ExecContext(t.ctx,
		"INSERT INTO outbox (kind, payload, next_at, created_at, bulk) VALUES (?, ?, ?, ?, 1)",
		kind, string(payload), at.Unix(), at.Unix())
	return err
}

// AddNotice отмечает уведомление. Если такое уже было, возвращает false и ничего не меняет.
func (t *coreTx) AddNotice(userID int64, kind, ref string, at time.Time) (bool, error) {
	_, err := t.q.ExecContext(t.ctx,
		"INSERT INTO notices (user_id, kind, ref, sent_at) VALUES (?, ?, ?, ?)", userID, kind, ref, at.Unix())
	if err == nil {
		return true, nil
	}
	if errors.Is(mapErr(err), core.ErrDuplicate) {
		return false, nil
	}
	return false, err
}

const taskCols = `id, kind, payload, attempts, created_at`

func scanTasks(rows *sql.Rows) ([]core.Task, error) {
	defer rows.Close()
	var out []core.Task
	for rows.Next() {
		var t core.Task
		var payload string
		var created int64
		if err := rows.Scan(&t.ID, &t.Kind, &payload, &t.Attempts, &created); err != nil {
			return nil, err
		}
		t.Payload = []byte(payload)
		t.CreatedAt = time.Unix(created, 0).UTC()
		out = append(out, t)
	}
	return out, rows.Err()
}

// dueTasksSQL берёт массовые задачи (bulk) после всех остальных. Условие bulk IN (0, 1) верно всегда: с ним SQLite
// ищет срок в индексе outbox_due по каждому из двух значений и отдаёт строки уже по порядку, без сортировки хвоста.
const dueTasksSQL = "SELECT " + taskCols + ` FROM outbox
	WHERE done_at IS NULL AND bulk IN (0, 1) AND next_at <= ? ORDER BY bulk, next_at, id LIMIT ?`

func (s *CoreStore) DueTasks(ctx context.Context, now time.Time, limit int) ([]core.Task, error) {
	rows, err := s.db.R.QueryContext(ctx, dueTasksSQL, now.Unix(), limit)
	if err != nil {
		return nil, err
	}
	return scanTasks(rows)
}

func (s *CoreStore) TaskDone(ctx context.Context, id int64, at time.Time) error {
	_, err := s.db.W.ExecContext(ctx, "UPDATE outbox SET done_at = ?, last_error = '' WHERE id = ?", at.Unix(), id)
	return err
}

func (s *CoreStore) TaskFailed(ctx context.Context, id int64, attempts int, next time.Time, lastErr string) error {
	_, err := s.db.W.ExecContext(ctx,
		"UPDATE outbox SET attempts = ?, next_at = ?, last_error = ? WHERE id = ?", attempts, next.Unix(), lastErr, id)
	return err
}

// stuckTasksSQL ищет зависшие задачи по индексу outbox_open. Порядок по created_at, а не по id: с ним SQLite берёт
// индекс, а не обходит всю таблицу. Массовая задача без попыток не зависла: до неё ещё не дошла очередь.
const stuckTasksSQL = "SELECT " + taskCols + ` FROM outbox
	WHERE done_at IS NULL AND alerted = 0 AND kind NOT IN (?, ?) AND created_at < ?
	  AND (bulk = 0 OR attempts > 0) ORDER BY created_at, id`

func (s *CoreStore) StuckTasks(ctx context.Context, before time.Time) ([]core.Task, error) {
	rows, err := s.db.R.QueryContext(ctx, stuckTasksSQL, core.KindNotifyAdmin, core.KindNotifyOwner, before.Unix())
	if err != nil {
		return nil, err
	}
	return scanTasks(rows)
}

func (s *CoreStore) SubsInPanel(ctx context.Context) ([]core.Subscription, error) {
	rows, err := s.db.R.QueryContext(ctx, "SELECT "+subCols+" FROM subscriptions WHERE panel_uuid <> '' ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []core.Subscription
	for rows.Next() {
		sub, err := scanSub(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, sub)
	}
	return out, rows.Err()
}

func (t *coreTx) MarkAlerted(ids []int64) error {
	for _, id := range ids {
		if _, err := t.q.ExecContext(t.ctx, "UPDATE outbox SET alerted = 1 WHERE id = ?", id); err != nil {
			return err
		}
	}
	return nil
}

func (t *coreTx) PruneTasks(before time.Time) error {
	_, err := t.q.ExecContext(t.ctx, "DELETE FROM outbox WHERE done_at < ?", before.Unix())
	return err
}
