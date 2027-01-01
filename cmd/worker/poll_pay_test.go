package main

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/settings"
)

// В режиме опроса оплата звёздами зачисляется до того, как следующий getUpdates подтвердит её обновление, так же,
// как вебхук зачисляет её до ответа Telegram.
func TestPollCreditsStarsBeforeConfirm(t *testing.T) {
	const payer = 7001
	var mu sync.Mutex
	var a *app
	var userID, paymentID, stars int64
	balance := int64(-1) // баланс абонента в момент подтверждения обновления 10
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if !strings.HasSuffix(r.URL.Path, "/getUpdates") {
			_, _ = w.Write([]byte(`{"ok":true,"result":true}`))
			return
		}
		var req struct{ Offset int64 }
		_ = json.Unmarshal(body, &req)
		mu.Lock()
		cur, uid, pid, amount := a, userID, paymentID, stars
		mu.Unlock()
		if req.Offset <= 10 {
			_, _ = w.Write([]byte(`{"ok":true,"result":[{"update_id":10,"message":{"message_id":5,"from":{"id":` + itoa(payer) +
				`},"chat":{"id":` + itoa(payer) + `,"type":"private"},"successful_payment":{"currency":"XTR","total_amount":` + itoa(amount) +
				`,"invoice_payload":"p:` + itoa(pid) + `","telegram_payment_charge_id":"ch-poll"}}}]}`))
			return
		}
		u, err := cur.core.User(r.Context(), uid)
		mu.Lock()
		if balance < 0 && err == nil {
			balance = u.Balance
		}
		mu.Unlock()
		time.Sleep(20 * time.Millisecond)
		_, _ = w.Write([]byte(`{"ok":true,"result":[]}`))
	}))
	defer srv.Close()

	env := Env{
		BotToken: "123456:secret-bot-token", OwnerID: 1, PublicURL: "https://bot.example.com",
		PanelURL: "http://127.0.0.1:1", PanelToken: "secret-panel-token",
		SecretKey: settings.NewKey(), DBPath: filepath.Join(t.TempDir(), "w.db"), TelegramURL: srv.URL,
	}
	built, err := build(env, slog.NewTextHandler(io.Discard, nil))
	if err != nil {
		t.Fatal(err)
	}
	defer built.db.Close()
	for k, v := range map[string]string{"bot.polling": "true", "stars.enabled": "true"} {
		if err := built.cfg.Set(k, v); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	u, err := built.core.Register(ctx, payer, "payer", "ru")
	if err != nil {
		t.Fatal(err)
	}
	p, inv, err := built.core.CreatePayment(ctx, u.ID, "stars", 30000)
	if err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	a, userID, paymentID, stars = built, u.ID, p.ID, inv.ExtAmount
	mu.Unlock()

	var wg sync.WaitGroup
	defer func() { cancel(); wg.Wait() }()
	built.tg.pollCtx, built.tg.pollRun = ctx, wg.Go
	built.tg.startPoll()
	deadline := time.Now().Add(5 * time.Second)
	for {
		mu.Lock()
		got := balance
		mu.Unlock()
		if got >= 0 {
			if got != 30000 {
				t.Fatalf("обновление с оплатой подтверждено до зачисления: баланс %d, ждали 30000", got)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("опрос не дошёл до следующего getUpdates")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }
