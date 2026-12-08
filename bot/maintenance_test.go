package bot

import (
	"strings"
	"testing"
)

// Во время техработ нажатия правят одно и то же сообщение, а не шлют новое на каждое нажатие.
// «Повторить» повторяет нажатие: после работ оно сработает.
func TestMaintenanceEditsOneMessage(t *testing.T) {
	e := newEnv(t)
	e.start(t)
	e.set(t, "maintenance.on", "true")
	e.press(t, userTg, 5, "bal")
	golden(t, "maintenance", e.api.take())
	for range 3 {
		e.press(t, userTg, 5, "bal")
	}
	for _, c := range e.api.take() {
		if c.method == "send" {
			t.Fatalf("новое сообщение на нажатие во время техработ: %s", render([]call{c}))
		}
	}
	e.set(t, "maintenance.on", "false")
	e.press(t, userTg, 5, "bal")
	if got := render(e.api.take()); !strings.Contains(got, "На балансе") {
		t.Fatalf("после работ «Повторить» не открыл баланс: %s", got)
	}
}

// Во время техработ вопрос уходит в поддержку, а помощь и /paysupport открываются.
func TestMaintenanceKeepsSupport(t *testing.T) {
	e, _ := supportEnv(t)
	e.set(t, "maintenance.on", "true")
	e.text(t, userTg, "не проходит оплата")
	if got := render(e.api.take()); !strings.Contains(got, "== copy chat=-100500") || !strings.Contains(got, "Передали в поддержку") {
		t.Fatalf("вопрос во время техработ не ушёл в поддержку: %s", got)
	}
	for _, cmd := range []string{"/help", "/paysupport"} {
		e.text(t, userTg, cmd)
		if got := render(e.api.take()); strings.Contains(got, "технические работы") {
			t.Fatalf("%s во время техработ: %s", cmd, got)
		}
	}
	e.press(t, userTg, 5, "help")
	if got := render(e.api.take()); strings.Contains(got, "технические работы") {
		t.Fatalf("помощь во время техработ: %s", got)
	}
	e.text(t, userTg, "/start")
	if got := render(e.api.take()); !strings.Contains(got, "технические работы") {
		t.Fatalf("/start во время техработ: %s", got)
	}
}
