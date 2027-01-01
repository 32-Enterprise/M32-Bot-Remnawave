package core_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

// stepPanel это панель, которая после первой страницы зовёт at: так тест кончает срок кнопки, останавливает службу
// или держит импорт посреди чтения панели.
type stepPanel struct {
	*coretest.Panel
	at func()
}

func (p stepPanel) EachUser(ctx context.Context, fn func(core.PanelPage) error) error {
	first := true
	return p.Panel.EachUser(ctx, func(pg core.PanelPage) error {
		err := fn(pg)
		if first {
			first = false
			p.at()
		}
		return err
	})
}

// importTgs это Telegram ID пользователей панели в тестах импорта после «Да».
var importTgs = []int64{2001, 2002, 2003}

// bgImport собирает ядро с панелью stepPanel, в которой три пользователя.
func bgImport(t *testing.T, at func()) (*env, *core.Core) {
	t.Helper()
	e := newEnv(t)
	c := core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: stepPanel{e.panel, at}, Notifier: e.notes, OwnerID: owner})
	for i, tg := range importTgs {
		e.listed(fmt.Sprint("r", tg), fmt.Sprint("u", tg), tg, i)
	}
	return e, c
}

// importYes просит импорт и нажимает «Да» с контекстом ctx: импорт уходит в фон.
func importYes(t *testing.T, c *core.Core, ctx context.Context) core.Pending {
	t.Helper()
	p, err := c.RequestImport(context.Background(), core.AsActor(owner))
	if err != nil {
		t.Fatal(err)
	}
	if running, err := c.AnswerConfirmRun(ctx, p.ID, owner, true); err != nil || !running {
		t.Fatalf("«Да»: идёт в фоне %v, ошибка %v", running, err)
	}
	return p
}

// confirmStatus это состояние заявки id в админке.
func confirmStatus(t *testing.T, c *core.Core, id int64) string {
	t.Helper()
	list, err := c.PendingConfirms(context.Background(), core.AsActor(owner))
	if err != nil {
		t.Fatal(err)
	}
	for _, cf := range list {
		if cf.ID == id {
			return cf.Status
		}
	}
	return ""
}

// ownerKeys это ключи сообщений, которые ушли владельцу.
func ownerKeys(e *env) []string {
	var keys []string
	for _, n := range e.notes.ToOwner {
		keys = append(keys, n.Key)
	}
	return keys
}

// Срок обработки нажатия кончился посреди чтения панели: импорт идёт до конца, итог в журнале и у владельца.
func TestImportYesOutlivesButton(t *testing.T) {
	ctx := context.Background()
	btn, expire := context.WithCancel(ctx)
	e, c := bgImport(t, expire)
	p := importYes(t, c, btn)
	c.Settle()
	for _, tg := range importTgs {
		if _, err := c.Sub(ctx, e.tgUser(t, tg).ID); err != nil {
			t.Fatalf("абонент %d без подписки: %v", tg, err)
		}
	}
	done := false
	for _, a := range e.st.Audit() {
		done = done || (a.Action == "import.panel" && a.Details["subs"] == "3")
	}
	if !done {
		t.Errorf("итог импорта не записан в журнал: %+v", e.st.Audit())
	}
	e.process(t)
	if keys := ownerKeys(e); len(keys) != 2 || keys[0] != "admin.imported" || keys[1] != "admin.changed" {
		t.Errorf("владельцу: %v", keys)
	}
	if st := confirmStatus(t, c, p.ID); st != core.ConfirmYes {
		t.Errorf("заявка в админке: %s", st)
	}
}

// Импорт после «Да» один за раз: пока он идёт, второе «Да» и пробный прогон сразу отказывают, админка видит,
// что первый идёт. Первый доходит до конца.
func TestImportYesOneAtATime(t *testing.T) {
	ctx := context.Background()
	in, release := make(chan struct{}), make(chan struct{})
	e, c := bgImport(t, func() { close(in); <-release })
	first := importYes(t, c, ctx)
	<-in
	if st := confirmStatus(t, c, first.ID); st != core.ConfirmRunning {
		t.Errorf("идущий импорт в админке: %s", st)
	}
	second, err := c.RequestImport(ctx, core.AsActor(owner))
	if err != nil {
		t.Fatal(err)
	}
	if running, err := c.AnswerConfirmRun(ctx, second.ID, owner, true); running || !errors.Is(err, core.ErrImportBusy) {
		t.Errorf("второе «Да»: идёт %v, ошибка %v", running, err)
	}
	if _, err := c.PreviewImport(ctx, core.AsActor(owner)); !errors.Is(err, core.ErrTooManyTries) {
		t.Errorf("пробный прогон во время импорта: %v", err)
	}
	close(release)
	c.Settle()
	if st := confirmStatus(t, c, first.ID); st != core.ConfirmYes {
		t.Errorf("импорт закончился, в админке: %s", st)
	}
	if st := confirmStatus(t, c, second.ID); st != core.ConfirmFailed {
		t.Errorf("второе «Да» в админке: %s", st)
	}
	for _, tg := range importTgs {
		e.tgUser(t, tg)
	}
}

// Служба остановилась посреди импорта: работа выходит, владелец узнаёт, что импорт не закончен. Повтор после
// запуска переносит всех.
func TestImportStopsWithService(t *testing.T) {
	ctx := context.Background()
	life, stop := context.WithCancel(ctx)
	e, c := bgImport(t, stop)
	c.Live(life)
	p := importYes(t, c, ctx)
	c.Settle()
	if st := confirmStatus(t, c, p.ID); st != core.ConfirmFailed {
		t.Errorf("остановленный импорт в админке: %s", st)
	}
	e.process(t)
	if n := e.notes.ToOwner; len(n) != 1 || n[0].Key != "admin.import_failed" || n[0].Vars["kind"] != "import" ||
		n[0].Vars["code"] != core.ErrInternal.Code {
		t.Fatalf("владельцу: %+v", n)
	}

	again := core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner})
	again.Live(ctx)
	importYes(t, again, ctx)
	again.Settle()
	for _, tg := range importTgs {
		if _, err := again.Sub(ctx, e.tgUser(t, tg).ID); err != nil {
			t.Fatalf("после повтора абонент %d без подписки: %v", tg, err)
		}
	}
}
