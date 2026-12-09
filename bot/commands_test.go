package bot

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// cmdCalls отдаёт вызовы setMyCommands с прошлого take: язык и команды строкой.
func (e *env) cmdCalls() []string {
	var out []string
	for _, c := range e.api.take() {
		if c.method == "commands" {
			out = append(out, c.text)
		}
	}
	return out
}

// Список команд сверяется по отпечатку текстов и языков, как кнопка меню: правка описания команды или языка
// по умолчанию ставит списки заново без перезапуска, без изменений вызовов нет. Ошибка Telegram повторяется на
// следующей сверке, смена токена ставит списки новому боту.
func TestCommandsSync(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	langs := len(e.tx.Langs())
	steps := []struct {
		name string
		do   func()
		want int    // сколько списков поставлено
		has  string // что есть в одном из них
	}{
		{"первая сверка", func() {}, langs, " [{start "},
		{"без изменений", func() {}, 0, ""},
		{"сменили описание команды", func() {
			if err := e.tx.Set("cmd.buy", "ru", "Тарифы Севера"); err != nil {
				t.Fatal(err)
			}
		}, langs, "{buy Тарифы Севера}"},
		{"без изменений", func() {}, 0, ""},
		{"сменили язык по умолчанию", func() { e.set(t, "lang.default", "en") }, langs, "ru [{start "},
		{"Telegram не ответил", func() {
			e.api.cmdErr = errors.New("сеть")
			if err := e.tx.Set("cmd.sub", "ru", "Моя подписка Севера"); err != nil {
				t.Fatal(err)
			}
		}, 0, ""},
		{"повтор после ошибки", func() { e.api.cmdErr = nil }, langs, "{sub Моя подписка Севера}"},
		{"без изменений", func() {}, 0, ""},
		{"сменили токен бота", func() { e.b.ResetMenuButton() }, langs, ""},
		{"без изменений", func() {}, 0, ""},
	}
	for _, s := range steps {
		s.do()
		e.b.syncCommands(ctx, false)
		got := e.cmdCalls()
		if len(got) != s.want || s.has != "" && !strings.Contains(strings.Join(got, "\n"), s.has) {
			t.Fatalf("%s: вызовы %q, ждали %d с %q", s.name, got, s.want, s.has)
		}
	}
}

// KeepMenuButton ставит и список команд: при старте один раз на каждый язык.
func TestKeepMenuButtonSetsCommands(t *testing.T) {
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
			t.Fatal("сверка не прошла при старте")
		case <-time.After(5 * time.Millisecond):
		}
	}
	cancel()
	<-done
	if got := e.cmdCalls(); len(got) != len(e.tx.Langs()) {
		t.Errorf("списков команд %d, ждали %d: %q", len(got), len(e.tx.Langs()), got)
	}
}

// Язык убран из текстов: его список команд снимается в Telegram, и абоненты этого языка видят список по умолчанию.
// Язык по умолчанию сменился: отдельный список нового языка по умолчанию тоже снимается, его заменил общий. Ошибка
// снятия повторяется на следующей сверке.
func TestCommandsDropLang(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	steps := []struct {
		name    string
		do      func()
		set     int    // сколько списков поставлено
		deleted string // какие языки сняты
	}{
		{"первая сверка", func() {}, 2, ""},
		{"добавили украинский", func() {
			if err := e.tx.Set("cmd.buy", "uk", "Тарифи"); err != nil {
				t.Fatal(err)
			}
		}, 3, ""},
		{"Telegram не снял список", func() {
			if err := e.tx.Reset("cmd.buy", "uk"); err != nil {
				t.Fatal(err)
			}
			e.api.delCmdErr = errors.New("сеть")
		}, 2, ""},
		{"повтор после ошибки", func() { e.api.delCmdErr = nil }, 2, "uk"},
		{"без изменений", func() {}, 0, ""},
		{"сменили язык по умолчанию", func() { e.set(t, "lang.default", "en") }, 2, "en"},
		{"без изменений", func() {}, 0, ""},
	}
	for _, s := range steps {
		s.do()
		e.b.syncCommands(ctx, false)
		calls := e.api.take()
		set, deleted := 0, []string{}
		for _, c := range calls {
			switch c.method {
			case "commands":
				set++
			case "delete_commands":
				deleted = append(deleted, c.text)
			}
		}
		if set != s.set || strings.Join(deleted, ",") != s.deleted {
			t.Fatalf("%s: поставлено %d, снято %q; ждали %d и %q", s.name, set, deleted, s.set, s.deleted)
		}
	}
}
