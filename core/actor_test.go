package core_test

import (
	"context"
	"errors"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Нулевой Actor (его можно объявить вне ядра, но не заполнить) получает отказ от любой функции админа
// и ничего не меняет.
func TestZeroActorRefused(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	var zero core.Actor
	if _, err := e.c.Stats(ctx, zero, t0, t0); !errors.Is(err, core.ErrForbidden) {
		t.Fatalf("чтение с нулевым Actor: %v", err)
	}
	if _, err := e.c.GrantDays(ctx, zero, e.user.ID, 5); !errors.Is(err, core.ErrForbidden) {
		t.Fatalf("запись с нулевым Actor: %v", err)
	}
	if _, err := e.c.Require(ctx, zero, "", "test"); !errors.Is(err, core.ErrForbidden) {
		t.Fatalf("проверка адреса с нулевым Actor: %v", err)
	}
	if _, err := e.c.Sub(ctx, e.user.ID); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("нулевой Actor выдал дни: %v", err)
	}
}

// StaffActor выдаёт Actor только тому, кого ядро сейчас признаёт админом. Actor это «кто», а не «что можно»:
// помощника отключили после выдачи, его Actor получает отказ, и отказ пишется в журнал.
func TestStaffActor(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	helperWith(t, e, 50, core.PermGrant)
	for _, tg := range []int64{owner, 50} {
		if _, err := e.c.StaffActor(ctx, tg); err != nil {
			t.Fatalf("админ %d: %v", tg, err)
		}
	}
	for _, tg := range []int64{0, 777, e.user.TgID} {
		if _, err := e.c.StaffActor(ctx, tg); !errors.Is(err, core.ErrForbidden) {
			t.Fatalf("не админ %d получил Actor: %v", tg, err)
		}
	}
	a, err := e.c.StaffActor(ctx, 50)
	if err != nil {
		t.Fatal(err)
	}
	id, err := e.c.RequestRemoveHelper(ctx, e.c.ConsoleActor(), 50)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.c.AnswerConfirm(ctx, id.ID, owner, true); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.GrantDays(ctx, a, e.user.ID, 5); !errors.Is(err, core.ErrForbidden) {
		t.Fatalf("отключённый помощник со старым Actor: %v", err)
	}
	if deniedAudit(e, 50, "sub.grant_days") != 1 {
		t.Fatalf("отказ отключённому помощнику не записан: %+v", e.st.Audit())
	}
	if _, err := e.c.StaffActor(ctx, 50); !errors.Is(err, core.ErrForbidden) {
		t.Fatalf("отключённый помощник получил новый Actor: %v", err)
	}
}

// GroupActor выдаёт Actor автору сообщения только в привязанной группе. Право решает функция: участник группы
// без права support получает отказ с записью в журнал.
func TestGroupActor(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	const chat, msg = -100500, 7
	if _, err := e.c.GroupActor(ctx, chat, owner); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("группа не привязана: %v", err)
	}
	code, err := e.c.NewChatCode(ctx, e.c.ConsoleActor())
	if err != nil {
		t.Fatal(err)
	}
	if err := e.c.BindChat(ctx, e.c.ConsoleActor(), chat, code); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name     string
		chat, tg int64
	}{{"чужая группа", -1, owner}, {"без автора", chat, 0}} {
		if _, err := e.c.GroupActor(ctx, c.chat, c.tg); !errors.Is(err, core.ErrForbidden) {
			t.Fatalf("%s: %v", c.name, err)
		}
	}
	if err := e.c.LinkSupport(ctx, chat, msg, e.user.ID); err != nil {
		t.Fatal(err)
	}
	a, err := e.c.GroupActor(ctx, chat, owner)
	if err != nil {
		t.Fatal(err)
	}
	if uid, err := e.c.SupportUser(ctx, a, chat, msg); err != nil || uid != e.user.ID {
		t.Fatalf("ответ владельца абоненту: %d %v", uid, err)
	}
	stranger, err := e.c.GroupActor(ctx, chat, 777)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.SupportUser(ctx, stranger, chat, msg); !errors.Is(err, core.ErrForbidden) {
		t.Fatalf("ответ участника без права: %v", err)
	}
	if deniedAudit(e, 777, "support.reply") != 1 {
		t.Fatalf("отказ участнику группы не записан: %+v", e.st.Audit())
	}
}

// ConsoleActor это владелец из окружения: команды на сервере проходят проверку «только владелец».
func TestConsoleActor(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	if _, err := e.c.Admins(ctx, e.c.ConsoleActor()); err != nil {
		t.Fatalf("владелец из консоли: %v", err)
	}
	noOwner := core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg})
	if _, err := noOwner.Admins(ctx, noOwner.ConsoleActor()); !errors.Is(err, core.ErrForbidden) {
		t.Fatalf("без OWNER_TG_ID консоль прошла: %v", err)
	}
}
