package core_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
	"github.com/32-Enterprise/worker/pay/manual"
	"github.com/32-Enterprise/worker/pay/stars"
)

// newSetupEnv это свежая установка: ручная касса и Stars подключены, но выключены, нет ни названия, ни тарифов,
// ни группы уведомлений, ни контакта поддержки.
func newSetupEnv(t *testing.T) *consoleEnv {
	t.Helper()
	e := &consoleEnv{&bcEnv{env: newEnv(t), sender: &coretest.Sender{}}}
	e.rebuild(e.notes, e.panel)
	return e
}

// rebuild собирает ядро окружения заново с уведомлениями n и панелью p, хранилище и настройки те же.
func (e *consoleEnv) rebuild(n core.Notifier, p core.Panel) {
	e.c = core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: p, Notifier: n, OwnerID: owner,
		Sender: e.sender, Gateways: []core.Gateway{manual.New(e.cfg), stars.New(e.cfg)}})
}

// set ставит настройки прямо в конфиг: так их меняет любой экран админки.
func (e *consoleEnv) set(t *testing.T, kv ...string) {
	t.Helper()
	for i := 0; i+1 < len(kv); i += 2 {
		if err := e.cfg.Set(kv[i], kv[i+1]); err != nil {
			t.Fatal(err)
		}
	}
}

// setupLine это шаги строкой: плюс у сделанного, минус у несделанного, потом сколько осталось и показ.
func setupLine(s core.Setup) string {
	var parts []string
	for _, st := range s.Steps {
		mark := "-"
		if st.Done {
			mark = "+"
		}
		parts = append(parts, mark+st.Key)
	}
	return fmt.Sprintf("%s left=%d shown=%v", strings.Join(parts, " "), s.Left, s.Shown)
}

// Скрытие первой настройки и отметку проверки бота ставит только первая настройка: общий путь настроек (одна
// настройка, сброс, несколько сразу) отказывает ErrSetupElsewhere и ничего не пишет.
func TestSetupSettingsElsewhere(t *testing.T) {
	ctx := context.Background()
	as := core.AsActor(owner)
	cases := []struct {
		name string
		call func(c *core.Core) error
	}{
		{"скрыть", func(c *core.Core) error { return errOf(c.SetSetting(ctx, as, "setup.done", "true")) }},
		{"отметить проверку", func(c *core.Core) error { return errOf(c.SetSetting(ctx, as, "setup.checked_at", "1767268800")) }},
		{"сбросить отметку", func(c *core.Core) error { return errOf(c.ResetSetting(ctx, as, "setup.checked_at")) }},
		{"вместе с другой настройкой", func(c *core.Core) error {
			return errOf(c.SetSettings(ctx, as, map[string]string{"setup.done": "true", "trial.days": "5"}))
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t)
			if err := tc.call(e.c); !errors.Is(err, core.ErrSetupElsewhere) {
				t.Fatalf("ждали ErrSetupElsewhere, получили %v", err)
			}
			for _, key := range []string{"setup.done", "setup.checked_at", "trial.days"} {
				if v, ok := e.st.StoredSetting(key); ok {
					t.Errorf("%s записана: %q", key, v)
				}
			}
			if e.cfg.Bool("setup.done") || e.cfg.Int("setup.checked_at") != 0 || e.cfg.Int("trial.days") != 3 {
				t.Error("отказ поменял настройки в памяти")
			}
		})
	}
}

// Шаги первой настройки считаются по живому состоянию: что владелец сделал на любом экране, то и отмечено.
// Показ: не скрыта, оплаченных покупок не было, и что-то ещё не сделано.
func TestSetupState(t *testing.T) {
	ctx := context.Background()
	as := core.AsActor(owner)
	named := func(t *testing.T, e *consoleEnv) { e.set(t, "app.name", "Север") }
	tariff := func(t *testing.T, e *consoleEnv) { e.tariff(t, "Месяц", core.Period{Days: 30, Price: 19900}) }
	hiddenTariff := func(t *testing.T, e *consoleEnv) {
		tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 19900})
		tr.Active = false
		if _, err := e.c.SaveTariff(ctx, as, tr); err != nil {
			t.Fatal(err)
		}
	}
	manualOn := func(t *testing.T, e *consoleEnv) {
		e.set(t, "manual.enabled", "true", "manual.details", "Карта 0000")
	}
	contact := func(t *testing.T, e *consoleEnv) { e.set(t, "support.contact", "@help_desk") }
	group := func(t *testing.T, e *consoleEnv) {
		code, err := e.c.NewChatCode(ctx, as)
		if err != nil {
			t.Fatal(err)
		}
		if err := e.c.BindChat(ctx, as, -100500, code); err != nil {
			t.Fatal(err)
		}
		e.process(t)
	}
	checked := func(t *testing.T, e *consoleEnv) { e.set(t, "setup.checked_at", "1767268800") }
	pay := func(t *testing.T, e *consoleEnv) core.Payment {
		manualOn(t, e)
		p := e.pending(t, 3001, 50000)
		if err := e.c.ConfirmPayment(ctx, as, p.ID); err != nil {
			t.Fatal(err)
		}
		return p
	}
	inTx := func(t *testing.T, e *consoleEnv, fn func(tx core.Tx) (bool, error)) {
		err := e.st.Tx(ctx, func(tx core.Tx) error {
			ok, err := fn(tx)
			if err == nil && !ok {
				err = errors.New("платёж не в том состоянии")
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	steps := func(fs ...func(*testing.T, *consoleEnv)) func(*testing.T, *consoleEnv) {
		return func(t *testing.T, e *consoleEnv) {
			for _, f := range fs {
				f(t, e)
			}
		}
	}
	cases := []struct {
		name  string
		setup func(*testing.T, *consoleEnv)
		want  string
	}{
		{"свежая установка", nil, "-brand -tariffs -gateway -support -check left=5 shown=true"},
		{"название задано", named, "+brand -tariffs -gateway -support -check left=4 shown=true"},
		{"активный тариф со сроком", tariff, "-brand +tariffs -gateway -support -check left=4 shown=true"},
		{"тариф снят с продажи", hiddenTariff, "-brand -tariffs -gateway -support -check left=5 shown=true"},
		{"касса без ключей", func(t *testing.T, e *consoleEnv) { e.set(t, "manual.enabled", "true") },
			"-brand -tariffs -gateway -support -check left=5 shown=true"},
		{"ключи есть, касса выключена", func(t *testing.T, e *consoleEnv) { e.set(t, "manual.details", "Карта 0000") },
			"-brand -tariffs -gateway -support -check left=5 shown=true"},
		{"касса, которой можно заплатить", manualOn, "-brand -tariffs +gateway -support -check left=4 shown=true"},
		{"поддержка контактом", contact, "-brand -tariffs -gateway +support -check left=4 shown=true"},
		{"поддержка в группе", group, "-brand -tariffs -gateway +support -check left=4 shown=true"},
		{"группа без темы поддержки", steps(group, func(t *testing.T, e *consoleEnv) { e.set(t, "notify.support", "false") }),
			"-brand -tariffs -gateway -support -check left=5 shown=true"},
		{"раздел поддержки выключен", steps(contact, func(t *testing.T, e *consoleEnv) { e.set(t, "feature.support", "false") }),
			"-brand -tariffs -gateway -support -check left=5 shown=true"},
		{"проверка прошла", checked, "-brand -tariffs -gateway -support +check left=4 shown=true"},
		{"бренд и тарифы", steps(named, tariff), "+brand +tariffs -gateway -support -check left=3 shown=true"},
		{"бот уже продаёт", func(t *testing.T, e *consoleEnv) { pay(t, e) },
			"-brand -tariffs +gateway -support -check left=4 shown=false"},
		{"оплата возвращена", func(t *testing.T, e *consoleEnv) {
			p := pay(t, e)
			inTx(t, e, func(tx core.Tx) (bool, error) { return tx.MarkRefunded(p.ID, e.clock.Now()) })
		}, "-brand -tariffs +gateway -support -check left=4 shown=false"},
		{"платёж ждёт оплаты", func(t *testing.T, e *consoleEnv) { manualOn(t, e); e.pending(t, 3001, 50000) },
			"-brand -tariffs +gateway -support -check left=4 shown=true"},
		{"возврат без оплаты", func(t *testing.T, e *consoleEnv) {
			manualOn(t, e)
			p := e.pending(t, 3001, 50000)
			inTx(t, e, func(tx core.Tx) (bool, error) { return tx.SetPaymentStatus(p.ID, core.PayPending, core.PayRefunded) })
		}, "-brand -tariffs +gateway -support -check left=4 shown=true"},
		{"скрыта", func(t *testing.T, e *consoleEnv) { e.set(t, "setup.done", "true") },
			"-brand -tariffs -gateway -support -check left=5 shown=false"},
		{"всё сделано", steps(named, tariff, manualOn, contact, checked),
			"+brand +tariffs +gateway +support +check left=0 shown=false"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newSetupEnv(t)
			if tc.setup != nil {
				tc.setup(t, e)
			}
			before := len(e.st.Audit())
			got, err := e.c.SetupState(ctx, as)
			if err != nil {
				t.Fatal(err)
			}
			if line := setupLine(got); line != tc.want {
				t.Errorf("шаги:\n%s\nждали:\n%s", line, tc.want)
			}
			if n := len(e.st.Audit()) - before; n != 0 {
				t.Errorf("чтение шагов записало журнал: %d", n)
			}
		})
	}
}

// Каждый шаг ведёт на свой экран админки, проверка делается на экране первой настройки. Помощнику шаги не отдаются.
func TestSetupStateScreens(t *testing.T) {
	ctx := context.Background()
	e := newSetupEnv(t)
	got, err := e.c.SetupState(ctx, core.AsActor(owner))
	if err != nil {
		t.Fatal(err)
	}
	var screens []string
	for _, st := range got.Steps {
		screens = append(screens, st.Key+">"+st.Screen+" "+st.Target)
	}
	want := "brand>miniapp ; tariffs>tariffs ; gateway>gateways ; support>settings support.contact; check> "
	if line := strings.Join(screens, "; "); line != want {
		t.Errorf("экраны шагов:\n%s\nждали:\n%s", line, want)
	}
	e.addHelper(t, 50, core.HelperPerms...)
	if _, err := e.c.SetupState(ctx, core.AsActor(50)); !errors.Is(err, core.ErrOwnerOnly) {
		t.Fatalf("помощник: ждали ErrOwnerOnly, получили %v", err)
	}
	if deniedAudit(e.env, 50, "setup.get") != 1 {
		t.Error("отказ помощнику не записан в журнал")
	}
}

// Пока первая настройка показывается, владелец видит в «Нужно внимание» сигнал с числом оставшихся шагов,
// последним в списке ядра. Помощнику сигнала нет.
func TestAttentionSetup(t *testing.T) {
	ctx := context.Background()
	as := core.AsActor(owner)
	const fresh = "no_chat>notifications n=1; no_support>settings support.contact «» n=1; setup>setup n=5"
	cases := []struct {
		name  string
		setup func(*testing.T, *consoleEnv)
		actor int64
		want  string
	}{
		{"свежая установка", nil, owner, fresh},
		{"сделаны бренд и тарифы", func(t *testing.T, e *consoleEnv) {
			e.set(t, "app.name", "Север")
			e.tariff(t, "Месяц", core.Period{Days: 30, Price: 19900})
		}, owner, "no_chat>notifications n=1; no_support>settings support.contact «» n=1; setup>setup n=3"},
		{"помощник со всеми правами", nil, 50, ""},
		{"скрыта", func(t *testing.T, e *consoleEnv) { e.set(t, "setup.done", "true") }, owner,
			"no_chat>notifications n=1; no_support>settings support.contact «» n=1"},
		{"бот уже продаёт", func(t *testing.T, e *consoleEnv) {
			e.set(t, "manual.enabled", "true", "manual.details", "Карта 0000")
			p := e.pending(t, 3001, 50000)
			if err := e.c.ConfirmPayment(ctx, as, p.ID); err != nil {
				t.Fatal(err)
			}
		}, owner, "no_chat>notifications n=1; no_support>settings support.contact «» n=1"},
		{"всё сделано", func(t *testing.T, e *consoleEnv) {
			e.setupRest(t)
			e.set(t, "setup.checked_at", "1767268800")
		}, owner, "no_chat>notifications n=1"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newSetupEnv(t)
			if tc.setup != nil {
				tc.setup(t, e)
			}
			if tc.actor != owner {
				e.addHelper(t, tc.actor, core.HelperPerms...)
			}
			got, err := e.c.Attention(ctx, core.AsActor(tc.actor))
			if err != nil {
				t.Fatal(err)
			}
			if line := signalsLine(got); line != tc.want {
				t.Errorf("сигналы:\n%s\nждали:\n%s", line, tc.want)
			}
		})
	}
}

// Меню отдаёт владельцу число оставшихся шагов, пока первая настройка показывается, иначе ничего: по этому числу
// админка при первом входе открывает первую настройку.
func TestMenuStateSetup(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name  string
		setup func(*testing.T, *consoleEnv)
		actor int64
		want  string
	}{
		{"свежая установка", nil, owner, "5"},
		{"сделаны бренд и тарифы", func(t *testing.T, e *consoleEnv) {
			e.set(t, "app.name", "Север")
			e.tariff(t, "Месяц", core.Period{Days: 30, Price: 19900})
		}, owner, "3"},
		{"помощник со всеми правами", nil, 50, "-"},
		{"скрыта", func(t *testing.T, e *consoleEnv) { e.set(t, "setup.done", "true") }, owner, "-"},
		{"бот уже продаёт", func(t *testing.T, e *consoleEnv) {
			e.set(t, "manual.enabled", "true", "manual.details", "Карта 0000")
			p := e.pending(t, 3001, 50000)
			if err := e.c.ConfirmPayment(ctx, core.AsActor(owner), p.ID); err != nil {
				t.Fatal(err)
			}
		}, owner, "-"},
		{"всё сделано", func(t *testing.T, e *consoleEnv) {
			e.setupRest(t)
			e.set(t, "setup.checked_at", "1767268800")
		}, owner, "-"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newSetupEnv(t)
			if tc.setup != nil {
				tc.setup(t, e)
			}
			if tc.actor != owner {
				e.addHelper(t, tc.actor, core.HelperPerms...)
			}
			m, err := e.c.MenuState(ctx, core.AsActor(tc.actor))
			if err != nil {
				t.Fatal(err)
			}
			got := "-"
			if m.SetupLeft != nil {
				got = fmt.Sprint(*m.SetupLeft)
			}
			if got != tc.want {
				t.Errorf("шагов в меню %s, ждали %s", got, tc.want)
			}
		})
	}
}
