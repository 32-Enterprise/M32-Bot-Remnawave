package core_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
	"github.com/32-Enterprise/worker/pay/manual"
	"github.com/32-Enterprise/worker/pay/stars"
)

// consoleEnv это ядро для меню и «Нужно внимание»: ручная касса, Stars и отправка рассылок.
type consoleEnv struct{ *bcEnv }

func newConsoleEnv(t *testing.T) *consoleEnv {
	t.Helper()
	e := newEnv(t)
	for k, v := range map[string]string{"summary.tz": "UTC", "manual.enabled": "true", "manual.details": "Карта 0000"} {
		if err := e.cfg.Set(k, v); err != nil {
			t.Fatal(err)
		}
	}
	s := &coretest.Sender{}
	c := core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner,
		Sender: s, Gateways: []core.Gateway{manual.New(e.cfg), stars.New(e.cfg)}})
	return &consoleEnv{&bcEnv{env: e, c: c, sender: s}}
}

// addHelper заводит помощника с правами прямо в хранилище.
func (e *consoleEnv) addHelper(t *testing.T, tg int64, perms ...core.Perm) {
	t.Helper()
	err := e.st.Tx(context.Background(), func(tx core.Tx) error {
		return tx.SaveAdmin(core.Admin{TgID: tg, PassHash: "x", Perms: perms, CreatedAt: e.clock.Now()})
	})
	if err != nil {
		t.Fatal(err)
	}
}

// userOf отдаёт абонента с Telegram ID tg, заводит его при первом обращении.
func (e *consoleEnv) userOf(t *testing.T, tg int64) core.User {
	t.Helper()
	ctx := context.Background()
	u, err := e.c.UserByTg(ctx, tg)
	if err != nil {
		if u, err = e.c.Register(ctx, tg, "u"+fmt.Sprint(tg), "ru"); err != nil {
			t.Fatal(err)
		}
	}
	return u
}

// pending создаёт платёж ручной кассы, на который касса ещё не ответила.
func (e *consoleEnv) pending(t *testing.T, tg, amount int64) core.Payment {
	t.Helper()
	p, _, err := e.c.CreatePayment(context.Background(), e.userOf(t, tg).ID, "manual", amount)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// sub даёт абоненту подписку мимо сценариев: создана в from, кончается в until.
func (e *consoleEnv) sub(t *testing.T, tg int64, from, until time.Time) {
	t.Helper()
	u := e.userOf(t, tg)
	err := e.st.Tx(context.Background(), func(tx core.Tx) error {
		_, err := tx.SaveSub(core.Subscription{UserID: u.ID, Status: core.SubActive, PeriodDays: 30, CreatedAt: from, UpdatedAt: from, ExpiresAt: until})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

// menuLine это состояние меню строкой: пункт, которого админ не видит, прочерк.
func menuLine(m core.MenuState) string {
	num := func(p *int) string {
		if p == nil {
			return "-"
		}
		return fmt.Sprint(*p)
	}
	flag := func(p *bool) string {
		if p == nil {
			return "-"
		}
		return fmt.Sprint(*p)
	}
	gw := "-"
	if m.Gateways != nil {
		gw = fmt.Sprintf("%d/%d", m.Gateways.On, m.Gateways.All)
	}
	return fmt.Sprintf("деньги=%s кассы=%s абоненты=%s рассылка=%s miniapp=%s техработы=%s",
		num(m.PendingPays), gw, num(m.ActiveSubs), flag(m.Broadcast), flag(m.MiniApp), flag(m.Maintenance))
}

// Меню: у трёх платежей нет ответа кассы, у пункта «Деньги» число 3; живые подписки, включённые кассы, рассылка,
// режим Mini App и техработы. Каждый админ видит только числа своих экранов.
func TestMenuState(t *testing.T) {
	ctx := context.Background()
	e := newConsoleEnv(t)
	for i := range 3 {
		e.pending(t, int64(3001+i), 25000)
	}
	paid := e.pending(t, 3010, 10000)
	if err := e.c.ConfirmManual(ctx, core.AsActor(owner), paid.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.Trial(ctx, e.user.ID); err != nil {
		t.Fatal(err)
	}
	// Истёкшая подписка и созданная «завтра» живыми не считаются.
	e.sub(t, 3020, t0.Add(-60*24*time.Hour), t0.Add(-time.Second))
	e.sub(t, 3021, t0.Add(time.Second), t0.Add(30*24*time.Hour))
	e.sub(t, 3022, t0.Add(-24*time.Hour), t0.Add(time.Second))
	e.addHelper(t, 50, core.PermUsers)
	e.addHelper(t, 51, core.PermStats)
	e.addHelper(t, 52, core.PermBroadcast, core.PermPromo)
	e.addHelper(t, 53, core.HelperPerms...)

	cases := []struct {
		name  string
		actor int64
		want  string
	}{
		{"владелец", owner, "деньги=3 кассы=1/2 абоненты=2 рассылка=false miniapp=false техработы=false"},
		{"помощник с правом абонентов", 50, "деньги=- кассы=- абоненты=2 рассылка=- miniapp=- техработы=-"},
		{"помощник с правом статистики", 51, "деньги=3 кассы=- абоненты=- рассылка=- miniapp=- техработы=-"},
		{"помощник с правом рассылок", 52, "деньги=- кассы=- абоненты=- рассылка=false miniapp=- техработы=-"},
		{"помощник со всеми правами", 53, "деньги=3 кассы=- абоненты=2 рассылка=false miniapp=- техработы=-"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before := len(e.st.Audit())
			m, err := e.c.MenuState(ctx, core.AsActor(tc.actor))
			if err != nil {
				t.Fatal(err)
			}
			if got := menuLine(m); got != tc.want {
				t.Errorf("меню:\n%s\nждали:\n%s", got, tc.want)
			}
			if n := len(e.st.Audit()) - before; n != 0 {
				t.Errorf("чтение меню записало журнал: %d", n)
			}
		})
	}

	// Рассылка пошла, Stars и техработы включены, бот в режиме Mini App.
	if _, err := e.start(owner, e.draft(t, core.SegAll).ID); err != nil {
		t.Fatal(err)
	}
	for k, v := range map[string]string{"stars.enabled": "true", "maintenance.on": "true", "feature.app": "true", "bot.mode": "app"} {
		if err := e.cfg.Set(k, v); err != nil {
			t.Fatal(err)
		}
	}
	m, err := e.c.MenuState(ctx, core.AsActor(owner))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := menuLine(m), "деньги=3 кассы=2/2 абоненты=2 рассылка=true miniapp=true техработы=true"; got != want {
		t.Errorf("после включений:\n%s\nждали:\n%s", got, want)
	}
}

// Отключённый помощник и абонент меню не получают, отказ пишется в журнал.
func TestMenuStateDenied(t *testing.T) {
	ctx := context.Background()
	e := newConsoleEnv(t)
	if _, err := e.c.MenuState(ctx, core.AsActor(e.user.TgID)); !refused(err) {
		t.Errorf("абонент: %v", err)
	}
	if e.denials(e.user.TgID) != 1 {
		t.Errorf("отказ абоненту не записан: %+v", e.st.Audit())
	}
}

// denials считает отказы админу в журнале.
func (e *consoleEnv) denials(tg int64) int {
	n := 0
	for _, a := range e.st.Audit() {
		if a.AdminTg == tg && len(a.Action) > 7 && a.Action[:7] == "denied:" {
			n++
		}
	}
	return n
}
