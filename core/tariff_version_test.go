package core_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// tariffVersion это версия тарифа сейчас, как её несёт форма админки: тест правит тариф с ней.
func tariffVersion(t *testing.T, c *core.Core, id int64) string {
	t.Helper()
	tr, err := c.Tariff(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return tr.Version
}

// Владелец сохраняет тариф из вкладки, открытой до правки помощника: сохранение отказывает, сквады из правки
// помощника остаются.
func TestTariffOwnerStaleFormRefused(t *testing.T) {
	ctx := context.Background()
	e := newSecEnv(t)
	e.addHelper(t, core.PermTariffs)
	base, err := e.c.SaveTariff(ctx, core.AsActor(owner), tariffOf(10000))
	if err != nil {
		t.Fatal(err)
	}
	form, err := e.c.Tariff(ctx, base.ID) // вкладка владельца: сквады [a]
	if err != nil {
		t.Fatal(err)
	}
	wider := form
	wider.Squads = []string{"a", "b"}
	res, err := e.c.SaveTariffAs(ctx, core.AsActor(helper), wider)
	if err != nil || !res.Pending {
		t.Fatalf("%+v %v", res, err)
	}
	e.approve(t, res.ConfirmID)
	form.Name = "Месяц плюс"
	if _, err := e.c.SaveTariff(ctx, core.AsActor(owner), form); !errors.Is(err, core.ErrTariffChanged) {
		t.Fatalf("сохранение из устаревшей формы: %v, ждали ErrTariffChanged", err)
	}
	got, err := e.c.Tariff(ctx, base.ID)
	if err != nil || !slices.Equal(got.Squads, []string{"a", "b"}) || got.Name != "Месяц" {
		t.Fatalf("тариф: %+v %v", got, err)
	}
}

// Заявка помощника несёт версию его формы: форма открыта до того, как владелец поднял цену, и заявка по ней
// не возвращает прежнюю цену.
func TestTariffHelperStaleFormRefused(t *testing.T) {
	ctx := context.Background()
	e := newSecEnv(t)
	e.addHelper(t, core.PermTariffs)
	base, err := e.c.SaveTariff(ctx, core.AsActor(owner), tariffOf(30000))
	if err != nil {
		t.Fatal(err)
	}
	stale, err := e.c.Tariff(ctx, base.ID) // форма помощника открыта при цене 300 ₽
	if err != nil {
		t.Fatal(err)
	}
	raised := base
	raised.Periods = []core.Period{{Days: 30, Price: 35000}}
	if _, err := e.c.SaveTariff(ctx, core.AsActor(owner), raised); err != nil {
		t.Fatal(err)
	}
	stale.TrafficBytes = 10 << 30
	res, err := e.c.SaveTariffAs(ctx, core.AsActor(helper), stale)
	if err == nil && res.Pending {
		_ = e.c.AnswerConfirm(ctx, res.ConfirmID, owner, true)
	}
	got, _ := e.c.Tariff(ctx, base.ID)
	if got.Periods[0].Price != 35000 || got.TrafficBytes != 0 {
		t.Fatalf("тариф откатился: %+v", got)
	}
	if !errors.Is(err, core.ErrTariffChanged) {
		t.Fatalf("заявка по устаревшей форме: %+v %v, ждали ErrTariffChanged", res, err)
	}
}
