package core_test

import (
	"context"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Привязка Telegram ставит синхронизацию: пользователь панели получает Telegram ID и остаётся под почтовым именем,
// панель имя при обновлении не меняет. Идентификатор в панели не годится (панель обновили): синхронизация находит
// того же пользователя по почтовому имени, второго не заводит.
func TestLinkTelegramQueuesPanelSync(t *testing.T) {
	e := newEmailEnv(t)
	ctx := context.Background()
	e.bought2(t)
	mail := "e" + i64s(e.u.ID)
	before, ok := e.panel.User(mail)
	if !ok {
		t.Fatalf("в панели нет %s", mail)
	}
	e.st.DropTasks()
	st, _ := e.c.LinkTgStart(ctx, e.u.ID)
	p, _ := e.c.LinkTgOpen(ctx, st.Nonce, 5005)
	if _, err := e.c.LinkTgConfirm(ctx, p.ID, 5005, ""); err != nil {
		t.Fatal(err)
	}
	if e.st.Pending(core.KindPanelSync) != 1 {
		t.Fatal("синхронизация с панелью не поставлена")
	}
	e.process(t)
	if pu, ok := e.panel.User(mail); !ok || pu.TgID != 5005 {
		t.Fatalf("в панели под почтовым именем: %+v %v", pu, ok)
	}

	err := e.st.Tx(ctx, func(tx core.Tx) error {
		s, err := tx.SubByUser(e.u.ID)
		if err != nil {
			return err
		}
		s.PanelUUID = "ref-old"
		_, err = tx.SaveSub(s)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.Reconcile(ctx); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	if _, ok := e.panel.User("u5005"); ok {
		t.Fatal("в панели второй пользователь u<Telegram ID>")
	}
	if s, _ := e.c.Sub(ctx, e.u.ID); s.PanelUUID != before.Ref {
		t.Fatalf("подписка ведёт на %q, а не на %q", s.PanelUUID, before.Ref)
	}
}

func (e *emailEnv) bought2(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	if _, err := e.c.AdminAdjust(ctx, core.AsActor(owner), e.u.ID, 5000, "тест"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.Buy(ctx, e.u.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	e.process(t)
}
