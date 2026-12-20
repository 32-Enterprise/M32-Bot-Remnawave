package core_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

// queueSpy это панель, которая в момент вызова смотрит, лежит ли действие в очереди: задача пишется до панели.
type queueSpy struct {
	*coretest.Panel
	st     coretest.Inspect
	queued []int
}

func (p *queueSpy) seen() { p.queued = append(p.queued, p.st.Pending(core.KindPanelOp)) }

func (p *queueSpy) DeleteDevice(ctx context.Context, u core.PanelUser, hwid string) error {
	p.seen()
	return p.Panel.DeleteDevice(ctx, u, hwid)
}

func (p *queueSpy) ResetDevices(ctx context.Context, u core.PanelUser) error {
	p.seen()
	return p.Panel.ResetDevices(ctx, u)
}

func (p *queueSpy) RevokeLink(ctx context.Context, u core.PanelUser) (core.PanelResult, error) {
	p.seen()
	return p.Panel.RevokeLink(ctx, u)
}

// Действия абонента и админа с панелью идут через очередь: задача записана до вызова панели, после успеха закрыта.
func TestPanelOpsGoThroughQueue(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	sub := e.bought(t)
	spy := &queueSpy{Panel: e.panel, st: e.st}
	e.c = core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: spy, Notifier: e.notes, OwnerID: owner})
	e.panel.AddDevice(sub.PanelUUID, "a")
	e.panel.AddDevice(sub.PanelUUID, "b")

	if err := e.c.DeleteDevice(ctx, e.user.ID, "a"); err != nil {
		t.Fatal(err)
	}
	if list, _ := e.c.Devices(ctx, e.user.ID); len(list) != 1 {
		t.Fatalf("устройство не отвязано: %+v", list)
	}
	if err := e.c.ResetDevices(ctx, e.user.ID); err != nil {
		t.Fatal(err)
	}
	fresh, err := e.c.RevokeLink(ctx, e.user.ID)
	if err != nil || fresh.SubURL == sub.SubURL {
		t.Fatalf("ссылка: %v %v", fresh.SubURL, err)
	}
	if err := e.c.AdminResetDevices(ctx, core.AsActor(owner), e.user.ID); err != nil {
		t.Fatal(err)
	}
	if err := e.c.AdminRevokeLink(ctx, core.AsActor(owner), e.user.ID); err != nil {
		t.Fatal(err)
	}
	if len(spy.queued) != 5 {
		t.Fatalf("вызовов панели %d", len(spy.queued))
	}
	for i, n := range spy.queued {
		if n != 1 {
			t.Fatalf("вызов %d: задач в очереди %d, панель позвали без задачи", i, n)
		}
	}
	if n := e.st.Pending(core.KindPanelOp); n != 0 {
		t.Fatalf("выполненные действия остались в очереди: %d", n)
	}
	saved, _ := e.c.Sub(ctx, e.user.ID)
	if got, _ := e.panel.Get(ctx, core.PanelUser{Ref: sub.PanelUUID, TgID: e.user.TgID}); saved.SubURL != got.SubURL {
		t.Fatalf("в базе %s, в панели %s", saved.SubURL, got.SubURL)
	}
}

// Панель не ответила: абонент получает ErrPanelDown, ничего не поменялось, задача закрыта и сама не повторится.
func TestPanelOpDownChangesNothing(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	sub := e.bought(t)
	e.panel.AddDevice(sub.PanelUUID, "a")
	if err := e.c.RenameDevice(ctx, e.user.ID, "a", "Телефон"); err != nil {
		t.Fatal(err)
	}
	e.panel.SetDown(true)
	if err := e.c.DeleteDevice(ctx, e.user.ID, "a"); !errors.Is(err, core.ErrPanelDown) {
		t.Fatalf("удаление: %v", err)
	}
	if err := e.c.ResetDevices(ctx, e.user.ID); !errors.Is(err, core.ErrPanelDown) {
		t.Fatalf("сброс: %v", err)
	}
	if _, err := e.c.RevokeLink(ctx, e.user.ID); !errors.Is(err, core.ErrPanelDown) {
		t.Fatalf("ссылка: %v", err)
	}
	if n := e.st.Pending(core.KindPanelOp); n != 0 {
		t.Fatalf("неудавшееся действие ждёт повтора: %d", n)
	}
	e.panel.SetDown(false)
	e.clock.Add(time.Hour)
	e.process(t)
	list, _ := e.c.Devices(ctx, e.user.ID)
	if len(list) != 1 || list[0].Name != "Телефон" {
		t.Fatalf("устройство или его имя пропало: %+v", list)
	}
	if s, _ := e.c.Sub(ctx, e.user.ID); s.SubURL != sub.SubURL {
		t.Fatal("ссылка сменилась после отказа")
	}
}

// Панель перевыпустила ссылку, а запись в базу упала: задача остаётся, воркер доводит базу до панели.
func TestRevokeSaveFailedRetried(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	e.bought(t)
	bad := int64(0)
	c := core.New(core.Deps{Store: saveFailStore{Store: e.st, user: &bad}, Clock: e.clock, Config: e.cfg, Panel: e.panel,
		Notifier: e.notes, OwnerID: owner})
	bad = e.user.ID
	if _, err := c.RevokeLink(ctx, e.user.ID); err == nil {
		t.Fatal("ссылка не записана, а ошибки нет")
	}
	if n := e.st.Pending(core.KindPanelOp); n != 1 {
		t.Fatalf("задача не ждёт повтора: %d", n)
	}
	bad = 0
	e.clock.Add(time.Hour)
	if _, err := c.ProcessDue(ctx); err != nil {
		t.Fatal(err)
	}
	saved, _ := e.c.Sub(ctx, e.user.ID)
	if got, _ := e.panel.Get(ctx, core.PanelUser{Ref: saved.PanelUUID, TgID: e.user.TgID}); saved.SubURL != got.SubURL {
		t.Fatalf("в базе %s, в панели %s", saved.SubURL, got.SubURL)
	}
	if n := e.st.Pending(core.KindPanelOp); n != 0 {
		t.Fatalf("задача не закрыта: %d", n)
	}
}

// Чтение для показа идёт в панель напрямую: ошибка панели даёт понятный код, сценарий не падает и ничего не пишет.
func TestPanelReadsDownGiveCode(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	sub := e.bought(t)
	e.panel.AddDevice(sub.PanelUUID, "a")
	e.panel.SetDown(true)
	if _, err := e.c.Devices(ctx, e.user.ID); !errors.Is(err, core.ErrPanelDown) {
		t.Fatalf("устройства: %v", err)
	}
	if err := e.c.RenameDevice(ctx, e.user.ID, "a", "Ноутбук"); !errors.Is(err, core.ErrPanelDown) {
		t.Fatalf("имя: %v", err)
	}
	if _, err := e.c.PanelSquads(ctx, core.AsActor(owner)); !errors.Is(err, core.ErrPanelDown) {
		t.Fatalf("сквады: %v", err)
	}
	if _, err := e.c.ImportPanel(ctx, core.AsActor(owner), true); err == nil {
		t.Fatal("импорт без панели прошёл")
	}
	e.panel.SetDown(false)
	if list, _ := e.c.Devices(ctx, e.user.ID); len(list) != 1 || list[0].Name != "" {
		t.Fatalf("имя записано без проверки в панели: %+v", list)
	}
}

// Панель без адреса сквадов (404) списка не даст, как и лежащая: ErrPanelDown, а не «не найдено».
func TestPanelSquadsNoAddressIsDown(t *testing.T) {
	e := newEnv(t)
	e.panel.NoSquads = true
	if _, err := e.c.PanelSquads(context.Background(), core.AsActor(owner)); !errors.Is(err, core.ErrPanelDown) {
		t.Fatalf("сквады: %v", err)
	}
}

// cancelPanel это панель, ответа которой абонент не дождался: первый перевыпуск ссылки обрывает ctx обработчика,
// как его срок в 15 секунд при зависшей панели, и отдаёт ошибку. Дальше панель работает.
type cancelPanel struct {
	*coretest.Panel
	cancel  func()
	revokes int
}

func (p *cancelPanel) RevokeLink(ctx context.Context, u core.PanelUser) (core.PanelResult, error) {
	p.revokes++
	if p.revokes == 1 {
		p.cancel()
		return core.PanelResult{}, ctx.Err()
	}
	return p.Panel.RevokeLink(ctx, u)
}

// Перевыпуск ссылки из бота упёрся в срок обработчика: абонент получает ErrPanelDown, задача закрыта, и воркер
// через 2 минуты не меняет ссылку сам. Иначе ссылка, полученная вторым нажатием, молча перестала бы работать.
func TestRevokeTimeoutClosesTask(t *testing.T) {
	e := newEnv(t)
	sub := e.bought(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	p := &cancelPanel{Panel: e.panel, cancel: cancel}
	c := core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: p, Notifier: e.notes, OwnerID: owner})
	if _, err := c.RevokeLink(ctx, e.user.ID); !errors.Is(err, core.ErrPanelDown) {
		t.Fatalf("ждали ErrPanelDown, получили %v", err)
	}
	if n := e.st.Pending(core.KindPanelOp); n != 0 {
		t.Fatalf("неудавшийся перевыпуск ждёт повтора: %d", n)
	}
	e.clock.Add(3 * time.Minute)
	if _, err := c.ProcessDue(context.Background()); err != nil {
		t.Fatal(err)
	}
	if p.revokes != 1 {
		t.Fatalf("ссылку перевыпустили без нажатия: вызовов %d", p.revokes)
	}
	if s, _ := c.Sub(context.Background(), e.user.ID); s.SubURL != sub.SubURL {
		t.Fatalf("ссылка сменилась без нажатия: было %s, стало %s", sub.SubURL, s.SubURL)
	}
}
