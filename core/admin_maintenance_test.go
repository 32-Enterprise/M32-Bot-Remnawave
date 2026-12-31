package core_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

func TestSetMaintenance(t *testing.T) {
	ctx := context.Background()
	e := newCfgEnv(t)
	before := e.tx.Raw("bot.maintenance", "ru")
	res, err := e.c.SetMaintenance(ctx, core.AsActor(owner), true, "Обновляем серверы, вернёмся в 15:00")
	if err != nil {
		t.Fatal(err)
	}
	if !e.c.Maintenance() {
		t.Fatal("техработы не включились")
	}
	// Текст видят все абоненты, поэтому он меняется только после «Да» владельца в Telegram.
	if !res.Pending || res.ConfirmID == 0 {
		t.Fatalf("текст техработ не ждёт «Да»: %+v", res)
	}
	for _, key := range []string{"bot.maintenance", "err.maintenance"} {
		if got := e.tx.Raw(key, "ru"); got == "Обновляем серверы, вернёмся в 15:00" {
			t.Fatalf("%s: абонент видит новый текст без «Да»", key)
		}
	}
	if e.tx.Raw("bot.maintenance", "ru") != before {
		t.Fatal("текст изменился без «Да»")
	}
	if err := e.c.AnswerConfirm(ctx, res.ConfirmID, owner, true); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"bot.maintenance", "err.maintenance"} {
		if got := e.tx.Raw(key, "ru"); got != "Обновляем серверы, вернёмся в 15:00" {
			t.Errorf("%s после «Да»: абонент видит %q", key, got)
		}
	}
	// Тот же текст ещё раз: просить «Да» не о чем.
	if res, err := e.c.SetMaintenance(ctx, core.AsActor(owner), true, "Обновляем серверы, вернёмся в 15:00"); err != nil || res.Pending {
		t.Fatalf("тот же текст: %+v %v", res, err)
	}
	// Абонент во время техработ получает отказ, админ нет.
	if err := e.c.Serving(ctx, e.user.ID); !errors.Is(err, core.ErrMaintenance) {
		t.Errorf("абонент: %v", err)
	}
	st, err := e.c.MaintenanceState(ctx, core.AsActor(owner))
	if err != nil || !st.On || !strings.Contains(st.Text, "15:00") {
		t.Errorf("состояние: %+v %v", st, err)
	}

	if _, err := e.c.SetMaintenance(ctx, core.AsActor(owner), false, ""); err != nil {
		t.Fatal(err)
	}
	if e.c.Maintenance() {
		t.Error("техработы не выключились")
	}
	var actions []string
	for _, a := range e.st.Audit() {
		if strings.HasPrefix(a.Action, "maintenance.") {
			actions = append(actions, a.Action)
		}
	}
	want := []string{"maintenance.on", "maintenance.text", "maintenance.on", "maintenance.off"}
	if strings.Join(actions, " ") != strings.Join(want, " ") {
		t.Errorf("журнал: %v", actions)
	}
}

func TestSetMaintenanceRefusals(t *testing.T) {
	ctx := context.Background()
	e := newCfgEnv(t)
	helperWith(t, e.env, 50, core.PermUsers, core.PermSupport)
	if _, err := e.c.SetMaintenance(ctx, core.AsActor(50), true, "x"); !errors.Is(err, core.ErrOwnerOnly) || e.c.Maintenance() {
		t.Errorf("помощник: %v", err)
	}
	if _, err := e.c.SetMaintenance(ctx, core.AsActor(owner), true, strings.Repeat("я", 4097)); !errors.Is(err, core.ErrTooLong) || e.c.Maintenance() {
		t.Errorf("длинный текст: %v", err)
	}
	if _, err := e.c.SetMaintenance(ctx, core.AsActor(owner), true, "ещё {days}"); !errors.Is(err, core.ErrBadText) || e.c.Maintenance() {
		t.Errorf("подстановка в тексте: %v", err)
	}
	// Включение без текста оставляет прежний текст.
	before := e.tx.Raw("bot.maintenance", "ru")
	if _, err := e.c.SetMaintenance(ctx, core.AsActor(owner), true, ""); err != nil || e.tx.Raw("bot.maintenance", "ru") != before {
		t.Errorf("без текста: %v", err)
	}
}

// Длинный текст о работах: либо техработы включены и правка ждёт «Да», либо отказ и ничего не включено.
func TestSetMaintenanceLongTextAllOrNothing(t *testing.T) {
	ctx := context.Background()
	for _, n := range []int{2989, 3500, 4096} {
		e := newCfgEnv(t)
		text := strings.Repeat("я", n)
		res, err := e.c.SetMaintenance(ctx, core.AsActor(owner), true, text)
		if err != nil || !res.Pending || !e.c.Maintenance() {
			t.Fatalf("%d знаков: %+v %v, техработы %v", n, res, err, e.c.Maintenance())
		}
		if err := e.c.AnswerConfirm(ctx, res.ConfirmID, owner, true); err != nil {
			t.Fatal(err)
		}
		if got := e.tx.Raw("bot.maintenance", "ru"); got != text {
			t.Fatalf("%d знаков: после «Да» текст в %d знаков", n, len([]rune(got)))
		}
	}
}
