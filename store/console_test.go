package store

import (
	"context"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Поиск абонентов идёт по индексам: начало ника по users_username, номер по первичному ключу и tg_id.
func TestSearchUsersUsesIndex(t *testing.T) {
	ctx := context.Background()
	s := NewCoreStore(openTest(t))
	for _, tc := range []struct {
		q    core.UserSearch
		want []string
	}{
		{core.UserSearch{NickPrefix: "an_%"}, []string{"INDEX users_username"}},
		{core.UserSearch{ID: 48213}, []string{"INTEGER PRIMARY KEY", "tg_id"}},
	} {
		query, args := searchUsersSQL(tc.q, 8)
		rows, err := s.db.R.QueryContext(ctx, "EXPLAIN QUERY PLAN "+query, args...)
		if err != nil {
			t.Fatal(err)
		}
		var plan string
		for rows.Next() {
			var id, parent, unused int
			var detail string
			if err := rows.Scan(&id, &parent, &unused, &detail); err != nil {
				t.Fatal(err)
			}
			plan += detail + "\n"
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		rows.Close()
		for _, w := range tc.want {
			if !strings.Contains(plan, w) {
				t.Errorf("%+v: в плане нет %q:\n%s", tc.q, w, plan)
			}
		}
	}
}
