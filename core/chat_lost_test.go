package core_test

import (
	"context"
	"errors"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// lostNotices считает сообщения владельцу о том, что бота нет в группе.
func lostNotices(e *env) int {
	n := 0
	for _, a := range e.notes.ToOwner {
		if a.Key == "admin.chat_lost" {
			n++
		}
	}
	return n
}

// Бота убрали из привязанной группы: группа отвязана, как владельцем, запись в журнале без админа, владелец один раз
// получает сообщение в личку. Другая группа и повтор сигнала ничего не меняют.
func TestChatLost(t *testing.T) {
	ctx := context.Background()
	if err := chatEnv(t, nil, false).c.ChatLost(ctx, -100); err != nil {
		t.Errorf("без группы: %v", err)
	}
	e := chatEnv(t, nil, true)
	for _, other := range []int64{-200, 0} {
		if err := e.c.ChatLost(ctx, other); err != nil {
			t.Fatal(err)
		}
		if ch, err := e.c.AdminChat(ctx); err != nil || ch.ChatID != -100 {
			t.Fatalf("группа %d отвязала свою: %+v %v", other, ch, err)
		}
	}
	audits := len(e.st.Audit())
	if err := e.c.ChatLost(ctx, -100); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.AdminChat(ctx); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("группа осталась: %v", err)
	}
	last := lastAction(e)
	if len(e.st.Audit()) != audits+1 || last.Action != "chat.unbind" || last.Target != "-100" || last.AdminTg != 0 ||
		last.Details["reason"] != "bot_removed" {
		t.Errorf("журнал: %+v", last)
	}
	if err := e.c.ChatLost(ctx, -100); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	if n := lostNotices(e); n != 1 {
		t.Fatalf("сообщений владельцу %d, ждали одно: %+v", n, e.notes.ToOwner)
	}
	if n := len(e.notes.ToOwner); e.notes.ToOwner[n-1].Vars["chat"] != "-100" {
		t.Errorf("группа в сообщении: %+v", e.notes.ToOwner[n-1])
	}
	if len(e.st.Audit()) != audits+1 {
		t.Errorf("повтор сигнала записан в журнал: %+v", e.st.Audit()[audits:])
	}
}

// Код привязки, который владелец взял до того, как бота убрали из группы, остаётся рабочим: владелец мог как раз
// переносить уведомления в новую группу.
func TestChatLostKeepsCode(t *testing.T) {
	ctx := context.Background()
	e := chatEnv(t, nil, true)
	code, err := e.c.NewChatCode(ctx, core.AsActor(owner))
	if err != nil {
		t.Fatal(err)
	}
	if err := e.c.ChatLost(ctx, -100); err != nil {
		t.Fatal(err)
	}
	if err := e.c.BindChat(ctx, core.AsActor(owner), -300, code); err != nil {
		t.Fatalf("код после потери группы: %v", err)
	}
	if ch, err := e.c.AdminChat(ctx); err != nil || ch.ChatID != -300 {
		t.Fatalf("новая группа: %+v %v", ch, err)
	}
}
