package bot

import (
	"context"
	"strings"
	"testing"
)

// banned заводит абонента и блокирует его.
func banned(t *testing.T, e *env) {
	t.Helper()
	u := e.start(t)
	if err := e.c.Ban(context.Background(), e.c.ConsoleActor(), u.ID, "тест"); err != nil {
		t.Fatal(err)
	}
	e.api.take()
}

// Сообщения заблокированного до поддержки не доходят, поэтому контакт поддержки стоит в тексте и кнопкой-ссылкой.
func TestBanNoticeHasSupportContact(t *testing.T) {
	e := newEnv(t)
	e.set(t, "support.contact", "@example_support")
	banned(t, e)
	e.text(t, userTg, "почему?")
	golden(t, "banned", e.api.take())
}

// Ссылка вместо @имени тоже становится кнопкой, а контакт без ссылки остаётся только текстом.
func TestBanNoticeContactKinds(t *testing.T) {
	for contact, want := range map[string]string{
		"https://example.com/help": "↗ https://example.com/help]",
		"почта help@example.com":   "",
	} {
		e := newEnv(t)
		e.set(t, "support.contact", contact)
		banned(t, e)
		e.press(t, userTg, 5, "m")
		got := render(e.api.take())
		if !strings.Contains(got, contact) || want != "" && !strings.Contains(got, want) || want == "" && strings.Contains(got, "↗") {
			t.Fatalf("контакт %q: %s", contact, got)
		}
	}
}

// Контакт не задан: текст без пустого места после «напишите в поддержку:».
func TestBanNoticeWithoutContact(t *testing.T) {
	e := newEnv(t)
	banned(t, e)
	e.press(t, userTg, 5, "m")
	got := render(e.api.take())
	if !strings.Contains(got, "заблокирован") || strings.Contains(got, ": \n") || strings.HasSuffix(strings.TrimSpace(got), ":") {
		t.Fatalf("текст бана без контакта: %s", got)
	}
}
