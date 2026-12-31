package bot

import (
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Первый экран говорит о подписке одной фразой: срок словами, сколько осталось, пробный, если его можно взять.
func TestStartStatusLine(t *testing.T) {
	day := 24 * time.Hour
	cases := []struct {
		name   string
		set    []string
		sub    core.Subscription
		hasSub bool
		want   string
	}{
		{"бесплатный пробный", nil, core.Subscription{}, false, "Подписки пока нет, 3 дня можно попробовать бесплатно"},
		{"платный пробный", []string{"trial.mode", "paid", "trial.price", "1000", "trial.paid_days", "5"}, core.Subscription{}, false,
			"Подписки пока нет, 5 дней можно попробовать за 10 ₽"},
		{"пробный выключен", []string{"trial.enabled", "false"}, core.Subscription{}, false, "Подписки пока нет"},
		{"активна", nil, core.Subscription{Status: core.SubActive, ExpiresAt: t0.Add(23 * day)}, true,
			"Подписка до 24 января, осталось 23 дня"},
		{"пробная", nil, core.Subscription{Status: core.SubActive, Trial: true, ExpiresAt: t0.Add(day)}, true,
			"Пробный период до 2 января, осталось 1 день"},
		{"в другом году", nil, core.Subscription{Status: core.SubActive, ExpiresAt: t0.Add(400 * day)}, true,
			"Подписка до 5 февраля 2027 года, осталось 400 дней"},
		{"закончилась", nil, core.Subscription{Status: core.SubExpired, ExpiresAt: t0.Add(-day)}, true,
			"Подписка закончилась 31 декабря 2025 года"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t)
			e.set(t, tc.set...)
			r := &req{lang: "ru", user: core.User{TgID: userTg}}
			if got := e.b.startText(r, tc.sub, tc.hasSub); got != tc.want {
				t.Fatalf("%q, ждали %q", got, tc.want)
			}
		})
	}
}

// Баланс виден на первом экране, только когда на нём есть деньги и раздел баланса включён.
func TestStartBalanceLine(t *testing.T) {
	e := newEnv(t)
	r := &req{lang: "ru", user: core.User{TgID: userTg, Balance: 25000}}
	if got := e.b.startText(r, core.Subscription{}, false); !strings.HasSuffix(got, "\nНа балансе 250 ₽") {
		t.Fatalf("нет строки баланса: %q", got)
	}
	e.set(t, "feature.balance", "false")
	if got := e.b.startText(r, core.Subscription{}, false); strings.Contains(got, "балансе") {
		t.Fatalf("баланс выключен, а строка есть: %q", got)
	}
}

// Свой текст меню, сохранённый, пока в нём не было {status}, не прячет строку о подписке: она первая, текст
// владельца под ней. Новую правку без {status} texts не примет, поэтому старая правка кладётся в кэш напрямую.
func TestStartOwnMenuText(t *testing.T) {
	e := newEnv(t)
	e.tx.Apply("bot.menu", "ru", "Выберите действие")
	r := &req{lang: "ru", user: core.User{TgID: userTg}}
	if got := e.b.startText(r, core.Subscription{}, false); got != "Подписки пока нет, 3 дня можно попробовать бесплатно\n\nВыберите действие" {
		t.Fatalf("%q", got)
	}
}

// Экран режима app: приветствие заголовком с названием, строка о подписке, абзац о приложении и поддержке,
// кнопка «Открыть», поддержка и язык. Таблицы нет.
func TestAppScreenGreeting(t *testing.T) {
	e := newEnv(t)
	e.set(t, "bot.mode", "app", "app.name", "Север")
	e.text(t, userTg, "/start")
	got := render(e.api.take())
	if strings.Contains(got, "\n| ") {
		t.Errorf("на экране app таблица:\n%s", got)
	}
	want := "## Привет, это Север\n\nПодписки пока нет, 3 дня можно попробовать бесплатно\n\nПодключение, оплата и ваши устройства в приложении"
	if !strings.Contains(got, want) || !strings.Contains(got, "[(primary) Открыть Север ▣") {
		t.Fatalf("нет приветствия, строки о подписке или кнопки:\n%s", got)
	}
}
