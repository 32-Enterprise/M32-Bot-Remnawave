package bot

import (
	"context"
	"fmt"
	"io"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/tg"
)

// holdBackups это хранилище бэкапов, у которого чтение после «Да» ждёт, пока его отпустят: переезд идёт долго.
type holdBackups struct {
	armed   atomic.Bool
	reading chan struct{}
	hold    chan struct{}
}

func (h *holdBackups) Save(r io.Reader) (string, error) {
	_, err := io.Copy(io.Discard, r)
	return "backup-1", err
}

func (h *holdBackups) Read(core.MigSource, string) (core.MigBundle, error) {
	if h.armed.Load() {
		h.reading <- struct{}{}
		<-h.hold
	}
	return core.MigBundle{}, nil
}

func (h *holdBackups) Remove(string) error      { return nil }
func (h *holdBackups) Names() ([]string, error) { return nil, nil }

// answered говорит, что бот ответил Telegram на оплату Stars.
func (f *fakeAPI) answered() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, c := range f.calls {
		if c.method == "precheckout" {
			return true
		}
	}
	return false
}

// Переезд после «Да» идёт в фоне: пока он читает бэкап, у кнопок уже «Импорт идёт, итог придёт сюда», а бот
// отвечает и тем, чьи обновления идут в одной очереди с владельцем.
func TestBotImportYesKeepsQueue(t *testing.T) {
	ctx := context.Background()
	hb := &holdBackups{reading: make(chan struct{}), hold: make(chan struct{})}
	e := newEnvWith(t, func(d *core.Deps) { d.BotBackups = hb })
	p, err := e.c.RequestBotImport(ctx, e.c.ConsoleActor(), core.MigBedolaga, strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	hb.armed.Store(true)
	run, stop := context.WithCancel(ctx)
	defer stop()
	in := make(chan tg.Update)
	go e.b.Run(run, in)
	in <- tg.Update{UpdateID: 1, CallbackQuery: &tg.CallbackQuery{ID: "yes", From: tg.User{ID: owner},
		Message: &tg.Message{MessageID: 101, Chat: tg.Chat{ID: owner, Type: "private"}}, Data: fmt.Sprintf("cf:%d:y", p.ID)}}
	<-hb.reading
	// Абонент 9 в одной очереди с владельцем: ответа на оплату Stars Telegram ждёт 10 секунд.
	in <- tg.Update{UpdateID: 2, PreCheckoutQuery: &tg.PreCheckoutQuery{ID: "pc", From: tg.User{ID: 9}, Currency: "XTR",
		TotalAmount: 100, InvoicePayload: "x"}}
	for wait := time.Now().Add(5 * time.Second); !e.api.answered(); time.Sleep(time.Millisecond) {
		if time.Now().After(wait) {
			close(hb.hold)
			t.Fatal("пока идёт переезд, оплата абонента из очереди владельца без ответа")
		}
	}
	if got := render(e.api.take()); !strings.Contains(got, "⏳ Импорт идёт, итог придёт сюда") {
		t.Errorf("у кнопок нет ответа, что переезд идёт:\n%s", got)
	}
	close(hb.hold)
	e.c.Settle()
}
