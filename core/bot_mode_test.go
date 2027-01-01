package core_test

import (
	"context"
	"errors"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Режим Mini App ставится, только если раздел Mini App включён и адрес сервиса на https. Пока режим app,
// раздел Mini App не выключается. Вид Mini App только из трёх. Отказ ничего не меняет.
func TestBotModeChecks(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name    string
		url     string            // PUBLIC_URL
		before  map[string]string // настройки до правки
		key     string
		value   string
		reset   bool
		want    error
		after   string // значение key после правки
		wantErr bool   // ошибка без своего кода: значение не подошло к типу
	}{
		{name: "app при включённом разделе и https", url: "https://vpn.example/", key: "bot.mode", value: "app", after: "app"},
		{name: "app при выключенном разделе", url: "https://vpn.example", before: map[string]string{"feature.app": "false"},
			key: "bot.mode", value: "app", want: core.ErrNeedAppFeature, after: "text"},
		{name: "app по http", url: "http://vpn.example", key: "bot.mode", value: "app", want: core.ErrNeedHTTPS, after: "text"},
		{name: "app без адреса", key: "bot.mode", value: "app", want: core.ErrNeedHTTPS, after: "text"},
		{name: "text всегда", before: map[string]string{"feature.app": "false"}, key: "bot.mode", value: "text", after: "text"},
		{name: "чужой режим", url: "https://vpn.example", key: "bot.mode", value: "chat", want: core.ErrBadSetting, after: "text"},
		{name: "сброс режима", url: "https://vpn.example", before: map[string]string{"bot.mode": "app"},
			key: "bot.mode", reset: true, after: "text"},
		{name: "выключить раздел в режиме app", url: "https://vpn.example", before: map[string]string{"bot.mode": "app"},
			key: "feature.app", value: "false", want: core.ErrAppModeOn, after: "true"},
		{name: "включить раздел в режиме app", url: "https://vpn.example", before: map[string]string{"bot.mode": "app"},
			key: "feature.app", value: "true", after: "true"},
		{name: "сбросить раздел в режиме app", url: "https://vpn.example",
			before: map[string]string{"bot.mode": "app", "feature.app": "true"}, key: "feature.app", reset: true, after: "true"},
		{name: "выключить раздел в режиме text", key: "feature.app", value: "false", after: "false"},
		{name: "другой раздел в режиме app", url: "https://vpn.example", before: map[string]string{"bot.mode": "app"},
			key: "feature.promo", value: "false", after: "false"},
		{name: "чужой вид Mini App", key: "app.style", value: "neon", want: core.ErrBadSetting, after: "card"},
		{name: "свой вид Mini App", key: "app.style", value: "aura", after: "aura"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t)
			for k, v := range tc.before {
				if err := e.cfg.Set(k, v); err != nil {
					t.Fatal(err)
				}
			}
			c := core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes,
				OwnerID: owner, PublicURL: tc.url})
			before := e.st.Fingerprint()
			var err error
			if tc.reset {
				_, err = c.ResetSetting(ctx, core.AsActor(owner), tc.key)
			} else {
				_, err = c.SetSetting(ctx, core.AsActor(owner), tc.key, tc.value)
			}
			switch {
			case tc.want == nil && err != nil:
				t.Fatalf("ждали успех, получили %v", err)
			case tc.want != nil && !errors.Is(err, tc.want):
				t.Fatalf("ждали %v, получили %v", tc.want, err)
			case tc.want != nil && e.st.Fingerprint() != before:
				t.Fatal("отказ что-то изменил")
			}
			if got := e.cfg.String(tc.key); got != tc.after {
				t.Errorf("%s = %q, ждали %q", tc.key, got, tc.after)
			}
		})
	}
}

// AppMode говорит, в режиме ли Mini App бот: по нему бот подменяет экраны меню.
func TestAppMode(t *testing.T) {
	e := newEnv(t)
	c := core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner})
	if c.AppMode() {
		t.Fatal("по умолчанию режим text")
	}
	if err := e.cfg.Set("bot.mode", "app"); err != nil {
		t.Fatal(err)
	}
	if !c.AppMode() {
		t.Fatal("режим app не виден")
	}
}

// Кнопку меню выбирает ядро: в режиме Mini App она всегда Mini App, что бы ни стояло в app.miniapp, и список настроек
// говорит об этом админке значением Forced. Без раздела Mini App кнопка меню показывает список команд.
func TestMenuButtonApp(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	forced := func() string {
		t.Helper()
		list, err := e.c.SettingList(ctx, core.AsActor(owner))
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range list {
			if s.Key == "app.miniapp" {
				return s.Forced
			}
		}
		t.Fatal("в списке нет app.miniapp")
		return ""
	}
	steps := []struct {
		name   string
		set    []string // ключ, значение, ...
		app    bool
		forced string
	}{
		{"по умолчанию", nil, false, ""},
		{"включили кнопку", []string{"app.miniapp", "true"}, true, ""},
		{"выключили раздел", []string{"feature.app", "false"}, false, ""},
		{"режим Mini App, кнопка выключена", []string{"feature.app", "true", "app.miniapp", "false", "bot.mode", "app"}, true, "true"},
		{"снова режим text", []string{"bot.mode", "text"}, false, ""},
	}
	for _, s := range steps {
		for i := 0; i+1 < len(s.set); i += 2 {
			if err := e.cfg.Set(s.set[i], s.set[i+1]); err != nil {
				t.Fatal(err)
			}
		}
		if got := e.c.MenuButtonApp(); got != s.app {
			t.Errorf("%s: кнопка Mini App %v, ждали %v", s.name, got, s.app)
		}
		if got := forced(); got != s.forced {
			t.Errorf("%s: forced %q, ждали %q", s.name, got, s.forced)
		}
	}
}
