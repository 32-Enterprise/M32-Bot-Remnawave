package bot

import (
	"context"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/tg"
)

// Ссылка startgroup из админки: Telegram добавляет бота в группу и присылает туда /start <код> от того, кто добавил.
// Бот привязывает группу так же, как /bind <код>.
func TestStartGroupBinds(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	code, err := e.c.NewChatCode(ctx, e.c.ConsoleActor())
	if err != nil {
		t.Fatal(err)
	}
	join := func(id int64) {
		u := &tg.ChatMemberUpdated{Chat: tg.Chat{ID: id, Type: "supergroup"}, OldChatMember: tg.ChatMember{Status: "left"},
			NewChatMember: tg.ChatMember{Status: "administrator"}}
		if err := e.b.handle(ctx, tg.Update{UpdateID: e.next(), MyChatMember: u}); err != nil {
			t.Fatal(err)
		}
	}

	// Группа без тем: бот просит включить темы, код не сгорает.
	join(-7)
	e.group(t, -7, owner, false, "/start@worker_bot "+code, nil)
	if got := render(e.api.take()); !strings.Contains(got, "Включите в группе темы") {
		t.Fatalf("группа без тем: %s", got)
	}

	// Чужой человек прислал тот же код: бот молчит и ничего не привязывает.
	join(chat)
	e.group(t, chat, 777, true, "/start "+code, nil)
	if c := e.api.take(); len(c) != 0 {
		t.Fatalf("посторонний привязал или получил ответ: %s", render(c))
	}
	if _, err := e.c.AdminChat(ctx); err == nil {
		t.Fatal("группа привязана чужим /start")
	}

	// Один клик: владелец добавил бота в группу с темами, код пришёл сам.
	e.group(t, chat, owner, true, "/start@worker_bot "+code, nil)
	got := render(e.api.take())
	if !strings.Contains(got, "Группа привязана") || strings.Count(got, "== topic ") != len(core.Topics) {
		t.Fatalf("привязка по /start: %s", got)
	}
	ch, err := e.c.AdminChat(ctx)
	if err != nil || ch.ChatID != chat || len(ch.Topics) != len(core.Topics) {
		t.Fatalf("привязка: %+v %v", ch, err)
	}

	// Код одноразовый: второй раз он не подходит.
	join(-9)
	e.group(t, -9, owner, true, "/start "+code, nil)
	if got := render(e.api.take()); !strings.Contains(got, "Код не подошёл") {
		t.Fatalf("код сработал второй раз: %s", got)
	}
}
