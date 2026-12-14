package bot

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/pay/stars"
	"github.com/32-Enterprise/worker/store"
)

// extSite это свой сайт владельца с одной подпиской к переезду.
type extSite struct {
	list  []core.ExtVless
	err   error
	moved int
}

func (s *extSite) On() bool { return true }

func (s *extSite) Vless(_ context.Context, tgID int64) ([]core.ExtVless, error) {
	if s.err != nil {
		return nil, s.err
	}
	var out []core.ExtVless
	for _, v := range s.list {
		if v.TgID == tgID {
			out = append(out, v)
		}
	}
	return out, nil
}

func (s *extSite) Moved(context.Context, core.ExtVless) error {
	s.moved++
	s.list = nil
	return nil
}

func (s *extSite) Others(context.Context, int64) ([]core.ExtItem, string, error) { return nil, "", nil }

// withSite пересобирает ядро и бота со своим сайтом, остальное как в newEnv.
func (e *env) withSite(site core.ExtSite) {
	e.c = core.New(core.Deps{Store: store.NewCoreStore(e.db), Clock: e.clock, Config: e.cfg, Panel: e.panel,
		Notifier: e.notify, Photos: e.notify, OwnerID: owner, Channels: Channels{API: e.api}, Texts: e.tx,
		Gateways: []core.Gateway{stars.New(e.cfg), e.rec}, Methods: e.cfg, Ext: site})
	e.b = New(Options{Core: e.c, Texts: e.tx, API: e.api, Config: e.cfg, Now: e.clock.Now,
		Name: "workerbot", URL: "https://vpn.example", Owner: owner, DLKey: []byte(strings.Repeat("d", 32))})
	e.notify.b = e.b
}

// siteUser кладёт в панель пользователя сайта и отдаёт подписку к переезду.
func (e *env) siteUser(tg int64) core.ExtVless {
	until := e.clock.Now().AddDate(0, 1, 5).Truncate(time.Second)
	e.panel.AddListed(core.PanelEntry{Ref: "site-r1", Username: "kv_site", Status: "ACTIVE", ExpireAt: until,
		TrafficBytes: 100 << 30, Devices: 5, Reset: "NO_RESET", Squads: []string{"vless-sq"}})
	return core.ExtVless{SiteID: 9, TgID: tg, Ref: "site-r1", Username: "kv_site", ExpiresAt: until}
}

// Человек с подпиской на сайте жмёт /start: видит свою подписку, а не пробный, пробный не выдаётся.
func TestStartMovesSiteSub(t *testing.T) {
	for _, mode := range []string{"app", "text"} {
		e := newEnv(t)
		site := &extSite{}
		e.withSite(site)
		v := e.siteUser(userTg)
		site.list = []core.ExtVless{v}
		e.set(t, "bot.mode", mode, "trial.auto", "true", "app.name", "Kivic VPN")
		e.text(t, userTg, "/start")
		got := render(e.api.take())
		u, _ := e.c.UserByTg(context.Background(), userTg)
		if !strings.Contains(got, "Ваша подписка с сайта теперь здесь и работает до ") ||
			strings.Contains(got, "Пробный период") {
			t.Fatalf("режим %s, первый экран:\n%s", mode, got)
		}
		sub, err := e.c.Sub(context.Background(), u.ID)
		if err != nil || sub.Trial || !sub.Imported || sub.PanelUUID != "site-r1" || !sub.ExpiresAt.Equal(v.ExpiresAt) {
			t.Fatalf("режим %s, подписка: %+v %v", mode, sub, err)
		}
		if site.moved != 1 {
			t.Fatalf("режим %s: сайту сказали %d раз", mode, site.moved)
		}
		if u, _ := e.c.UserByTg(context.Background(), userTg); !u.TrialUsed {
			t.Fatalf("режим %s: пробный остался доступен", mode)
		}
		e.text(t, userTg, "/start")
		if got := render(e.api.take()); strings.Contains(got, "теперь здесь") {
			t.Fatalf("режим %s, повторный /start снова про переезд:\n%s", mode, got)
		}
	}
}

// С подарком за переезд первый экран говорит, сколько дней добавлено, а срок уже с ними.
func TestStartMovesSiteSubGift(t *testing.T) {
	for _, mode := range []string{"app", "text"} {
		e := newEnv(t)
		site := &extSite{}
		e.withSite(site)
		v := e.siteUser(userTg)
		site.list = []core.ExtVless{v}
		e.set(t, "bot.mode", mode, "trial.auto", "true", "app.name", "Kivic VPN", "ext.gift_days", "7")
		e.text(t, userTg, "/start")
		got := render(e.api.take())
		if !strings.Contains(got, "Ваша подписка с сайта теперь здесь, и мы добавили к ней 7 дней в подарок. Работает до ") ||
			strings.Contains(got, "Пробный период") {
			t.Fatalf("режим %s, первый экран:\n%s", mode, got)
		}
		u, _ := e.c.UserByTg(context.Background(), userTg)
		sub, err := e.c.Sub(context.Background(), u.ID)
		if err != nil || sub.Trial || sub.PanelUUID != "site-r1" || !sub.ExpiresAt.Equal(v.ExpiresAt.AddDate(0, 0, 7)) {
			t.Fatalf("режим %s, подписка: %+v %v", mode, sub, err)
		}
	}
}

// ext.traffic_hidden: на экране подписки подписка с сайта без лимита трафика, без неё лимит с сайта.
func TestSiteSubHiddenTraffic(t *testing.T) {
	for _, c := range []struct{ hidden, row string }{
		{"true", "| Трафик | без лимита |"},
		{"false", "| Трафик | 100 ГБ |"},
	} {
		e := newEnv(t)
		site := &extSite{}
		e.withSite(site)
		site.list = []core.ExtVless{e.siteUser(userTg)}
		e.set(t, "bot.mode", "text", "trial.auto", "true", "ext.traffic_hidden", c.hidden)
		e.text(t, userTg, "/start")
		e.api.take()
		e.press(t, userTg, 5, "sub")
		if got := render(e.api.take()); !strings.Contains(got, c.row) {
			t.Fatalf("скрыт %s, экран подписки:\n%s", c.hidden, got)
		}
	}
}

// Сайт лежит: вход как обычно, с пробным.
func TestStartSiteDown(t *testing.T) {
	e := newEnv(t)
	e.withSite(&extSite{err: errors.New("timeout")})
	e.set(t, "bot.mode", "app", "trial.auto", "true", "app.name", "Kivic VPN")
	e.text(t, userTg, "/start")
	u, _ := e.c.UserByTg(context.Background(), userTg)
	if got := render(e.api.take()); !strings.Contains(got, "Пробный период уже включён") {
		t.Fatalf("первый экран при лежащем сайте:\n%s", got)
	}
	if sub, err := e.c.Sub(context.Background(), u.ID); err != nil || !sub.Trial {
		t.Fatalf("пробный не выдан: %+v %v", sub, err)
	}
}
