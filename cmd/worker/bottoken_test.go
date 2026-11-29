package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/settings"
)

// signedInitData подписывает данные Mini App токеном бота.
func signedInitData(token string, now time.Time) string {
	fields := map[string]string{"auth_date": strconv.FormatInt(now.Unix(), 10), "user": `{"id":77,"language_code":"ru"}`}
	keys := make([]string, 0, len(fields))
	for k := range fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var parts []string
	for _, k := range keys {
		parts = append(parts, k+"="+fields[k])
	}
	km := hmac.New(sha256.New, []byte("WebAppData"))
	km.Write([]byte(token))
	m := hmac.New(sha256.New, km.Sum(nil))
	m.Write([]byte(strings.Join(parts, "\n")))
	v := url.Values{}
	for k, val := range fields {
		v.Set(k, val)
	}
	v.Set("hash", hex.EncodeToString(m.Sum(nil)))
	return v.Encode()
}

// Токен, сохранённый в настройках, главнее токена из окружения: им ходит клиент Telegram и по нему проверяются
// данные Mini App, без перезапуска.
func TestBotTokenSettingOverridesEnv(t *testing.T) {
	var mu sync.Mutex
	var paths []string
	tgSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		paths = append(paths, r.URL.Path)
		mu.Unlock()
		_, _ = w.Write([]byte(`{"ok":true,"result":{"id":1,"is_bot":true,"username":"workerbot"}}`))
	}))
	defer tgSrv.Close()
	const oldTok, newTok = "123456:old-bot-token", "654321:new-bot-token"
	env := Env{
		BotToken: oldTok, OwnerID: 1, PublicURL: "https://bot.example.com",
		PanelURL: "http://127.0.0.1:1", PanelToken: "secret-panel-token",
		SecretKey: settings.NewKey(), DBPath: filepath.Join(t.TempDir(), "w.db"), TelegramURL: tgSrv.URL,
	}
	a, err := build(env, slog.NewTextHandler(io.Discard, nil))
	if err != nil {
		t.Fatal(err)
	}
	defer a.db.Close()

	login := func(token string) int {
		body, _ := jsonBody(map[string]string{"init_data": signedInitData(token, time.Now())})
		r := httptest.NewRequest("POST", "/api/app/session/tg", strings.NewReader(body))
		r.RemoteAddr = "203.0.113.9:4000"
		r.Header.Set("X-Worker", "1")
		r.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		a.handler.ServeHTTP(rec, r)
		return rec.Code
	}
	if code := login(oldTok); code != 200 {
		t.Fatalf("токен из окружения: код %d", code)
	}
	if _, err := a.tg.client.GetMe(t.Context()); err != nil {
		t.Fatal(err)
	}

	if err := a.cfg.SetSecret("bot.token", newTok); err != nil {
		t.Fatal(err)
	}
	if code := login(oldTok); code != 401 {
		t.Fatalf("данные со старым токеном приняты: код %d", code)
	}
	if code := login(newTok); code != 200 {
		t.Fatalf("данные с новым токеном: код %d", code)
	}
	if _, err := a.tg.client.GetMe(t.Context()); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(paths) != 2 || paths[0] != "/bot"+oldTok+"/getMe" || paths[1] != "/bot"+newTok+"/getMe" {
		t.Fatalf("клиент Telegram ходил так: %v", paths)
	}
}

func jsonBody(m map[string]string) (string, error) {
	v, err := json.Marshal(m)
	return string(v), err
}
