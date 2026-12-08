package bot

import (
	"context"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Напоминание «не подключился» несёт «Подключить» и «Поддержку». Поддержка ведёт на экран бота, а без группы
// поддержки с контактом-ссылкой в настройках прямо по ссылке. Раздел поддержки выключен: кнопки поддержки нет.
func TestNotConnectedButtons(t *testing.T) {
	const connect, help = "[(primary) Подключить → con:n]", "[Поддержка → help]"
	cases := []struct {
		name  string
		group bool     // группа с темой поддержки привязана
		set   []string // настройки
		want  string   // кнопки уведомления
	}{
		{"группа поддержки", true, nil, connect + " | " + help},
		{"тема поддержки выключена, контакт ссылкой", true, []string{"notify.support", "false", "support.contact", "@helpdesk"},
			connect + " | [Поддержка ↗ https://t.me/helpdesk]"},
		{"без группы, контакт ссылкой", false, []string{"support.contact", "https://help.example/chat"},
			connect + " | [Поддержка ↗ https://help.example/chat]"},
		{"без группы, контакт почтой", false, []string{"support.contact", "help@example.com"}, connect + " | " + help},
		{"без группы и контакта", false, nil, connect + " | " + help},
		{"группа есть, контакт ссылкой", true, []string{"support.contact", "@helpdesk"}, connect + " | " + help},
		{"раздел поддержки выключен", true, []string{"feature.support", "false", "support.contact", "@helpdesk"}, connect},
		{"режим Mini App", true, []string{"bot.mode", "app"}, "[(primary) Подключить " + appBtn + "#/connect] | " + help},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newEnv(t)
			u := e.start(t)
			if c.group {
				e.bind(t, chat)
			}
			e.set(t, c.set...)
			e.api.take()
			if err := e.b.User(context.Background(), core.NotifyTask{UserID: u.ID, Key: "notify.not_connected"}); err != nil {
				t.Fatal(err)
			}
			got := render(e.api.take())
			if !strings.Contains(got, "<b>Получилось подключиться?</b>") || !strings.HasSuffix(got, "\n"+c.want+"\n") {
				t.Fatalf("ждали кнопки %s:\n%s", c.want, got)
			}
		})
	}
}
