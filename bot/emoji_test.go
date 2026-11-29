package bot

import (
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

const emojiBuy = "5368324170671202286"

// Эмодзи из настроек встаёт на кнопку значком, текст кнопки не меняется.
func TestButtonEmoji(t *testing.T) {
	e := newEnv(t)
	e.set(t, "trial.enabled", "true", "bot.button_emoji", "btn.buy="+emojiBuy+", btn.trial=111")
	e.text(t, userTg, "/start")
	shown := e.api.take()
	got := render(shown)
	if !strings.Contains(got, "[{"+emojiBuy+"} ") || !strings.Contains(got, "{111} ") {
		t.Fatalf("значков нет: %s", got)
	}
	if strings.Contains(got, "{}") || strings.Count(got, "{") != 2 {
		t.Fatalf("значок не на тех кнопках: %s", got)
	}
	golden(t, "menu_emoji", shown)

	// Настройка пуста: кнопки как раньше.
	e.set(t, "bot.button_emoji", "")
	e.press(t, userTg, 5, "m")
	if got := render(e.api.take()); strings.Contains(got, "{"+emojiBuy+"}") || strings.Contains(got, "{111}") {
		t.Fatalf("значки остались: %s", got)
	}
}

// Telegram не принял значок: экран всё равно показывается, без значков.
func TestButtonEmojiRejectedFallsBack(t *testing.T) {
	e := newEnv(t)
	e.api.rejectIcons = true
	e.set(t, "trial.enabled", "true", "bot.button_emoji", "btn.buy="+emojiBuy)
	e.text(t, userTg, "/start")
	got := render(e.api.take())
	if !strings.Contains(got, "Купить") || strings.Contains(got, "{"+emojiBuy+"}") {
		t.Fatalf("экран без значков не показан: %s", got)
	}
	if e.api.iconRejects != 1 {
		t.Fatalf("первый экран: отказов %d, ждали 1", e.api.iconRejects)
	}
	e.press(t, userTg, 101, "m") // правка сообщения идёт тем же путём
	if got := render(e.api.take()); !strings.Contains(got, "Купить") || strings.Contains(got, "{"+emojiBuy+"}") {
		t.Fatalf("правка без значков: %s", got)
	}
	e.press(t, userTg, 101, "bal")
	e.api.take()
	if e.api.iconRejects != 1 {
		t.Fatalf("после отказа Telegram получил ещё запросы со значками: %d", e.api.iconRejects)
	}
	// Настройку сменили: значки пробуются заново и снова один раз.
	e.set(t, "bot.button_emoji", "btn.buy="+emojiBuy+", btn.back=5")
	e.press(t, userTg, 101, "m")
	e.api.take()
	if e.api.iconRejects != 2 {
		t.Fatalf("после смены настройки ждали новую попытку: %d", e.api.iconRejects)
	}
}

// Подтверждение входа и опасные действия значков не получают, даже если их записали в настройку.
func TestNoIconOnConfirmButtons(t *testing.T) {
	for _, k := range []string{"btn.yes", "btn.no", "btn.not_me", "btn.ban", "btn.unban", "btn.days7"} {
		if got := buttonEmoji(k+"=123", k); got != "" {
			t.Errorf("%s получила значок %q", k, got)
		}
		e := newEnv(t)
		if err := e.cfg.Validate("bot.button_emoji", k+"=123"); err == nil {
			t.Errorf("настройка приняла %s", k)
		}
	}
	e := newEnv(t)
	e.api.rejectIcons = true
	e.set(t, "bot.button_emoji", "btn.buy="+emojiBuy)
	err := e.b.Confirm(t.Context(), core.ConfirmTask{AdminTgID: owner, ConfirmID: 7, Kind: "login",
		Vars: map[string]string{"codes": "11,22,33", "ip": "1.1.1.1"}})
	if err != nil || e.api.iconRejects != 0 || !strings.Contains(render(e.api.take()), "Это не я") {
		t.Fatalf("вход не доставлен с первого раза: %v, отказов %d", err, e.api.iconRejects)
	}
}

func TestButtonEmojiSettingCheck(t *testing.T) {
	e := newEnv(t)
	for v, ok := range map[string]bool{
		"": true, "btn.buy=123": true, "btn.buy=123,btn.trial=456": true, " btn.buy = 123 ,\nbtn.trial=456": true,
		"btn.buy": false, "btn.buy=": false, "btn.buy=abc": false, "btn.нет_такой=1": false, "buy=1": false,
		"btn.buy=1,btn.buy=2": false, "btn.buy=" + strings.Repeat("9", 40): false,
	} {
		if err := e.cfg.Validate("bot.button_emoji", v); ok != (err == nil) {
			t.Errorf("%q: %v", v, err)
		}
	}
}
