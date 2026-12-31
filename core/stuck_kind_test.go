package core_test

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// «Нужно внимание» называет вид зависших задач: панель, письма, уведомления в Telegram, отмены автоплатежей
// звёздами и задачи неизвестного вида идут отдельными пунктами, у каждого свои абоненты.
func TestAttentionStuckByKind(t *testing.T) {
	ctx := context.Background()
	e := newAttentionEnv(t)
	sub := e.bought(t)
	u2, u3, u4 := e.userOf(t, 2002), e.userOf(t, 2003), e.userOf(t, 2004)
	old := func(kind string, payload any) {
		t.Helper()
		body, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		err = e.st.Tx(ctx, func(tx core.Tx) error {
			_, err := tx.Enqueue(kind, body, e.clock.Now().Add(-2*time.Hour))
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	old(core.KindPanelSync, map[string]int64{"sub_id": sub.ID})
	old(core.KindMail, map[string]any{"user_id": u2.ID, "key": "mail.paid"})
	old(core.KindNotifyUser, map[string]any{"user_id": u3.ID, "key": "trial.done"})
	old(core.KindStarsCancel, map[string]any{"user_id": u4.ID, "tg_id": 2004, "charge_id": "charge-1"})
	old("x.unknown", map[string]any{})

	list, err := e.c.Attention(ctx, core.AsActor(owner))
	if err != nil {
		t.Fatal(err)
	}
	want := fmt.Sprintf("stuck_tasks>users panel «» n=1 users=[%d]; stuck_tasks>users mail «» n=1 users=[%d]; "+
		"stuck_tasks>users telegram «» n=1 users=[%d]; stuck_tasks>users stars «» n=1 users=[%d]; stuck_tasks>users other «» n=1",
		sub.UserID, u2.ID, u3.ID, u4.ID)
	if got := signalsLine(list); got != want {
		t.Fatalf("сигналы:\n%s\nждали:\n%s", got, want)
	}
}

// Тревога о зависших задачах разделена по виду: задача панели, отмена автоплатежа звёздами и задача неизвестного
// вида приходят разными сообщениями, и об отмене звёзд не сказано «проверьте панель».
func TestStuckAlertByKind(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	e.panel.SetDown(true)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 100})
	e.topup(t, 1000)
	if _, err := e.c.Buy(ctx, e.user.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(map[string]any{"user_id": e.user.ID, "tg_id": 1001, "charge_id": "charge-1"})
	if err != nil {
		t.Fatal(err)
	}
	err = e.st.Tx(ctx, func(tx core.Tx) error {
		if _, err := tx.Enqueue(core.KindStarsCancel, body, e.clock.Now()); err != nil {
			return err
		}
		_, err := tx.Enqueue("x.unknown", []byte("{}"), e.clock.Now())
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for range 13 { // 2 часа 10 минут шагами по 10 минут
		e.clock.Add(10 * time.Minute)
		e.process(t)
	}
	got := map[string]string{}
	for _, a := range e.notes.ToAdmins {
		if strings.HasPrefix(a.Key, "admin.tasks_stuck") {
			got[a.Key] = a.Vars["count"] + " " + a.Vars["kinds"]
		}
	}
	want := map[string]string{"admin.tasks_stuck": "1 panel.sync_user x1", "admin.tasks_stuck_stars": "1 stars.cancel x1",
		"admin.tasks_stuck_other": "1 x.unknown x1"}
	if !maps.Equal(got, want) {
		t.Fatalf("тревоги: %v, ждали %v", got, want)
	}
}
