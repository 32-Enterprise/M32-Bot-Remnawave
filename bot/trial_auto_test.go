package bot

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Режим app и trial.auto: первый /start включает пробный, экран «Открыть» говорит, что он включён, на сколько и до
// какого числа. Повторный /start второго пробного не даёт и показывает строку о подписке.
func TestAutoTrialAppStart(t *testing.T) {
	e := newEnv(t)
	e.set(t, "bot.mode", "app", "trial.auto", "true", "trial.days", "1", "trial.traffic_gb", "10", "app.name", "Север VPN")
	e.text(t, userTg, "/start")
	got := render(e.api.take())
	for _, want := range []string{"Привет, это Север VPN", "Пробный период уже включён: 1 день, 10 ГБ трафика, 1 устройство", appBtn} {
		if !strings.Contains(got, want) {
			t.Fatalf("нет %q на первом экране:\n%s", want, got)
		}
	}
	u, err := e.c.UserByTg(context.Background(), userTg)
	if err != nil {
		t.Fatal(err)
	}
	if sub, err := e.c.Sub(context.Background(), u.ID); err != nil || !sub.Trial {
		t.Fatalf("пробный не выдан: %+v %v", sub, err)
	}
	e.text(t, userTg, "/start")
	got = render(e.api.take())
	if strings.Contains(got, "уже включён") || !strings.Contains(got, "Пробный период до") {
		t.Fatalf("повторный /start:\n%s", got)
	}
}

// Ссылка подарка пробный сама не включает: подарок важнее.
func TestAutoTrialSkipsGift(t *testing.T) {
	e := newEnv(t)
	e.set(t, "bot.mode", "app", "trial.auto", "true")
	e.text(t, userTg, "/start g_nosuchgift")
	e.api.take()
	u, err := e.c.UserByTg(context.Background(), userTg)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.Sub(context.Background(), u.ID); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("по ссылке подарка выдан пробный: %v", err)
	}
}

// Текстовый режим: пробный включился, и бот сразу показывает подключение, как после кнопки пробного.
func TestAutoTrialTextStart(t *testing.T) {
	e := newEnv(t)
	e.set(t, "trial.auto", "true")
	e.text(t, userTg, "/start")
	got := render(e.api.take())
	if !strings.Contains(got, "Пробный период на 3 дня включён") {
		t.Fatalf("текстовый режим после пробного:\n%s", got)
	}
}

// Пробный без лимита устройств и трафика: приветствие пишет «без лимита» словами, а не «0 устройств»,
// и по-английски без «unlimited of traffic».
func TestTrialGreetingUnlimited(t *testing.T) {
	e := newEnv(t)
	e.set(t, "bot.mode", "app", "trial.auto", "true", "trial.traffic_hidden", "true", "trial.devices", "0")
	e.text(t, userTg, "/start")
	if got := render(e.api.take()); !strings.Contains(got, "Пробный период уже включён: 3 дня, без лимита трафика, без лимита устройств.") {
		t.Fatalf("приветствие:\n%s", got)
	}
	if tr, dv := e.b.trialLimits(&req{lang: "en"}); tr != "unlimited traffic" || dv != "unlimited devices" {
		t.Fatalf("en: %q, %q", tr, dv)
	}
	e.set(t, "trial.traffic_hidden", "false", "trial.traffic_gb", "10", "trial.devices", "1")
	if tr, dv := e.b.trialLimits(&req{lang: "en"}); tr != "10 GB of traffic" || dv != "1 device" {
		t.Fatalf("en: %q, %q", tr, dv)
	}
}

// trial.traffic_hidden: в приветствии и на экране подписки пробный без лимита трафика, устройства из настроек.
// Без неё экран подписки показывает настоящий лимит пробного.
func TestTrialHiddenTraffic(t *testing.T) {
	for _, c := range []struct{ hidden, greet, row string }{
		{"true", "3 дня, без лимита трафика, 2 устройства", "| Трафик | без лимита |"},
		{"false", "3 дня, 10 ГБ трафика, 2 устройства", "| Трафик | 10 ГБ |"},
	} {
		e := newEnv(t)
		e.set(t, "bot.mode", "app", "trial.auto", "true", "trial.traffic_gb", "10", "trial.devices", "2", "trial.traffic_hidden", c.hidden)
		e.text(t, userTg, "/start")
		if got := render(e.api.take()); !strings.Contains(got, "Пробный период уже включён: "+c.greet) {
			t.Fatalf("скрыт %s, приветствие:\n%s", c.hidden, got)
		}
		e.set(t, "bot.mode", "text")
		e.press(t, userTg, 5, "sub")
		if got := render(e.api.take()); !strings.Contains(got, c.row) || !strings.Contains(got, "| Устройства | до 2 |") {
			t.Fatalf("скрыт %s, экран подписки:\n%s", c.hidden, got)
		}
	}
}
