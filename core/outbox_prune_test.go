package core_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Часовая уборка стирает задачи, выполненные больше 30 дней назад. Выполненные недавно и невыполненные, сколько бы
// они ни ждали, остаются.
func TestDoneTasksPruned(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	put := func(body string) {
		t.Helper()
		err := e.st.Tx(ctx, func(tx core.Tx) error {
			_, err := tx.Enqueue(core.KindNotifyUser, []byte(body), e.clock.Now())
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	done := func(body string) {
		t.Helper()
		for _, task := range e.st.Tasks() {
			if string(task.Payload) == body {
				if err := e.st.TaskDone(ctx, task.ID, e.clock.Now()); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	left := func() []string {
		var out []string
		for _, task := range e.st.Tasks() {
			out = append(out, string(task.Payload))
		}
		return out
	}
	put(`{"n":"old"}`)
	put(`{"n":"waiting"}`)
	done(`{"n":"old"}`)
	e.clock.Add(24 * time.Hour)
	put(`{"n":"fresh"}`)
	done(`{"n":"fresh"}`)

	e.clock.Add(29 * 24 * time.Hour) // «old» выполнена ровно 30 дней назад
	if _, err := e.c.CleanCabinet(ctx); err != nil || len(left()) != 3 {
		t.Fatalf("через 30 дней: %v, остались %v", err, left())
	}
	e.clock.Add(time.Second)
	if _, err := e.c.CleanCabinet(ctx); err != nil {
		t.Fatal(err)
	}
	if got := left(); !slices.Equal(got, []string{`{"n":"waiting"}`, `{"n":"fresh"}`}) {
		t.Fatalf("после уборки остались %v", got)
	}
}
