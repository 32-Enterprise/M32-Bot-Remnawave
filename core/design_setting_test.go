package core_test

import (
	"context"
	"errors"
	"maps"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Вид «Свой» ставится только с источником: активным архивом или адресом своего хостинга. Пока вид «Свой»,
// источник не убрать. Адрес хостинга не домен бота и не его поддомен. Активный архив ставит только
// «Сделать активным». Отказ ничего не меняет.
func TestDesignSettingChecks(t *testing.T) {
	ctx := context.Background()
	sha := strings.Repeat("ab", 32)
	urlOn := map[string]string{"app.design_source": "url", "app.design_url": "https://design.example.org"}
	cases := []struct {
		name   string
		before map[string]string
		key    string
		value  string
		reset  bool
		want   error
		after  string // значение key после правки
	}{
		{name: "свой без архива и адреса", key: "app.style", value: "custom", want: core.ErrDesignNoSource, after: "card"},
		{name: "свой с активным архивом", before: map[string]string{"app.design_sha": sha},
			key: "app.style", value: "custom", after: "custom"},
		{name: "свой с адресом хостинга", before: urlOn, key: "app.style", value: "custom", after: "custom"},
		{name: "свой с источником url без адреса", before: map[string]string{"app.design_source": "url", "app.design_sha": sha},
			key: "app.style", value: "custom", want: core.ErrDesignNoSource, after: "card"},
		{name: "свой с источником archive и одним адресом", before: map[string]string{"app.design_url": "https://design.example.org"},
			key: "app.style", value: "custom", want: core.ErrDesignNoSource, after: "card"},
		{name: "свой стал картой", before: map[string]string{"app.style": "custom", "app.design_sha": sha},
			key: "app.style", value: "card", after: "card"},
		{name: "сброс своего вида", before: map[string]string{"app.style": "custom", "app.design_sha": sha},
			key: "app.style", reset: true, after: "card"},

		{name: "убрать адрес при своём виде", before: merge(urlOn, map[string]string{"app.style": "custom"}),
			key: "app.design_url", value: "", want: core.ErrDesignNoSource, after: "https://design.example.org"},
		{name: "сбросить адрес при своём виде", before: merge(urlOn, map[string]string{"app.style": "custom"}),
			key: "app.design_url", reset: true, want: core.ErrDesignNoSource, after: "https://design.example.org"},
		{name: "сменить хостинг на архив без архива", before: merge(urlOn, map[string]string{"app.style": "custom"}),
			key: "app.design_source", value: "archive", want: core.ErrDesignNoSource, after: "url"},
		{name: "сменить хостинг на архив с архивом", before: merge(urlOn, map[string]string{"app.style": "custom", "app.design_sha": sha}),
			key: "app.design_source", value: "archive", after: "archive"},
		{name: "убрать адрес при карте", before: urlOn, key: "app.design_url", value: "", after: ""},

		{name: "адрес хостинга", key: "app.design_url", value: "https://design.example.org/app/", after: "https://design.example.org/app/"},
		{name: "домен бота", key: "app.design_url", value: "https://bot.example.com", want: core.ErrDesignOwnDomain},
		{name: "домен бота с путём и портом", key: "app.design_url", value: "https://Bot.Example.com:8443/design/", want: core.ErrDesignOwnDomain},
		{name: "поддомен бота", key: "app.design_url", value: "https://design.bot.example.com", want: core.ErrDesignOwnDomain},
		{name: "глубокий поддомен бота", key: "app.design_url", value: "https://a.b.bot.example.com/x", want: core.ErrDesignOwnDomain},
		{name: "похожий домен", key: "app.design_url", value: "https://notbot.example.com", after: "https://notbot.example.com"},
		{name: "соседний поддомен", key: "app.design_url", value: "https://design.example.com", after: "https://design.example.com"},
		{name: "адрес http", key: "app.design_url", value: "http://example.com", want: core.ErrBadSetting},

		{name: "архив общим путём", key: "app.design_sha", value: sha, want: core.ErrDesignShaElsewhere},
		{name: "сброс архива общим путём", before: map[string]string{"app.design_sha": sha},
			key: "app.design_sha", reset: true, want: core.ErrDesignShaElsewhere, after: sha},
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
				OwnerID: owner, PublicURL: "https://bot.example.com/"})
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
			if got := e.cfg.String(tc.key); tc.want == nil || tc.after != "" {
				if got != tc.after {
					t.Errorf("%s = %q, ждали %q", tc.key, got, tc.after)
				}
			}
		})
	}
}

// Несколько настроек одной правкой проверяются по тому, какими станут вместе: вид «Свой» с адресом хостинга
// в той же правке проходит, с доменом бота отклоняется целиком.
func TestDesignSettingsTogether(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	c := core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes,
		OwnerID: owner, PublicURL: "https://bot.example.com"})
	bad := map[string]string{"app.style": "custom", "app.design_source": "url", "app.design_url": "https://x.bot.example.com"}
	if _, err := c.SetSettings(ctx, core.AsActor(owner), bad); !errors.Is(err, core.ErrDesignOwnDomain) {
		t.Fatalf("домен бота в правке: %v", err)
	}
	problems, err := c.CheckSettings(ctx, core.AsActor(owner), bad)
	if err != nil || len(problems) != 1 || problems[0].Key != "app.design_url" || problems[0].Code != core.ErrDesignOwnDomain.Code {
		t.Fatalf("проблемы черновика: %+v, %v", problems, err)
	}
	if e.cfg.String("app.style") != "card" || e.cfg.String("app.design_url") != "" {
		t.Fatal("отказ что-то записал")
	}
	good := map[string]string{"app.style": "custom", "app.design_source": "url", "app.design_url": "https://design.example.org"}
	if _, err := c.SetSettings(ctx, core.AsActor(owner), good); err != nil {
		t.Fatal(err)
	}
	if e.cfg.String("app.style") != "custom" || e.cfg.String("app.design_url") != "https://design.example.org" {
		t.Fatalf("вид %q, адрес %q", e.cfg.String("app.style"), e.cfg.String("app.design_url"))
	}
	if _, err := c.SetSettings(ctx, core.AsActor(owner), map[string]string{"app.design_sha": strings.Repeat("0", 64)}); !errors.Is(err, core.ErrDesignShaElsewhere) {
		t.Fatalf("архив правкой нескольких: %v", err)
	}
}

func merge(a, b map[string]string) map[string]string {
	out := maps.Clone(a)
	maps.Copy(out, b)
	return out
}
