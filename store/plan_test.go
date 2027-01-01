package store

import (
	"context"
	"strings"
	"testing"
)

// planOf это план запроса на схеме после всех миграций, без статистики, как в работе.
func planOf(t *testing.T, query string, args ...any) string {
	t.Helper()
	rows, err := openTest(t).R.QueryContext(context.Background(), "EXPLAIN QUERY PLAN "+query, args...)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var plan strings.Builder
	for rows.Next() {
		var id, parent, unused int
		var detail string
		if err := rows.Scan(&id, &parent, &unused, &detail); err != nil {
			t.Fatal(err)
		}
		plan.WriteString(detail + "\n")
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return plan.String()
}

// «Друзья» открываются часто: цифры приглашений берут друзей по индексу пригласившего и покупки каждого друга
// по индексу журнала денег, а не обходят всех абонентов и весь журнал.
func TestRefStatsPlanUsesIndex(t *testing.T) {
	plan := planOf(t, refStatsSQL, 1)
	for _, w := range []string{"SEARCH users USING COVERING INDEX users_referrer", "SEARCH u USING COVERING INDEX users_referrer",
		"SEARCH l USING INDEX ledger_user"} {
		if !strings.Contains(plan, w) {
			t.Errorf("в плане нет %q", w)
		}
	}
	for _, bad := range []string{"SCAN users", "SCAN u", "SCAN l"} {
		if strings.Contains(plan, bad) {
			t.Errorf("в плане полный обход %q", bad)
		}
	}
	if t.Failed() {
		t.Log(plan)
	}
}

// Зависшие задачи ищутся на каждом проходе очереди, раз в секунду: запрос читает только невыполненные старше часа,
// а не всю очередь с выполненными.
func TestStuckTasksPlanUsesIndex(t *testing.T) {
	plan := planOf(t, stuckTasksSQL, "a", "b", 1)
	if !strings.Contains(plan, "SEARCH outbox USING INDEX outbox_open") || strings.Contains(plan, "SCAN") || strings.Contains(plan, "TEMP B-TREE") {
		t.Fatalf("поиск зависших задач без индекса:\n%s", plan)
	}
}

// Задачи берутся сразу в порядке очереди: срочные раньше массовых, без сортировки всего хвоста.
func TestDueTasksPlanUsesIndex(t *testing.T) {
	plan := planOf(t, dueTasksSQL, 1, 50)
	if !strings.Contains(plan, "SEARCH outbox USING INDEX outbox_due (bulk=? AND next_at<?)") || strings.Contains(plan, "TEMP B-TREE") {
		t.Fatalf("очередь без индекса:\n%s", plan)
	}
}
