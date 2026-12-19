package core_test

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

// ownerNotifier это уведомления, у которых сообщение владельцу в личку не уходит, если err не пустая:
// так отвечает Telegram, когда владелец не начинал диалог с ботом.
type ownerNotifier struct {
	*coretest.Notifier
	err error
}

func (n ownerNotifier) Owner(ctx context.Context, t core.AdminTask) error {
	if n.err != nil {
		return n.err
	}
	return n.Notifier.Owner(ctx, t)
}

// barePanel это панель без списка сквадов: лёгкого запроса для проверки у неё нет.
type barePanel struct{ core.Panel }

// setupRest делает четыре шага первой настройки до проверки бота: название, тариф, касса и контакт поддержки.
func (e *consoleEnv) setupRest(t *testing.T) {
	t.Helper()
	e.set(t, "app.name", "Север", "manual.enabled", "true", "manual.details", "Карта 0000", "support.contact", "@help_desk")
	e.tariff(t, "Месяц", core.Period{Days: 30, Price: 19900})
}

// checkLine это итог проверки строкой: части по порядку с кодом причины, прошла ли проверка целиком.
func checkLine(r core.SetupCheckResult) string {
	var parts []string
	for _, p := range r.Parts {
		got := "ok"
		if !p.OK {
			got = p.Reason
		}
		parts = append(parts, p.Key+":"+got)
	}
	return fmt.Sprintf("%s ok=%v", strings.Join(parts, " "), r.OK)
}

// Проверка бота спрашивает панель и шлёт владельцу сообщение по ключу. Итог по частям кодами причин без текста
// ошибок, отметка о проверке только при успехе обеих частей, и тогда же первая настройка скрывается сама, если
// остальные шаги сделаны. Каждая проверка пишет одну запись журнала.
func TestSetupCheck(t *testing.T) {
	ctx := context.Background()
	const secret = "7000000001:AAHsecretBotToken"
	blocked := errors.New("tg: https://api.telegram.org/bot" + secret + "/sendMessage: Forbidden: bot can't initiate conversation with a user")
	cases := []struct {
		name     string
		down     bool  // панель не отвечает
		bare     bool  // у панели нет лёгкого запроса
		sendErr  error // Telegram не принял сообщение
		rest     bool  // остальные четыре шага сделаны
		want     string
		wantDone bool // первая настройка скрылась сама
	}{
		{name: "всё прошло", want: "panel:ok message:ok ok=true"},
		{name: "панель не отвечает", down: true, want: "panel:down message:ok ok=false"},
		{name: "сообщение не ушло", sendErr: blocked, want: "panel:ok message:not_sent ok=false"},
		{name: "ничего не прошло", down: true, sendErr: blocked, want: "panel:down message:not_sent ok=false"},
		{name: "панель без лёгкого запроса", bare: true, want: "panel:down message:ok ok=false"},
		{name: "остальное сделано: настройка скрывается сама", rest: true, want: "panel:ok message:ok ok=true", wantDone: true},
		{name: "остальное сделано, проверка не прошла", rest: true, down: true, want: "panel:down message:ok ok=false"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newSetupEnv(t)
			if tc.rest {
				e.setupRest(t)
			}
			var p core.Panel = e.panel
			if tc.bare {
				p = barePanel{e.panel}
			}
			e.panel.SetDown(tc.down)
			e.rebuild(ownerNotifier{e.notes, tc.sendErr}, p)
			before := len(e.st.Audit())

			res, err := e.c.SetupCheck(ctx, core.AsActor(owner))
			if err != nil {
				t.Fatal(err)
			}
			if line := checkLine(res); line != tc.want {
				t.Errorf("итог:\n%s\nждали:\n%s", line, tc.want)
			}
			sent := e.notes.ToOwner
			if tc.sendErr == nil && (len(sent) != 1 || sent[0].Key != "admin.setup_check") {
				t.Errorf("владельцу ушло %+v, ждали одно сообщение admin.setup_check", sent)
			}
			stored, ok := e.st.StoredSetting("setup.checked_at")
			if want := strconv.FormatInt(e.clock.Now().Unix(), 10); res.OK != (ok && stored == want) {
				t.Errorf("отметка проверки %q (%v), проверка прошла %v", stored, ok, res.OK)
			}
			if step := res.Setup.Steps[4]; step.Key != core.StepCheck || step.Done != res.OK {
				t.Errorf("шаг проверки после неё %+v, проверка прошла %v", step, res.OK)
			}
			if _, done := e.st.StoredSetting("setup.done"); done != tc.wantDone || e.cfg.Bool("setup.done") != tc.wantDone {
				t.Errorf("первая настройка скрыта %v, ждали %v", done, tc.wantDone)
			}
			if tc.wantDone && (res.Setup.Left != 0 || res.Setup.Shown) {
				t.Errorf("после проверки осталось %d, показ %v", res.Setup.Left, res.Setup.Shown)
			}
			audit := e.st.Audit()[before:]
			if len(audit) != 1 || audit[0].Action != "setup.check" || audit[0].AdminTg != owner {
				t.Fatalf("журнал: %+v, ждали одну запись setup.check", audit)
			}
			for _, p := range res.Parts {
				if got := audit[0].Details[p.Key]; got != strconv.FormatBool(p.OK) {
					t.Errorf("в журнале %s=%q, а часть прошла %v", p.Key, got, p.OK)
				}
			}
			// Текст ошибки внешней системы с токеном не попадает ни в итог, ни в журнал.
			for what, text := range map[string]string{"итог": fmt.Sprintf("%+v", res), "журнал": fmt.Sprintf("%+v", audit)} {
				if strings.Contains(text, secret) || strings.Contains(text, "Forbidden") || strings.Contains(text, coretest.ErrPanelDown.Error()) {
					t.Errorf("%s несёт текст ошибки: %s", what, text)
				}
			}
		})
	}
}

// Шаг «Проверка бота» сделан, пока прошла последняя проверка: следующая неудачная снимает отметку.
func TestSetupCheckAgain(t *testing.T) {
	ctx := context.Background()
	e := newSetupEnv(t)
	if res, err := e.c.SetupCheck(ctx, core.AsActor(owner)); err != nil || !res.OK {
		t.Fatalf("первая проверка: %+v, %v", res, err)
	}
	e.panel.SetDown(true)
	res, err := e.c.SetupCheck(ctx, core.AsActor(owner))
	if err != nil || res.OK {
		t.Fatalf("вторая проверка: %+v, %v", res, err)
	}
	if v, ok := e.st.StoredSetting("setup.checked_at"); ok || e.cfg.Int("setup.checked_at") != 0 {
		t.Errorf("отметка осталась после неудачной проверки: %q", v)
	}
	st, err := e.c.SetupState(ctx, core.AsActor(owner))
	if err != nil || setupLine(st) != "-brand -tariffs -gateway -support -check left=5 shown=true" {
		t.Errorf("шаги после неудачной проверки: %s (%v)", setupLine(st), err)
	}
}

// Проверку запускает только владелец: помощнику отказ в журнал, ни панель, ни Telegram не спрашиваются.
func TestSetupCheckHelper(t *testing.T) {
	ctx := context.Background()
	e := newSetupEnv(t)
	e.addHelper(t, 50, core.HelperPerms...)
	calls := e.panel.Calls
	if _, err := e.c.SetupCheck(ctx, core.AsActor(50)); !errors.Is(err, core.ErrOwnerOnly) {
		t.Fatalf("ждали ErrOwnerOnly, получили %v", err)
	}
	if e.panel.Calls != calls || len(e.notes.ToOwner) != 0 {
		t.Errorf("отказ спросил панель (%d) или отправил сообщение (%d)", e.panel.Calls-calls, len(e.notes.ToOwner))
	}
	if deniedAudit(e.env, 50, "setup.check") != 1 {
		t.Error("отказ не записан в журнал")
	}
	if _, ok := e.st.StoredSetting("setup.checked_at"); ok {
		t.Error("отказ записал отметку проверки")
	}
}

// «Скрыть настройку» ставит отметку и пишет журнал одной транзакцией: первая настройка больше не показывается,
// хотя шаги не сделаны. Помощнику отказ в журнал, ничего не меняется.
func TestSetupHide(t *testing.T) {
	ctx := context.Background()
	e := newSetupEnv(t)
	e.addHelper(t, 50, core.HelperPerms...)
	if _, err := e.c.SetupHide(ctx, core.AsActor(50)); !errors.Is(err, core.ErrOwnerOnly) {
		t.Fatalf("помощник: ждали ErrOwnerOnly, получили %v", err)
	}
	if _, ok := e.st.StoredSetting("setup.done"); ok || deniedAudit(e.env, 50, "setup.hide") != 1 {
		t.Fatal("отказ помощнику скрыл настройку или не записан в журнал")
	}
	before := len(e.st.Audit())
	got, err := e.c.SetupHide(ctx, core.AsActor(owner))
	if err != nil {
		t.Fatal(err)
	}
	if line := setupLine(got); line != "-brand -tariffs -gateway -support -check left=5 shown=false" {
		t.Errorf("после скрытия: %s", line)
	}
	if v, ok := e.st.StoredSetting("setup.done"); !ok || v != "true" || !e.cfg.Bool("setup.done") {
		t.Errorf("отметка скрытия %q (%v)", v, ok)
	}
	audit := e.st.Audit()[before:]
	if len(audit) != 1 || audit[0].Action != "setup.hide" || audit[0].AdminTg != owner {
		t.Errorf("журнал: %+v, ждали одну запись setup.hide", audit)
	}
	st, err := e.c.SetupState(ctx, core.AsActor(owner))
	if err != nil || st.Shown {
		t.Errorf("после скрытия показ %v (%v)", st.Shown, err)
	}
}
