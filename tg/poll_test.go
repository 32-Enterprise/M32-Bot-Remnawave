package tg

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestPoll(t *testing.T) {
	var mu sync.Mutex
	var offsets []int64
	var calls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		var req struct{ Offset int64 }
		_ = json.Unmarshal(b, &req)
		mu.Lock()
		calls++
		n := calls
		offsets = append(offsets, req.Offset)
		mu.Unlock()
		switch n {
		case 1: // ошибка, клиент должен сделать паузу и продолжить
			w.WriteHeader(500)
			_, _ = w.Write([]byte(`{"ok":false,"error_code":500,"description":"oops"}`))
		case 2:
			_, _ = w.Write([]byte(`{"ok":true,"result":[{"update_id":10},{"update_id":11}]}`))
		case 3:
			_, _ = w.Write([]byte(`{"ok":true,"result":[{"update_id":12}]}`))
		default:
			<-r.Context().Done()
		}
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var slept []time.Duration
	c := newTestClient(srv)
	c.Sleep = func(_ context.Context, d time.Duration) error {
		slept = append(slept, d)
		return nil
	}
	out := make(chan Update, 10)
	done := make(chan error, 1)
	go func() { done <- Poll(ctx, c, out, nil) }()

	for _, want := range []int64{10, 11, 12} {
		select {
		case u := <-out:
			if u.UpdateID != want {
				t.Fatalf("update_id %d, ждали %d", u.UpdateID, want)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("обновление не пришло")
		}
	}
	cancel()
	select {
	case err := <-done:
		if err != context.Canceled {
			t.Fatalf("err=%v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Poll не вышел по ctx")
	}
	mu.Lock()
	defer mu.Unlock()
	if len(slept) != 1 || slept[0] != pollPause {
		t.Fatalf("паузы %v", slept)
	}
	if len(offsets) < 3 || offsets[0] != 0 || offsets[1] != 0 || offsets[2] != 12 {
		t.Fatalf("offset %v", offsets)
	}
}

func TestPollStopsOnFullOut(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"ok":true,"result":[{"update_id":1},{"update_id":2}]}`))
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	if err := Poll(ctx, newTestClient(srv), make(chan Update), nil); err == nil {
		t.Fatal("ждали ошибку ctx")
	}
}

// Срочное обновление (оплата) обрабатывается до того, как следующий getUpdates его подтвердит. Ошибка обработки
// оставляет его неподтверждённым: после паузы Telegram отдаёт его снова, а обычное обновление за ним не уходит
// в канал дважды.
func TestPollUrgentBeforeConfirm(t *testing.T) {
	var mu sync.Mutex
	var offsets []int64
	var log []string // что видел опрос по порядку: getUpdates с offset и срочная обработка
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		var req struct{ Offset int64 }
		_ = json.Unmarshal(b, &req)
		mu.Lock()
		offsets = append(offsets, req.Offset)
		log = append(log, "get "+strconv.FormatInt(req.Offset, 10))
		mu.Unlock()
		if req.Offset <= 10 {
			_, _ = w.Write([]byte(`{"ok":true,"result":[{"update_id":10},{"update_id":11}]}`))
			return
		}
		<-r.Context().Done()
	}))
	defer srv.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := newTestClient(srv)
	c.Sleep = func(context.Context, time.Duration) error { return nil }
	tries := 0
	urgent := func(_ context.Context, u Update) (bool, error) {
		if u.UpdateID != 10 {
			return false, nil
		}
		mu.Lock()
		defer mu.Unlock()
		tries++
		log = append(log, "urgent")
		if tries == 1 {
			return true, errors.New("база занята")
		}
		return true, nil
	}
	out := make(chan Update, 10)
	done := make(chan error, 1)
	go func() { done <- Poll(ctx, c, out, urgent) }()
	select {
	case u := <-out:
		if u.UpdateID != 11 {
			t.Fatalf("в канал ушло %d, ждали 11", u.UpdateID)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("обычное обновление не пришло")
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		mu.Lock()
		n := len(offsets)
		mu.Unlock()
		if n >= 3 || time.Now().After(deadline) {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	<-done
	select {
	case u := <-out:
		t.Fatalf("обновление %d ушло в канал второй раз", u.UpdateID)
	default:
	}
	mu.Lock()
	defer mu.Unlock()
	if want := "get 0,urgent,get 0,urgent,get 12"; strings.Join(log, ",") != want {
		t.Fatalf("порядок %q, ждали %q", strings.Join(log, ","), want)
	}
}
