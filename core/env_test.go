package core_test

import (
	"context"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
	"github.com/32-Enterprise/worker/pay/manual"
	"github.com/32-Enterprise/worker/settings"
)

// owner это Telegram ID владельца в тестах ядра.
const owner = 1

type env struct {
	c     *core.Core
	st    coretest.Inspect
	clock *coretest.Clock
	cfg   *settings.Settings
	panel *coretest.Panel
	notes *coretest.Notifier
	user  core.User
}

// Сквады панели в тестах ядра: пробного периода, мягкого доступа и ещё один, на который их меняют.
const (
	trialSquad = "11111111-1111-4111-8111-111111111111"
	graceSquad = "22222222-2222-4222-8222-222222222222"
	otherSquad = "33333333-3333-4333-8333-333333333333"
)

// newConfig это настройки по умолчанию у настроенного бота: сквады пробного выбраны, без них пробный не выдаётся.
func newConfig(t *testing.T) *settings.Settings {
	t.Helper()
	cfg := coretest.NewConfig(t)
	if err := cfg.Set("trial.squads", trialSquad); err != nil {
		t.Fatal(err)
	}
	return cfg
}

func newEnv(t *testing.T) *env {
	t.Helper()
	st := newStore(t)
	e := &env{st: st, clock: coretest.NewClock(t0), cfg: newConfig(t),
		panel: coretest.NewPanel(), notes: &coretest.Notifier{Users: st}}
	e.c = core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner})
	u, err := e.c.Register(context.Background(), 1001, "ivan", "ru")
	if err != nil {
		t.Fatal(err)
	}
	e.user = u
	e.st.DropTasks() // событие «новый абонент» к тестам отношения не имеет
	return e
}

func (e *env) topup(t *testing.T, amount int64) {
	t.Helper()
	if _, err := e.c.AdminAdjust(context.Background(), core.AsActor(1), e.user.ID, amount, "тест"); err != nil {
		t.Fatal(err)
	}
}

func (e *env) tariff(t *testing.T, name string, periods ...core.Period) core.Tariff {
	t.Helper()
	tr, err := e.c.SaveTariff(context.Background(), core.AsActor(owner), core.Tariff{Name: name, Active: true, Periods: periods, Squads: []string{"a", "b"}})
	if err != nil {
		t.Fatal(err)
	}
	return tr
}

// periodPrice это цена срока тарифа, которую абонент видит на экране: её несёт покупка подарка.
func periodPrice(tr core.Tariff, days int) int64 {
	for _, p := range tr.Periods {
		if p.Days == days {
			return p.Price
		}
	}
	return 0
}

func (e *env) syncTasks() int {
	n := 0
	for _, task := range e.st.Tasks() {
		if task.Kind == core.KindPanelSync {
			n++
		}
	}
	return n
}

// process выполняет очередь, как воркер.
func (e *env) process(t *testing.T) {
	t.Helper()
	if _, err := e.c.ProcessDue(context.Background()); err != nil {
		t.Fatal(err)
	}
}

// bought покупает тариф на 30 дней и прогоняет очередь, чтобы абонент появился в панели.
func (e *env) bought(t *testing.T) core.Subscription {
	t.Helper()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	e.topup(t, 10000)
	if _, err := e.c.Buy(context.Background(), e.user.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	sub, err := e.c.Sub(context.Background(), e.user.ID)
	if err != nil {
		t.Fatal(err)
	}
	return sub
}

// pay проводит настоящую оплату абонента через ручную кассу: реферальные бонусы идут только за платящих.
func (e *env) pay(t *testing.T, userID, amount int64) {
	t.Helper()
	ctx := context.Background()
	for k, v := range map[string]string{"manual.enabled": "true", "manual.details": "Карта 0000"} {
		if err := e.cfg.Set(k, v); err != nil {
			t.Fatal(err)
		}
	}
	c := core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner,
		Gateways: []core.Gateway{manual.New(e.cfg)}})
	p, _, err := c.CreatePayment(ctx, userID, "manual", amount)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.ConfirmManual(ctx, core.AsActor(owner), p.ID); err != nil {
		t.Fatal(err)
	}
}

func (e *env) balance(t *testing.T) int64 {
	t.Helper()
	u, err := e.st.User(context.Background(), e.user.ID)
	if err != nil {
		t.Fatal(err)
	}
	return u.Balance
}
