package panel

import (
	"testing"
	"time"
)

func TestReplaysFirstForgetAndExpiry(t *testing.T) {
	r := &replays{}
	now := time.Unix(1000, 0)
	if !r.first("a", now) || r.first("a", now.Add(time.Minute)) {
		t.Fatal("повтор внутри окна должен отклоняться")
	}
	r.forget("a")
	if !r.first("a", now.Add(time.Minute)) {
		t.Fatal("после forget подпись принимается снова (событие не обработалось)")
	}
	if !r.first("a", now.Add(time.Minute+replayKeep)) {
		t.Fatal("после срока подпись забыта")
	}
}

func TestReplaysBounded(t *testing.T) {
	r := &replays{}
	now := time.Unix(1000, 0)
	for i := range maxReplays + 50 {
		r.first(string(rune('a'+i%26))+time.Duration(i).String(), now)
	}
	if len(r.seen) > maxReplays {
		t.Fatalf("память не ограничена: %d", len(r.seen))
	}
}
