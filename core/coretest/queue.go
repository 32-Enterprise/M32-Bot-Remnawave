package coretest

import (
	"cmp"
	"context"
	"slices"
	"sort"
	"time"

	"github.com/32-Enterprise/worker/core"
)

func (s *Store) SubsInPanel(_ context.Context) ([]core.Subscription, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []core.Subscription
	for _, sub := range s.st.subs {
		if sub.PanelUUID != "" {
			out = append(out, sub)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (s *Store) DueTasks(_ context.Context, now time.Time, limit int) ([]core.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var due []taskRow
	for _, r := range s.st.tasks {
		if !r.done && !r.nextAt.After(now) {
			due = append(due, r)
		}
	}
	// Порядок как в SQLite: массовые после остальных, дальше по сроку в секундах и номеру.
	slices.SortStableFunc(due, func(a, b taskRow) int {
		if a.bulk != b.bulk {
			if b.bulk {
				return -1
			}
			return 1
		}
		return cmp.Or(cmp.Compare(a.nextAt.Unix(), b.nextAt.Unix()), cmp.Compare(a.ID, b.ID))
	})
	var out []core.Task
	for _, r := range due[:min(limit, len(due))] {
		t := r.Task
		t.Payload = slices.Clone(t.Payload)
		out = append(out, t)
	}
	return out, nil
}

func (s *Store) row(id int64) *taskRow {
	for i := range s.st.tasks {
		if s.st.tasks[i].ID == id {
			return &s.st.tasks[i]
		}
	}
	return nil
}

// TaskDone и TaskFailed, как запись в SQLite, отказывают с оборванным ctx.
func (s *Store) TaskDone(ctx context.Context, id int64, at time.Time) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if r := s.row(id); r != nil {
		r.done, r.doneAt = true, at
		return nil
	}
	return core.ErrNotFound
}

func (s *Store) TaskFailed(ctx context.Context, id int64, attempts int, next time.Time, lastErr string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r := s.row(id)
	if r == nil {
		return core.ErrNotFound
	}
	r.Attempts, r.nextAt, r.lastErr = attempts, next, lastErr
	return nil
}

func (s *Store) StuckTasks(_ context.Context, before time.Time) ([]core.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []core.Task
	for _, r := range s.st.tasks {
		if !r.alerted && r.stuck(before) {
			out = append(out, r.Task)
		}
	}
	slices.SortStableFunc(out, func(a, b core.Task) int { return cmp.Compare(a.CreatedAt.Unix(), b.CreatedAt.Unix()) })
	return out, nil
}

func (t *tx) MarkAlerted(ids []int64) error {
	for i := range t.st.tasks {
		if slices.Contains(ids, t.st.tasks[i].ID) {
			t.st.tasks[i].alerted = true
		}
	}
	return nil
}

// PruneTasks сравнивает по секундам, как SQLite.
func (t *tx) PruneTasks(before time.Time) error {
	t.st.tasks = slices.DeleteFunc(t.st.tasks, func(r taskRow) bool { return r.done && r.doneAt.Unix() < before.Unix() })
	return nil
}
