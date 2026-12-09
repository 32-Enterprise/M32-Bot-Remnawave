package bot

import (
	"context"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Напоминание о конце пробного и сам конец пробного ведут к выбору тарифа: в текстовом режиме «Купить или продлить»,
// в режиме Mini App сразу экран тарифов.
func TestTrialNoticeButtons(t *testing.T) {
	e := newEnv(t)
	u := e.start(t)
	cases := []struct {
		key, mode, text, want string
	}{
		{"notify.trial_ending", "text", "Пробный период закончится через 3 часа", "[(success) Купить или продлить → buy:n]"},
		{"notify.trial_expired", "text", "Пробный период закончился", "[(success) Купить или продлить → buy:n]"},
		{"notify.trial_ending", "app", "Пробный период закончится через 3 часа", appBtn + "#/buy]"},
		{"notify.trial_expired", "app", "Пробный период закончился", appBtn + "#/buy]"},
	}
	for _, c := range cases {
		e.set(t, "bot.mode", c.mode)
		if err := e.b.User(context.Background(), core.NotifyTask{UserID: u.ID, Key: c.key, Vars: map[string]string{"hours": "3"}}); err != nil {
			t.Fatal(err)
		}
		got := render(e.api.take())
		if !strings.Contains(got, c.text) || !strings.Contains(got, c.want) {
			t.Errorf("%s в режиме %s: ждали %q и %q:\n%s", c.key, c.mode, c.text, c.want, got)
		}
	}
}
