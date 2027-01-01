package core_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

func deniedAudit(e *env, actor int64, action string) int {
	n := 0
	for _, a := range e.st.Audit() {
		if a.AdminTg == actor && a.Action == "denied:"+action {
			n++
		}
	}
	return n
}

// Сессии админки ядро проверяет само: не админ их не видит и не закрывает, помощник не закрывает чужую.
// Каждый отказ пишется в журнал и уходит владельцу тревогой.
func TestSessionsCheckPerms(t *testing.T) {
	e := newSecEnv(t)
	ctx := context.Background()
	e.addHelper(t, core.PermStats)
	e.login(t, owner, ownerPw)
	helperToken := e.login(t, helper, helpPw)
	all, err := e.c.Sessions(ctx, core.AsActor(owner))
	if err != nil || len(all) != 2 {
		t.Fatalf("сессии владельца: %+v %v", all, err)
	}
	var ownerSess string
	for _, s := range all {
		if s.AdminTg == owner {
			ownerSess = s.ID
		}
	}

	const stranger = 999
	if _, err := e.c.Sessions(ctx, core.AsActor(stranger)); !errors.Is(err, core.ErrForbidden) {
		t.Fatalf("не админ видит сессии: %v", err)
	}
	if err := e.c.CloseSession(ctx, core.AsActor(stranger), ownerSess); !errors.Is(err, core.ErrForbidden) {
		t.Fatalf("не админ закрывает сессию: %v", err)
	}
	if err := e.c.CloseSession(ctx, core.AsActor(helper), ownerSess); !errors.Is(err, core.ErrOwnerOnly) {
		t.Fatalf("помощник закрывает чужую сессию: %v", err)
	}
	if err := e.c.CloseSession(ctx, core.AsActor(owner), "нет-такой"); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("закрытие несуществующей сессии: %v", err)
	}
	if deniedAudit(e.env, stranger, "session.list") != 1 || deniedAudit(e.env, stranger, "session.close") != 1 ||
		deniedAudit(e.env, helper, "session.close") != 1 {
		t.Fatalf("отказы не записаны: %+v", e.st.Audit())
	}
	e.process(t)
	if alerts(e.env, "admin.denied") != 3 {
		t.Fatalf("тревог об отказах: %d", alerts(e.env, "admin.denied"))
	}
	if list, _ := e.c.Sessions(ctx, core.AsActor(owner)); len(list) != 2 {
		t.Fatalf("сессию закрыли без права: %+v", list)
	}

	// Свою сессию помощник видит и закрывает сам.
	mine, err := e.c.Sessions(ctx, core.AsActor(helper))
	if err != nil || len(mine) != 1 || mine[0].AdminTg != helper {
		t.Fatalf("свои сессии помощника: %+v %v", mine, err)
	}
	if err := e.c.CloseSession(ctx, core.AsActor(helper), mine[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := e.c.SessionAdmin(ctx, helperToken, core.LoginInfo{}); !errors.Is(err, core.ErrSessionGone) {
		t.Fatalf("закрытая сессия работает: %v", err)
	}
}

// «Открытые сессии» показывают только живые сессии: без запросов дольше часа сессия уже не пускает в админку
// и в списке не видна. Ровно час без запросов она ещё жива.
func TestSessionsSkipIdle(t *testing.T) {
	e := newSecEnv(t)
	ctx := context.Background()
	idle := e.login(t, owner, ownerPw)
	e.clock.Add(30 * time.Minute)
	e.login(t, owner, ownerPw)
	e.clock.Add(30 * time.Minute)
	if list, err := e.c.Sessions(ctx, core.AsActor(owner)); err != nil || len(list) != 2 {
		t.Fatalf("ровно час без запросов: %+v %v", list, err)
	}
	e.clock.Add(time.Minute)
	list, err := e.c.Sessions(ctx, core.AsActor(owner))
	if err != nil || len(list) != 1 || !list[0].CreatedAt.Equal(e.clock.Now().Add(-31*time.Minute)) {
		t.Fatalf("сессия после часа простоя в списке: %+v %v", list, err)
	}
	if _, _, _, err := e.c.SessionAdmin(ctx, idle, core.LoginInfo{IP: info}); !errors.Is(err, core.ErrSessionGone) {
		t.Fatalf("сессия после часа простоя пускает: %v", err)
	}
}
