package core_test

import (
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Уведомления влитого аккаунта, которые ещё в очереди, доходят через аккаунт, в который его влили: в Telegram из
// задачи и на почту, которая теперь у этого аккаунта. Очередь после этого пуста, повторов нет.
func TestNoticesOfAbsorbedAccount(t *testing.T) {
	e := mailEnv(t)
	ctx := context.Background()
	u := e.botUser(t, 4001)
	code := e.linkCode(t, u.ID, "ivan@example.com")
	e.linkTg(t, e.u.ID, 5007)
	if err := e.c.UnlinkTelegram(ctx, e.u.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.LinkEmailConfirm(ctx, u.ID, "ivan@example.com", code, web); err != nil {
		t.Fatal(err)
	}
	mails := len(e.mail.Messages())
	e.process(t)
	var tg []string
	for _, n := range e.notes.ToUsers {
		if n.UserID != u.ID {
			t.Errorf("уведомление %s абоненту %d", n.Key, n.UserID)
		}
		tg = append(tg, n.Key+" "+strconv.FormatInt(n.TgID, 10))
	}
	if want := []string{"notify.link_tg 5007", "notify.unlink_tg 5007", "notify.link_email 4001"}; !slices.Equal(tg, want) {
		t.Errorf("в Telegram: %v, ждали %v", tg, want)
	}
	var letters []string
	for _, m := range e.mail.Messages()[mails:] {
		letters = append(letters, m.Key+" "+m.To)
	}
	if want := []string{"notify.link_tg ivan@example.com", "notify.unlink_tg ivan@example.com", "notify.link_email ivan@example.com"}; !slices.Equal(letters, want) {
		t.Errorf("письма: %v, ждали %v", letters, want)
	}
	for _, kind := range []string{core.KindNotifyUser, core.KindMail} {
		if n := e.st.Pending(kind); n != 0 {
			t.Errorf("в очереди осталось %d задач %s", n, kind)
		}
	}
}

// Уведомление абоненту, которого нет и которого никуда не вливали, закрывается: слать некому, повторов нет.
// Записи журнала без влитого аккаунта никого не делают получателем.
func TestNoticeOfMissingUserClosed(t *testing.T) {
	e := mailEnv(t)
	ctx := context.Background()
	e.linkTg(t, e.u.ID, 5007)
	e.process(t)
	sent, mails := len(e.notes.ToUsers), len(e.mail.Messages())
	err := e.st.Tx(ctx, func(tx core.Tx) error {
		for _, id := range []int64{0, 999999} {
			for kind, task := range map[string]any{
				core.KindNotifyUser: core.NotifyTask{UserID: id, Key: "notify.topup"},
				core.KindMail:       core.MailTask{UserID: id, Key: "notify.topup", Force: true},
			} {
				body, err := json.Marshal(task)
				if err != nil {
					return err
				}
				if _, err := tx.Enqueue(kind, body, e.clock.Now()); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	e.process(t)
	for _, kind := range []string{core.KindNotifyUser, core.KindMail} {
		if n := e.st.Pending(kind); n != 0 {
			t.Errorf("в очереди осталось %d задач %s", n, kind)
		}
	}
	if got := e.notes.ToUsers[sent:]; len(got) != 0 {
		t.Errorf("уведомления: %+v", got)
	}
	if got := e.mail.Messages()[mails:]; len(got) != 0 {
		t.Errorf("письма: %+v", got)
	}
}
