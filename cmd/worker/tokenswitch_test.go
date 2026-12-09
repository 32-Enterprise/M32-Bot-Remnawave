package main

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

type tgRecorder struct {
	mu    sync.Mutex
	paths []string
	body  []string
}

func (r *tgRecorder) handler(w http.ResponseWriter, req *http.Request) {
	b, _ := io.ReadAll(req.Body)
	r.mu.Lock()
	r.paths = append(r.paths, req.URL.Path)
	r.body = append(r.body, string(b))
	r.mu.Unlock()
	switch {
	case strings.HasSuffix(req.URL.Path, "/getMe"):
		name := "oldbot"
		if strings.Contains(req.URL.Path, "new") {
			name = "newbot"
		}
		_, _ = w.Write([]byte(`{"ok":true,"result":{"id":1,"is_bot":true,"first_name":"Бот ` + name + `","username":"` + name + `"}}`))
	case strings.HasSuffix(req.URL.Path, "/getUpdates"):
		time.Sleep(20 * time.Millisecond)
		_, _ = w.Write([]byte(`{"ok":true,"result":[]}`))
	default:
		_, _ = w.Write([]byte(`{"ok":true,"result":true}`))
	}
}

func (r *tgRecorder) has(sub string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, p := range r.paths {
		if strings.Contains(p, sub) {
			return true
		}
	}
	return false
}

func newSwitchTelegram(t *testing.T, polling bool) (*telegram, *tgRecorder, *string) {
	rec := &tgRecorder{}
	srv := httptest.NewServer(http.HandlerFunc(rec.handler))
	t.Cleanup(srv.Close)
	token := "1:old"
	tl := newTelegram(func() string { return token }, srv.URL, "https://w.example", func() bool { return polling },
		slog.New(slog.NewTextHandler(io.Discard, nil)))
	tl.known = token
	return tl, rec, &token
}

// Смена токена в режиме вебхука: вебхук снят у старого бота, имя перечитано новым токеном.
func TestTokenChangedWebhookMode(t *testing.T) {
	tl, rec, token := newSwitchTelegram(t, false)
	var title string
	tl.title = func(s string) { title = s }
	*token = "2:new"
	tl.TokenChanged(context.Background(), "2:new")
	if title != "Бот newbot" {
		t.Errorf("имя бота для названия сервиса не перечитано: %q", title)
	}
	if !rec.has("/bot1:old/deleteWebhook") {
		t.Errorf("вебхук у старого бота не снят: %v", rec.paths)
	}
	if !rec.has("/bot2:new/getMe") || tl.botName() != "newbot" {
		t.Errorf("имя не перечитано: %v %q", rec.paths, tl.botName())
	}
	if tl.known != "2:new" {
		t.Errorf("известный токен: %q", tl.known)
	}
}

// В режиме опроса вебхук не ставится и не снимается, а цикл опроса идёт заново на новом токене.
func TestTokenChangedPollingRestartsLoop(t *testing.T) {
	tl, rec, token := newSwitchTelegram(t, true)
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	t.Cleanup(func() { cancel(); wg.Wait() })
	tl.pollCtx, tl.pollRun = ctx, wg.Go
	tl.startPoll()
	deadline := time.Now().Add(3 * time.Second)
	for !rec.has("/bot1:old/getUpdates") && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	*token = "2:new"
	tl.TokenChanged(ctx, "2:new")
	for !rec.has("/bot2:new/getUpdates") && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if !rec.has("/bot2:new/getUpdates") {
		t.Fatalf("опрос не перешёл на новый токен: %v", rec.paths)
	}
	if rec.has("deleteWebhook") || rec.has("setWebhook") {
		t.Errorf("в режиме опроса вебхук трогать нельзя: %v", rec.paths)
	}
	if tl.botName() != "newbot" {
		t.Errorf("имя: %q", tl.botName())
	}
}

// SetWebhook в режиме опроса ничего не ставит.
func TestTokenAPISkipsWebhookWhenPolling(t *testing.T) {
	tl, rec, _ := newSwitchTelegram(t, true)
	api := tokenAPI{t: tl, base: tl.client.BaseURL}
	if err := api.SetWebhook(context.Background(), "2:new"); err != nil || len(rec.paths) != 0 {
		t.Fatalf("%v %v", err, rec.paths)
	}
}
