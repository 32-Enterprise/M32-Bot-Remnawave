package bot

import (
	"context"
	"errors"
	"testing"
	"time"
)

// menuCalls отдаёт вызовы setChatMenuButton с прошлого take.
func (e *env) menuCalls() []string {
	var out []string
	for _, c := range e.api.take() {
		if c.method == "menu_button" {
			out = append(out, c.text)
		}
	}
	return out
}

// Кнопка меню ставится только при отличии от поставленной: смена настройки, раздела, режима или текста дают
// один вызов, без изменений вызовов нет. Ошибка Telegram повторяется на следующей сверке. После смены токена
// кнопка ставится новому боту заново, хоть настройки и те же.
func TestMenuButtonSync(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	var st menuButtonState
	steps := []struct {
		name string
		do   func()
		want []string
	}{
		{"первая сверка: команды", func() {}, []string{" "}},
		{"без изменений", func() {}, nil},
		{"включили app.miniapp", func() { e.set(t, "app.miniapp", "true") }, []string{"📲 Открыть приложение https://vpn.example/app/"}},
		{"без изменений", func() {}, nil},
		{"сменили текст", func() {
			if err := e.tx.Set("btn.app", "ru", "Кабинет"); err != nil {
				t.Fatal(err)
			}
		}, []string{"Кабинет https://vpn.example/app/"}},
		{"выключили раздел", func() { e.set(t, "feature.app", "false") }, []string{" "}},
		{"режим app без раздела", func() { e.set(t, "app.miniapp", "false", "bot.mode", "app") }, nil},
		{"включили раздел в режиме app", func() { e.set(t, "feature.app", "true") }, []string{"Кабинет https://vpn.example/app/"}},
		{"Telegram не ответил", func() { e.api.menuErr = errors.New("сеть"); e.set(t, "bot.mode", "text") }, nil},
		{"повтор после ошибки", func() { e.api.menuErr = nil }, []string{" "}},
		{"без изменений", func() {}, nil},
		{"сменили токен бота", func() { e.b.ResetMenuButton() }, []string{" "}},
		{"без изменений", func() {}, nil},
	}
	for _, s := range steps {
		s.do()
		st2 := st
		e.b.syncMenuButton(ctx, &st)
		got := e.menuCalls()
		if len(got) != len(s.want) || len(got) == 1 && got[0] != s.want[0] {
			t.Fatalf("%s: вызовы %q, ждали %q (было %+v)", s.name, got, s.want, st2)
		}
	}
}

// KeepMenuButton ставит кнопку сразу и выходит по ctx.
func TestKeepMenuButtonStops(t *testing.T) {
	e := newEnv(t)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		e.b.KeepMenuButton(ctx, time.Hour)
		close(done)
	}()
	deadline := time.After(5 * time.Second)
	for len(e.api.menuSeen()) == 0 {
		select {
		case <-deadline:
			t.Fatal("кнопка меню не поставлена при старте")
		case <-time.After(5 * time.Millisecond):
		}
	}
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("KeepMenuButton не вышел по ctx")
	}
	if n := len(e.api.menuSeen()); n != 1 {
		t.Errorf("вызовов %d, ждали 1", n)
	}
}
