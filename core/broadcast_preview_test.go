package core_test

import (
	"context"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Владелец перед «Да» получает рассылку целиком, как её увидят абоненты: весь текст, кнопку и ссылку.
func TestBroadcastStartShowsWholeMessage(t *testing.T) {
	ctx := context.Background()
	e := newBcEnv(t)
	helperWith(t, e.env, 50, core.PermBroadcast)
	text := strings.Repeat("Плановые работы на серверах. ", 10) + `<a href="https://example.com/renew">обновите подписку</a>`
	b, err := e.c.CreateBroadcast(ctx, core.AsActor(50), core.Broadcast{Segment: core.SegAll, Text: text,
		ButtonText: "Продлить", ButtonURL: "https://example.com/pay"})

	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.StartBroadcast(ctx, core.AsActor(50), b.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.ProcessDue(ctx); err != nil {
		t.Fatal(err)
	}
	var got *core.ConfirmTask
	for i, cf := range e.notes.ToConfirm {
		if cf.Kind == "broadcast_start" {
			got = &e.notes.ToConfirm[i]
		}
	}
	if got == nil {
		t.Fatalf("владелец не получил заявку: %+v", e.notes.ToConfirm)
	}
	want := core.Preview{Text: text, ButtonText: "Продлить", ButtonURL: "https://example.com/pay"}
	if got.Preview == nil || *got.Preview != want {
		t.Fatalf("владелец видит не ту рассылку: %+v", got.Preview)
	}
	if d := got.Vars["details"]; !strings.Contains(d, "https://example.com/pay") || !strings.Contains(d, "Продлить") {
		t.Fatalf("в заявке нет кнопки и ссылки: %s", d)
	}
}
