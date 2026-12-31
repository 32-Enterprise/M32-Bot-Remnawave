package core_test

import (
	"context"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// newOnJan1 это «Новые абоненты» сводки за 1 января, день тестов. Абонент окружения заведён в этот день.
func newOnJan1(t *testing.T, e *env) int {
	t.Helper()
	st, err := e.c.Stats(context.Background(), core.AsActor(owner), janDay(1), janDay(2))
	if err != nil {
		t.Fatal(err)
	}
	return st.NewUsers
}

// Переезд из бота заводит абонента с датой регистрации из бэкапа. Без даты в бэкапе абонент заведён сейчас,
// но с перенесённой подпиской в «Новые абоненты» не входит: он пришёл из другого бота, а не сегодня.
func TestImportBotKeepsSignupDate(t *testing.T) {
	e := newEnv(t)
	signup := t0.AddDate(0, 0, -400)
	e.inPanel(2, 40, "ACTIVE")
	rep := e.importBot(t, core.MigBundle{Users: []core.MigUser{{Ref: 1, TgID: 777, CreatedAt: signup}, {Ref: 2, TgID: 778}},
		Subs: []core.MigSub{{Ref: 2, UserRef: 2, PanelUUID: botUUID(2), ExpireAt: t0.AddDate(0, 0, 40), Status: "active"}}})
	if rep.Created != 2 || rep.Subs != 1 {
		t.Fatalf("переезд: %+v", rep)
	}
	if got := e.tgUser(t, 777).CreatedAt; !got.Equal(signup) {
		t.Fatalf("дата регистрации %v, в бэкапе %v", got, signup)
	}
	if got := e.tgUser(t, 778).CreatedAt; !got.Equal(t0) {
		t.Fatalf("без даты в бэкапе абонент заведён %v, ждали %v", got, t0)
	}
	if n := newOnJan1(t, e); n != 1 {
		t.Fatalf("новых абонентов за день %d, ждали 1: перенесённые не новые", n)
	}
}

// Импорт из панели заводит абонента с датой создания пользователя панели. Без неё абонент заведён сейчас,
// но в «Новые абоненты» не входит.
func TestImportPanelKeepsSignupDate(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	en := e.listed("r1", "old_one", 2001, 0)
	e.panel.AddListed(core.PanelEntry{Ref: "r2", Username: "no_date", TgID: 2002, Status: "ACTIVE", ExpireAt: t0.AddDate(0, 1, 0),
		SubURL: "https://sub.example/r2"})
	if rep, err := e.c.ImportPanel(ctx, core.AsActor(owner), true); err != nil || rep.NewUsers != 2 {
		t.Fatalf("импорт: %+v %v", rep, err)
	}
	if got := e.tgUser(t, 2001).CreatedAt; !got.Equal(en.CreatedAt) {
		t.Fatalf("дата регистрации %v, в панели %v", got, en.CreatedAt)
	}
	if got := e.tgUser(t, 2002).CreatedAt; !got.Equal(t0) {
		t.Fatalf("без даты в панели абонент заведён %v, ждали %v", got, t0)
	}
	if n := newOnJan1(t, e); n != 1 {
		t.Fatalf("новых абонентов за день %d, ждали 1: перенесённые не новые", n)
	}
}
