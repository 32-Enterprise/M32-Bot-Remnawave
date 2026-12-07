package core_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Заявка «Да» отдаёт номер и срок из ядра, автор видит свои заявки со статусом: ждёт, «Да», «Нет», истекла.
// Чужие заявки и вход в списке не видны, старше 10 минут тоже.
func TestPendingConfirms(t *testing.T) {
	ctx := context.Background()
	f := newPermFix(t)
	const helper = 50
	f.helperAs(t, helper, []core.Perm{core.PermTariffs}, false)
	t0 := f.clock.Now()
	ttl := 2 * time.Minute

	set, err := f.c.SetSetting(ctx, core.AsActor(owner), "manual.details", "Карта 1111")
	if err != nil || !set.Pending || set.ConfirmID == 0 || !set.ExpiresAt.Equal(t0.Add(ttl)) {
		t.Fatalf("настройка: %+v %v", set, err)
	}
	tr := f.tariff
	tr.Periods = []core.Period{{Days: 30, Price: 200}}
	saved, err := f.c.SaveTariffAs(ctx, core.AsActor(helper), tr)
	if err != nil || !saved.Pending || !saved.ExpiresAt.Equal(t0.Add(ttl)) {
		t.Fatalf("тариф помощника: %+v %v", saved, err)
	}
	f.clock.Add(time.Minute)
	no, err := f.c.RequestRemoveHelper(ctx, core.AsActor(owner), helper)
	if err != nil || !no.ExpiresAt.Equal(t0.Add(time.Minute+ttl)) {
		t.Fatalf("заявка: %+v %v", no, err)
	}
	text, err := f.c.ChangeText(ctx, core.AsActor(owner), "trial.done", "ru", "Готово, {days}")
	if err != nil || !text.Pending || !text.ExpiresAt.Equal(t0.Add(time.Minute+ttl)) {
		t.Fatalf("текст: %+v %v", text, err)
	}
	if err := f.c.AnswerConfirm(ctx, no.ID, owner, false); err != nil {
		t.Fatal(err)
	}
	if err := f.c.AnswerConfirm(ctx, text.ConfirmID, owner, true); err != nil {
		t.Fatal(err)
	}
	if err := f.c.SetOwnerPassword(ctx, "correct horse battery"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.c.LoginStart(ctx, owner, "correct horse battery", core.LoginInfo{IP: "203.0.113.9"}); err != nil {
		t.Fatal(err)
	}

	status := func(actor int64) map[int64]string {
		t.Helper()
		list, err := f.c.PendingConfirms(ctx, core.AsActor(actor))
		if err != nil {
			t.Fatal(err)
		}
		out := map[int64]string{}
		for _, s := range list {
			out[s.ID] = s.Status
		}
		return out
	}
	want := map[int64]string{set.ConfirmID: core.ConfirmWait, no.ID: core.ConfirmNo, text.ConfirmID: core.ConfirmYes}
	if got := status(owner); !sameStatus(got, want) {
		t.Fatalf("владелец: %v, ждали %v", got, want)
	}
	if got := status(helper); !sameStatus(got, map[int64]string{saved.ConfirmID: core.ConfirmWait}) {
		t.Fatalf("помощник видит не только свою заявку: %v", got)
	}
	f.clock.Add(ttl)
	want[set.ConfirmID] = core.ConfirmExpired
	if got := status(owner); !sameStatus(got, want) {
		t.Fatalf("после срока: %v, ждали %v", got, want)
	}
	f.clock.Add(10 * time.Minute)
	if got := status(owner); len(got) != 0 {
		t.Fatalf("старые заявки в списке: %v", got)
	}
}

func sameStatus(a, b map[int64]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// После «Да» заявка видна как running, пока действие выполняется, и как failed с ошибкой, если оно не выполнилось:
// экран не перечитывается раньше времени и не молчит о сбое. Удачное действие видно как yes.
func TestConfirmRunningAndFailed(t *testing.T) {
	ctx := context.Background()
	e := newSecEnv(t)
	statusOf := func(id int64) core.ConfirmState {
		t.Helper()
		list, err := e.c.PendingConfirms(ctx, core.AsActor(owner))
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range list {
			if s.ID == id {
				return s
			}
		}
		t.Fatalf("заявки %d нет в списке", id)
		return core.ConfirmState{}
	}

	ok, err := e.c.RequestBotToken(ctx, core.AsActor(owner), "123:good")
	if err != nil {
		t.Fatal(err)
	}
	var during core.ConfirmState
	e.tg.onHook = func() { during = statusOf(ok.ID) }
	e.approve(t, ok.ID)
	if during.Status != core.ConfirmRunning {
		t.Fatalf("пока ставится вебхук: %q, ждали running", during.Status)
	}
	if s := statusOf(ok.ID); s.Status != core.ConfirmYes || s.Err != nil {
		t.Fatalf("после удачной смены: %+v", s)
	}

	e.tg.onHook = nil
	e.tg.hookErr = errors.New("Telegram упал")
	bad, err := e.c.RequestBotToken(ctx, core.AsActor(owner), "123:good")
	if err != nil {
		t.Fatal(err)
	}
	if err := e.c.AnswerConfirm(ctx, bad.ID, owner, true); !errors.Is(err, core.ErrBadToken) {
		t.Fatalf("ждали ErrBadToken, получили %v", err)
	}
	if s := statusOf(bad.ID); s.Status != core.ConfirmFailed || !errors.Is(s.Err, core.ErrBadToken) {
		t.Fatalf("сбой после «Да» не виден: %+v", s)
	}
}
