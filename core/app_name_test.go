package core_test

import (
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

// Название для показа идёт по цепочке: app.name, иначе имя бота из getMe, иначе нейтральное слово по ключу
// app.name_default на языке абонента. Пробелы по краям не считаются названием.
func TestAppName(t *testing.T) {
	e := newEnv(t)
	tx := coretest.NewTexts(t)
	for _, tc := range []struct {
		name, setting, bot, lang, want string
		noTexts                        bool
	}{
		{name: "своё название", setting: "Север", bot: "Бот Севера", want: "Север"},
		{name: "пробелы по краям", setting: "  Север  ", want: "Север"},
		{name: "имя бота", setting: "", bot: "Бот Севера", want: "Бот Севера"},
		{name: "одни пробелы", setting: "   ", bot: "Бот Севера", want: "Бот Севера"},
		{name: "нейтральное слово", setting: "", want: tx.Raw("app.name_default", "ru")},
		{name: "нейтральное слово по-английски", setting: "", lang: "en", want: tx.Raw("app.name_default", "en")},
		{name: "без текстов пусто", setting: "", noTexts: true, want: ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := mapConfig{Config: e.cfg, over: map[string]string{"app.name": tc.setting}}
			d := core.Deps{Store: e.st, Clock: e.clock, Config: cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner, Texts: tx}
			if tc.noTexts {
				d.Texts = nil
			}
			c := core.New(d)
			if tc.bot != "" {
				c.SetBotTitle(" " + tc.bot + " ")
			}
			if got := c.AppName(tc.lang); got != tc.want {
				t.Errorf("AppName: %q, ждали %q", got, tc.want)
			}
			// Черновик превью идёт по той же цепочке.
			if got := c.AppNameOf(tc.setting, tc.lang); got != tc.want {
				t.Errorf("AppNameOf: %q, ждали %q", got, tc.want)
			}
		})
	}
	if w := tx.Raw("app.name_default", "ru"); w == "" || w == "app.name_default" {
		t.Fatalf("нейтральное слово не описано в texts: %q", w)
	}
}

// По умолчанию app.name пустое: свежая установка не показывает абоненту чужое название.
func TestAppNameDefaultEmpty(t *testing.T) {
	e := newEnv(t)
	if v := e.cfg.String("app.name"); v != "" {
		t.Fatalf("app.name по умолчанию %q, ждали пустое", v)
	}
}
