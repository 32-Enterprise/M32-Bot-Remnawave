package bot

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/store"
	"github.com/32-Enterprise/worker/tg"
)

// Группа ответила 429: проход очереди не ждёт retry_after внутри запроса. Синхронизация пробного с панелью
// и подтверждение входа уходят в том же проходе, событие группы ждёт срока, который назвал Telegram.
func TestGroup429DoesNotHoldQueue(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	u := e.start(t)
	e.bind(t, chat)
	if err := e.c.SetOwnerPassword(ctx, "correct horse battery"); err != nil {
		t.Fatal(err)
	}
	e.sync(t)
	var mu sync.Mutex
	var sent []int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var p struct {
			ChatID int64 `json:"chat_id"`
		}
		_ = json.Unmarshal(body, &p)
		if p.ChatID == chat {
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"ok":false,"error_code":429,"description":"Too Many Requests: retry after 30","parameters":{"retry_after":30}}`))
			return
		}
		mu.Lock()
		sent = append(sent, p.ChatID)
		mu.Unlock()
		_, _ = w.Write([]byte(`{"ok":true,"result":{"message_id":7,"chat":{"id":` + itoa(p.ChatID) + `}}}`))
	}))
	defer srv.Close()
	e.b.api = &tg.Client{Token: "1:test", BaseURL: srv.URL, Now: e.clock.Now,
		Sleep: func(_ context.Context, d time.Duration) error { e.clock.Add(d); return nil }}
	if _, err := e.c.Trial(ctx, u.ID); err != nil { // событие «пробный» в группу, за ним синхронизация
		t.Fatal(err)
	}
	if _, err := e.c.LoginStart(ctx, owner, "correct horse battery", core.LoginInfo{IP: "203.0.113.5", Agent: "test"}); err != nil {
		t.Fatal(err)
	}
	start := e.clock.Now()
	e.sync(t)
	if moved := e.clock.Now().Sub(start); moved >= 5*time.Second {
		t.Fatalf("проход ждал retry_after группы: часы ушли на %v", moved)
	}
	in := store.NewInspector(store.NewCoreStore(e.db))
	if n, err := in.Pending(ctx, core.KindPanelSync); err != nil || n != 0 {
		t.Fatalf("синхронизация пробного осталась в очереди: %d %v", n, err)
	}
	mu.Lock()
	confirmed := slices.Contains(sent, owner)
	mu.Unlock()
	if !confirmed {
		t.Fatal("подтверждение входа не ушло в этом проходе")
	}
	due := func(after time.Duration) bool {
		t.Helper()
		tasks, err := store.NewCoreStore(e.db).DueTasks(ctx, start.Add(after), 50)
		if err != nil {
			t.Fatal(err)
		}
		return slices.ContainsFunc(tasks, func(task core.Task) bool { return task.Kind == core.KindNotifyAdmin })
	}
	if due(29 * time.Second) {
		t.Fatal("событие группы повторится раньше retry_after")
	}
	if !due(30 * time.Second) {
		t.Fatal("событие группы не повторится после retry_after")
	}
}
