package bot

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/tg"
)

// lostGroupAPI это Telegram, у которого бота нет в группе chat: отправка туда получает err.
type lostGroupAPI struct {
	*fakeAPI
	err error
}

func (l lostGroupAPI) SendMessage(ctx context.Context, p tg.SendParams) (tg.Message, error) {
	if p.ChatID == chat {
		return tg.Message{}, l.err
	}
	return l.fakeAPI.SendMessage(ctx, p)
}

func (l lostGroupAPI) CopyMessage(ctx context.Context, to int64, thread int, from int64, msg, reply int) (int, error) {
	if to == chat {
		return 0, l.err
	}
	return l.fakeAPI.CopyMessage(ctx, to, thread, from, msg, reply)
}

func (l lostGroupAPI) CreateForumTopic(ctx context.Context, c int64, name string) (int, error) {
	if c == chat {
		return 0, l.err
	}
	return l.fakeAPI.CreateForumTopic(ctx, c, name)
}

// groupGone это ответы Telegram, когда бота убрали из группы или группы больше нет.
var groupGone = []*tg.Error{
	{Code: 403, Description: "Forbidden: bot was kicked from the supergroup chat"},
	{Code: 403, Description: "Forbidden: bot is not a member of the supergroup chat"},
	{Code: 400, Description: "Bad Request: chat not found"},
}

// lostNotices прогоняет очередь и считает сообщения владельцу о том, что бота нет в группе.
func (e *env) lostNotices(t *testing.T) int {
	t.Helper()
	e.sync(t)
	n := 0
	for _, c := range e.api.take() {
		if c.chat == owner && strings.Contains(c.text, "привяжите её заново") {
			n++
		}
	}
	return n
}

func (e *env) unbound(t *testing.T) {
	t.Helper()
	if ch, err := e.c.AdminChat(context.Background()); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("группа осталась привязанной: %+v %v", ch, err)
	}
}

// Бота убрали из привязанной группы: вопрос абонента идёт тем же путём, что без группы (контакт поддержки),
// группа отвязана, владелец один раз узнаёт об этом в личке.
func TestSupportGroupLostShowsContact(t *testing.T) {
	for _, gone := range groupGone {
		t.Run(gone.Description, func(t *testing.T) {
			e, _ := supportEnv(t)
			e.set(t, "support.contact", "@help")
			e.b.api = lostGroupAPI{fakeAPI: e.api, err: gone}
			e.text(t, userTg, "не работает")
			if got := render(e.api.take()); !strings.Contains(got, "@help") || strings.Contains(got, "E1006") {
				t.Fatalf("абонент не видит контакт поддержки: %s", got)
			}
			e.unbound(t)
			e.text(t, userTg, "так и не работает")
			if got := render(e.api.take()); !strings.Contains(got, "@help") || strings.Contains(got, "copy") {
				t.Fatalf("второй вопрос: %s", got)
			}
			if n := e.lostNotices(t); n != 1 {
				t.Fatalf("сообщений владельцу %d, ждали одно", n)
			}
		})
	}
}

// Без контакта в настройках абонент видит то же, что без группы: сообщение не отправлено.
func TestSupportGroupLostNoContact(t *testing.T) {
	e, _ := supportEnv(t)
	e.b.api = lostGroupAPI{fakeAPI: e.api, err: groupGone[0]}
	e.text(t, userTg, "не работает")
	if got := render(e.api.take()); !strings.Contains(got, "не отправлено") || strings.Contains(got, "E1006") {
		t.Fatalf("без контакта: %s", got)
	}
}

// Telegram сообщил, что бота убрали из привязанной группы: группа отвязана, владелец узнаёт один раз.
// Выход из чужой группы привязку не трогает.
func TestBotRemovedFromBoundGroup(t *testing.T) {
	e := newEnv(t)
	e.bind(t, chat)
	member := func(id int64, from, to string) {
		t.Helper()
		u := &tg.ChatMemberUpdated{Chat: tg.Chat{ID: id, Type: "supergroup"}, OldChatMember: tg.ChatMember{Status: from},
			NewChatMember: tg.ChatMember{Status: to}}
		if err := e.b.handle(context.Background(), tg.Update{UpdateID: e.next(), MyChatMember: u}); err != nil {
			t.Fatal(err)
		}
	}
	member(-1, "member", "left")
	if _, err := e.c.AdminChat(context.Background()); err != nil {
		t.Fatalf("выход из чужой группы отвязал свою: %v", err)
	}
	member(chat, "administrator", "kicked")
	e.unbound(t)
	member(chat, "kicked", "left")
	if n := e.lostNotices(t); n != 1 {
		t.Fatalf("сообщений владельцу %d, ждали одно", n)
	}
}

// Событие в группу, из которой убрали бота: группа отвязана, задача закрыта, владелец узнаёт в личке.
func TestEventToLostGroup(t *testing.T) {
	e := newEnv(t)
	e.bind(t, chat)
	e.b.api = lostGroupAPI{fakeAPI: e.api, err: groupGone[0]}
	if err := e.b.Admin(context.Background(), core.AdminTask{Topic: core.TopicErrors, Key: "admin.panel_diff",
		Vars: map[string]string{"count": "2"}}); err != nil {
		t.Fatalf("задача должна закрыться, а не повторяться: %v", err)
	}
	e.unbound(t)
	if n := e.lostNotices(t); n != 1 {
		t.Fatalf("сообщений владельцу %d, ждали одно", n)
	}
}
