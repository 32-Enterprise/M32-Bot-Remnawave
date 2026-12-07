package core_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Режим Mini App одной кнопкой: включение ставит раздел, кнопку меню и режим app одной правкой с одной записью
// журнала app.mode, выключение возвращает режим text и не трогает кнопку меню. Без https и без права владельца
// отказ, ничего не меняется.
func TestSetAppMode(t *testing.T) {
	ctx := context.Background()
	keys := []string{"feature.app", "app.miniapp", "bot.mode"}
	cases := []struct {
		name   string
		url    string            // PUBLIC_URL
		before map[string]string // настройки до правки
		actor  int64
		on     bool
		want   error
		after  string // feature.app, app.miniapp, bot.mode после правки
	}{
		{name: "включение", url: "https://vpn.example", actor: owner, on: true, after: "true true app"},
		{name: "включение при выключенном разделе", url: "https://vpn.example", before: map[string]string{"feature.app": "false"},
			actor: owner, on: true, after: "true true app"},
		{name: "нет https", url: "http://vpn.example", before: map[string]string{"feature.app": "false"},
			actor: owner, on: true, want: core.ErrNeedHTTPS, after: "false false text"},
		{name: "нет адреса", actor: owner, on: true, want: core.ErrNeedHTTPS, after: "true false text"},
		{name: "выключение", url: "https://vpn.example", before: map[string]string{"bot.mode": "app", "app.miniapp": "true"},
			actor: owner, after: "true true text"},
		{name: "выключение без https", before: map[string]string{"bot.mode": "app"}, actor: owner, after: "true false text"},
		{name: "помощник без права", url: "http://vpn.example", actor: 50, on: true, want: core.ErrOwnerOnly,
			after: "true false text"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t)
			for k, v := range tc.before {
				if err := e.cfg.Set(k, v); err != nil {
					t.Fatal(err)
				}
			}
			helperWith(t, e, 50, core.HelperPerms...)
			c := core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes,
				OwnerID: owner, PublicURL: tc.url})
			before, audit := e.st.Fingerprint(), len(e.st.Audit())
			err := c.SetAppMode(ctx, core.AsActor(tc.actor), tc.on)
			if !errors.Is(err, tc.want) {
				t.Fatalf("ждали %v, получили %v", tc.want, err)
			}
			got := make([]string, len(keys))
			for i, k := range keys {
				got[i] = e.cfg.String(k)
			}
			if s := strings.Join(got, " "); s != tc.after {
				t.Errorf("после правки %q, ждали %q", s, tc.after)
			}
			added := e.st.Audit()[audit:]
			switch {
			case tc.want == nil && (len(added) != 1 || added[0].Action != "app.mode"):
				t.Errorf("журнал: %+v, ждали одну запись app.mode", added)
			case errors.Is(tc.want, core.ErrOwnerOnly) && (len(added) != 1 || !strings.HasPrefix(added[0].Action, "denied:")):
				t.Errorf("журнал отказа: %+v", added)
			case errors.Is(tc.want, core.ErrNeedHTTPS) && len(added) != 0:
				t.Errorf("отказ записан в журнал: %+v", added)
			}
			if tc.want != nil && !errors.Is(tc.want, core.ErrOwnerOnly) && e.st.Fingerprint() != before {
				t.Error("отказ что-то изменил")
			}
		})
	}
}
