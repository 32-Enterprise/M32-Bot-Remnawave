package bot

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/tg"
)

// Бот отвечает ядру о группе уведомлений: название, темы и свои права в ней по getChat и getChatMember.
func TestGroupInfo(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	e.api.chat = tg.Chat{ID: chat, Type: "supergroup", Title: "Админы", IsForum: true}
	e.api.full = tg.ChatMember{Status: "administrator", CanManageTopics: true, CanPinMessages: true}
	info, err := e.b.GroupInfo(ctx, chat)
	want := core.GroupInfo{Title: "Админы", Forum: true, Rights: core.ChatRights{Status: "administrator", ManageTopics: true, PinMessages: true}}
	if err != nil || info != want {
		t.Fatalf("группа: %+v %v", info, err)
	}
	if e.api.memberOf != botID {
		t.Errorf("права спросили у %d, а не у бота %d", e.api.memberOf, botID)
	}
	// Создателю чата Telegram прав не перечисляет: ему можно всё.
	e.api.full = tg.ChatMember{Status: "creator"}
	if info, _ := e.b.GroupInfo(ctx, chat); !info.Rights.ManageTopics || !info.Rights.DeleteMessages || !info.Rights.PinMessages {
		t.Errorf("создатель: %+v", info.Rights)
	}
	e.api.chatErr = &tg.Error{Code: 400, Description: "Bad Request: chat not found"}
	if _, err := e.b.GroupInfo(ctx, chat); err == nil {
		t.Error("сбой getChat проглочен")
	}
}

func TestProbeTopic(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	if err := e.b.ProbeTopic(ctx, chat, 103, core.TopicPayments); err != nil {
		t.Fatal(err)
	}
	calls := e.api.take()
	if len(calls) != 1 || calls[0].chat != chat || calls[0].thread != 103 || !strings.Contains(calls[0].text, "Платежи") {
		t.Fatalf("пробное сообщение: %s", render(calls))
	}
	e.api.sendErr = &tg.Error{Code: 400, Description: "Bad Request: message thread not found"}
	if err := e.b.ProbeTopic(ctx, chat, 103, core.TopicPayments); !errors.Is(err, core.ErrTopicGone) {
		t.Errorf("удалённая тема: %v", err)
	}
	e.api.sendErr = &tg.Error{Code: 429, Description: "Too Many Requests"}
	if err := e.b.ProbeTopic(ctx, chat, 103, core.TopicPayments); err == nil || errors.Is(err, core.ErrTopicGone) {
		t.Errorf("сбой Telegram: %v", err)
	}
}

func TestCreateTopic(t *testing.T) {
	e := newEnv(t)
	id, err := e.b.CreateTopic(context.Background(), chat, core.TopicTrials)
	calls := e.api.take()
	if err != nil || id == 0 || len(calls) != 1 || calls[0].method != "topic" || calls[0].text != "🎁 Пробные" || int64(calls[0].msg) != id {
		t.Fatalf("тема: %d %v %s", id, err, render(calls))
	}
}
