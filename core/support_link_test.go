package core_test

import (
	"context"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Кнопка «Поддержка» вне бота ведёт на контакт из настроек, пока вопросы не уходят в тему поддержки группы.
func TestSupportLink(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name    string
		contact string
		section string
		group   bool
		topic   string
		want    string
	}{
		{"контакт @имя", "@example_support", "true", false, "true", "https://t.me/example_support"},
		{"ссылка как есть", "https://example.test/help", "true", false, "true", "https://example.test/help"},
		{"почта ссылки не даёт", "help@example.test", "true", false, "true", ""},
		{"контакта нет", "", "true", false, "true", ""},
		{"раздел выключен", "@example_support", "false", false, "true", ""},
		{"вопросы уходят в группу", "@example_support", "true", true, "true", ""},
		{"тема поддержки выключена", "@example_support", "true", true, "false", "https://t.me/example_support"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newEnv(t)
			for k, v := range map[string]string{"support.contact": c.contact, "feature.support": c.section, "notify.support": c.topic} {
				if err := e.cfg.Set(k, v); err != nil {
					t.Fatal(err)
				}
			}
			if c.group {
				code, err := e.c.NewChatCode(ctx, e.c.ConsoleActor())
				if err != nil {
					t.Fatal(err)
				}
				if err := e.c.BindChat(ctx, e.c.ConsoleActor(), -100500, code); err != nil {
					t.Fatal(err)
				}
			}
			got, err := e.c.SupportLink(ctx)
			if err != nil || got != c.want {
				t.Fatalf("ссылка %q %v, ждали %q", got, err, c.want)
			}
		})
	}
}

func TestContactLink(t *testing.T) {
	for in, want := range map[string]string{
		"@example_support":   "https://t.me/example_support",
		" @abcd ":            "https://t.me/abcd",
		"@abc":               "",
		"@имя":               "",
		"https://a.test/x y": "",
		"http://a.test":      "",
		"+79990000000":       "",
	} {
		if got := core.ContactLink(in); got != want {
			t.Errorf("%q: %q, ждали %q", in, got, want)
		}
	}
}
