package core_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// giftEnv это окружение со своим сайтом и подарком 7 дней за переезд.
func giftEnv(t *testing.T) (*env, *fakeSite) {
	t.Helper()
	e, site := extEnv(t)
	if err := e.cfg.Set("ext.gift_days", "7"); err != nil {
		t.Fatal(err)
	}
	return e, site
}

// Вход в бота: подписка переезжает, к сроку с сайта сразу добавлено 7 дней, панель получает новый срок, а имя,
// трафик, устройства и сквады пользователя сайта остаются как были.
func TestExtGiftOnStart(t *testing.T) {
	ctx := context.Background()
	e, site := giftEnv(t)
	u, err := e.c.Register(ctx, 2001, "petr", "ru")
	if err != nil {
		t.Fatal(err)
	}
	e.st.DropTasks()
	en := e.cabinetUser("r1", "kv_site_1")
	site.list = []core.ExtVless{offer(11, 2001, en)}

	m, moved, err := e.c.ExtPullUser(ctx, u)
	if err != nil || !moved || m.Gift != 7 {
		t.Fatalf("вход: %+v %v %v", m, moved, err)
	}
	want := en.ExpireAt.AddDate(0, 0, 7)
	if !m.Sub.ExpiresAt.Equal(want) || m.Sub.Status != core.SubActive || !m.Sub.Imported || m.Sub.Trial || m.Sub.PanelUUID != "r1" {
		t.Fatalf("подписка: %+v", m.Sub)
	}
	if got, _ := e.c.Sub(ctx, u.ID); !got.ExpiresAt.Equal(want) {
		t.Fatalf("в базе срок %v, ждали %v", got.ExpiresAt, want)
	}
	if e.st.Pending(core.KindNotifyUser) != 0 {
		t.Fatal("уведомление при входе: абонент и так видит экран")
	}
	if e.syncTasks() != 1 {
		t.Fatalf("задач синхронизации: %d", e.syncTasks())
	}
	if got := site.movedIDs(); !slices.Equal(got, []int64{11}) {
		t.Fatalf("сайту сказали: %v", got)
	}
	e.process(t)
	p, ok := e.panel.User("kv_site_1")
	if !ok {
		t.Fatal("пользователь сайта переименован в панели")
	}
	if p.Ref != "r1" || !p.ExpireAt.Equal(want) || !p.Enabled || p.TrafficBytes != 50*gb || p.Reset != "MONTH" ||
		p.Devices != 0 || !slices.Equal(p.Squads, []string{"vless-sq"}) || p.TgID != 2001 {
		t.Fatalf("панель после подарка: %+v", p)
	}
}

// Абонент бота: задача переносит подписку, дарит 7 дней и пишет об этом. Подарок один раз: следующая подписка
// с сайта после конца первой переезжает без него.
func TestExtGiftOnce(t *testing.T) {
	ctx := context.Background()
	e, site := giftEnv(t)
	e.reg(t, 2001)
	en := e.cabinetUser("r1", "kv_site_1")
	site.list = []core.ExtVless{offer(11, 2001, en)}
	if n, err := e.c.ExtPull(ctx); err != nil || n != 1 {
		t.Fatalf("переезд: %d %v", n, err)
	}
	u, sub := e.userSub(t, 2001)
	if !sub.ExpiresAt.Equal(en.ExpireAt.AddDate(0, 0, 7)) {
		t.Fatalf("срок с подарком: %v", sub.ExpiresAt)
	}
	e.process(t)
	if e.notesTo(u.ID, "notify.ext_moved_gift") != 1 || e.notesTo(u.ID, "notify.ext_moved") != 0 {
		t.Fatalf("уведомления: %+v", e.notes.ToUsers)
	}
	if v := e.notes.ToUsers[0].Vars; v["days"] != "7" || v["until"] != sub.ExpiresAt.Format("02.01.2006") {
		t.Fatalf("уведомление: %+v", v)
	}

	e.clock.Add(sub.ExpiresAt.Sub(e.clock.Now()) + time.Hour)
	if _, err := e.c.ExpireDue(ctx); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	en2 := e.cabinetUser("r2", "kv_site_2")
	en2.ExpireAt = e.clock.Now().AddDate(0, 1, 0)
	e.panel.Edit("kv_site_2", func(p *core.PanelUser) { p.ExpireAt = en2.ExpireAt })
	site.list = []core.ExtVless{offer(12, 2001, en2)}
	if n, err := e.c.ExtPull(ctx); err != nil || n != 1 {
		t.Fatalf("второй переезд: %d %v", n, err)
	}
	_, again := e.userSub(t, 2001)
	if again.ID != sub.ID || again.PanelUUID != "r2" || !again.ExpiresAt.Equal(en2.ExpireAt) {
		t.Fatalf("второй переезд с подарком: %+v", again)
	}
	e.process(t)
	if e.notesTo(u.ID, "notify.ext_moved_gift") != 1 || e.notesTo(u.ID, "notify.ext_moved") != 1 {
		t.Fatalf("уведомления после второго переезда: %+v", e.notes.ToUsers)
	}
	if p, _ := e.panel.User("kv_site_2"); !p.ExpireAt.Equal(en2.ExpireAt) {
		t.Fatalf("срок второй подписки в панели: %v", p.ExpireAt)
	}
}

// Сайт не принял отметку: следующий круг только говорит сайту, второго подарка нет.
func TestExtGiftRetryNoDouble(t *testing.T) {
	ctx := context.Background()
	e, site := giftEnv(t)
	e.reg(t, 2001)
	en := e.cabinetUser("r1", "kv_site_1")
	site.list = []core.ExtVless{offer(11, 2001, en)}
	site.movedErr = errors.New("сайт лежит")
	if _, err := e.c.ExtPull(ctx); err != nil {
		t.Fatal(err)
	}
	site.movedErr = nil
	if _, err := e.c.ExtPull(ctx); err != nil {
		t.Fatal(err)
	}
	u, sub := e.userSub(t, 2001)
	if !sub.ExpiresAt.Equal(en.ExpireAt.AddDate(0, 0, 7)) {
		t.Fatalf("срок после повтора: %v", sub.ExpiresAt)
	}
	if got := site.movedIDs(); !slices.Equal(got, []int64{11}) {
		t.Fatalf("сайту сказали: %v", got)
	}
	e.process(t)
	if e.notesTo(u.ID, "notify.ext_moved_gift") != 1 {
		t.Fatalf("уведомлений о подарке: %d", e.notesTo(u.ID, "notify.ext_moved_gift"))
	}
}

// Подписка осталась на сайте из-за живой платной подписки бота: подарок не сгорает и приходит, когда подписка
// с сайта всё же переедет.
func TestExtGiftNotBurnedBySkip(t *testing.T) {
	ctx := context.Background()
	e, site := giftEnv(t)
	old := e.bought(t)
	en := e.cabinetUser("r1", "kv_site_1")
	en.ExpireAt = old.ExpiresAt.AddDate(0, 1, 0)
	e.panel.Edit("kv_site_1", func(p *core.PanelUser) { p.ExpireAt = en.ExpireAt })
	site.list = []core.ExtVless{offer(11, 1001, en)}
	if n, err := e.c.ExtPull(ctx); err != nil || n != 0 {
		t.Fatalf("переезд при живой платной: %d %v", n, err)
	}
	if _, sub := e.userSub(t, 1001); !sub.ExpiresAt.Equal(old.ExpiresAt) || sub.Imported {
		t.Fatalf("платная подписка изменилась: %+v", sub)
	}
	e.clock.Add(old.ExpiresAt.Sub(e.clock.Now()) + time.Hour)
	if _, err := e.c.ExpireDue(ctx); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	if n, err := e.c.ExtPull(ctx); err != nil || n != 1 {
		t.Fatalf("переезд после конца платной: %d %v", n, err)
	}
	if _, sub := e.userSub(t, 1001); !sub.ExpiresAt.Equal(en.ExpireAt.AddDate(0, 0, 7)) || sub.PanelUUID != "r1" {
		t.Fatalf("подарок после пропуска: %+v", sub)
	}
}

// Подарок выключен (по умолчанию 0): срок ровно как на сайте, синхронизация не нужна.
func TestExtGiftOff(t *testing.T) {
	ctx := context.Background()
	e, site := extEnv(t)
	u, err := e.c.Register(ctx, 2001, "petr", "ru")
	if err != nil {
		t.Fatal(err)
	}
	e.st.DropTasks()
	en := e.cabinetUser("r1", "kv_site_1")
	site.list = []core.ExtVless{offer(11, 2001, en)}
	m, moved, err := e.c.ExtPullUser(ctx, u)
	if err != nil || !moved || m.Gift != 0 || !m.Sub.ExpiresAt.Equal(en.ExpireAt) {
		t.Fatalf("вход: %+v %v %v", m, moved, err)
	}
	if e.syncTasks() != 0 {
		t.Fatalf("задач синхронизации без подарка: %d", e.syncTasks())
	}
}
