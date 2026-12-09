package bot

import (
	"strings"
	"testing"
)

func TestCheckButtons(t *testing.T) {
	cases := []struct {
		name, v string
		ok      bool
	}{
		{"пусто", "", true},
		{"всё сразу", `{"btn.buy":{"emoji":"🛍","icon":"5368324170671202286","style":"primary"},"btn.ref":{"hide":true}}`, true},
		{"убрать эмодзи", `{"btn.buy":{"emoji":"-"}}`, true},
		{"не JSON", `{btn.buy`, false},
		{"не кнопка", `{"menu.title":{"style":"primary"}}`, false},
		{"нет такого ключа", `{"btn.nope":{"style":"primary"}}`, false},
		{"чужой цвет", `{"btn.buy":{"style":"red"}}`, false},
		{"id не цифры", `{"btn.buy":{"icon":"12a"}}`, false},
		{"эмодзи с буквами", `{"btn.buy":{"emoji":"Купить"}}`, false},
		{"эмодзи длинный", `{"btn.buy":{"emoji":"🛍🛍🛍🛍🛍"}}`, false},
		{"эмодзи с тегом", `{"btn.buy":{"emoji":"<b>"}}`, false},
		{"скрыть назад", `{"btn.back":{"hide":true}}`, false},
		{"скрыть меню", `{"btn.menu":{"hide":true}}`, false},
		{"значок подтверждению", `{"btn.yes":{"icon":"1"}}`, false},
		{"цвет назад можно", `{"btn.back":{"style":"primary"}}`, true},
		{"чужое поле", `{"btn.buy":{"color":"x"}}`, false},
	}
	for _, tc := range cases {
		if got := checkButtons(tc.v) == nil; got != tc.ok {
			t.Errorf("%s: принято=%v, ждали %v", tc.name, got, tc.ok)
		}
	}
	many := make([]string, 0, maxButtonLooks+1)
	for range maxButtonLooks + 1 {
		many = append(many, `"btn.buy":{}`)
	}
	if checkButtons("{"+strings.Join(many, ",")+"}") == nil {
		t.Error("больше предела записей принято")
	}
}

// Оформление владельца поверх экрана: эмодзи заменяется, цвет владельца важнее цвета экрана, скрытая кнопка пропадает.
func TestDressButtons(t *testing.T) {
	e := newEnv(t)
	e.set(t, "bot.buttons", `{"btn.buy":{"emoji":"🛍","style":"primary","icon":"77"},"btn.balance":{"hide":true},"btn.sub":{"emoji":"-"}}`)
	e.start(t)
	e.press(t, userTg, 5, "m")
	got := render(e.api.take())
	for _, want := range []string{"[{77} (primary) 🛍 Купить или продлить → buy]", "[(primary) Моя подписка → sub]"} {
		if !strings.Contains(got, want) {
			t.Errorf("нет %q в\n%s", want, got)
		}
	}
	if strings.Contains(got, "→ bal]") {
		t.Errorf("скрытая кнопка баланса осталась:\n%s", got)
	}
}

// Старая настройка значков работает, пока у кнопки нет своего значка в bot.buttons.
func TestOldEmojiFallback(t *testing.T) {
	e := newEnv(t)
	e.set(t, "bot.button_emoji", "btn.buy=55, btn.trial=66", "bot.buttons", `{"btn.buy":{"icon":"77"}}`)
	e.start(t)
	e.press(t, userTg, 5, "m")
	got := render(e.api.take())
	if !strings.Contains(got, "{77} (success) Купить") || !strings.Contains(got, "{66} (success) Попробовать") {
		t.Errorf("значки:\n%s", got)
	}
}
