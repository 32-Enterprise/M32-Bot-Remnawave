package core_test

import (
	"context"
	"errors"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

func tariffOf(price int64) core.Tariff {
	return core.Tariff{Name: "Месяц", Active: true, Squads: []string{"a"}, Periods: []core.Period{{Days: 30, Price: price}}}
}

func TestTariffPriceMinimum(t *testing.T) {
	e := newSecEnv(t)
	ctx := context.Background()
	if _, err := e.c.SaveTariff(ctx, core.AsActor(owner), tariffOf(0)); !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("цена 0: %v", err)
	}
	if _, err := e.c.SaveTariff(ctx, core.AsActor(owner), tariffOf(99)); !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("цена меньше рубля: %v", err)
	}
	if _, err := e.c.SaveTariff(ctx, core.AsActor(owner), tariffOf(100)); err != nil {
		t.Fatalf("цена рубль: %v", err)
	}
}

// Владелец меняет цену сразу, помощнику с правом на тарифы нужно «Да» владельца.
func TestHelperTariffPriceNeedsOwnerYes(t *testing.T) {
	e := newSecEnv(t)
	ctx := context.Background()
	e.addHelper(t, core.PermTariffs)
	base, err := e.c.SaveTariff(ctx, core.AsActor(owner), tariffOf(10000))
	if err != nil {
		t.Fatal(err)
	}

	// Любая правка помощника, и без цены (название, сквады, видимость), ждёт «Да».
	same := base
	same.Squads = []string{"a", "b", "c"}
	same.Active = false
	sameRes, err := e.c.SaveTariffAs(ctx, core.AsActor(helper), same)
	if err != nil || !sameRes.Pending {
		t.Fatalf("правка без цены: %+v %v", sameRes, err)
	}
	if got, _ := e.c.Tariff(ctx, base.ID); !got.Active || len(got.Squads) != 1 {
		t.Fatalf("тариф изменился до «Да»: %+v", got)
	}
	e.approve(t, sameRes.ConfirmID)
	if got, _ := e.c.Tariff(ctx, base.ID); got.Active || len(got.Squads) != 3 {
		t.Fatalf("после «Да» правка не применилась: %+v", got)
	}
	base, _ = e.c.Tariff(ctx, base.ID)

	// Новая цена: ждёт подтверждения, тариф не изменён.
	cheap := base
	cheap.Name = "Месяц плюс"
	cheap.Periods = []core.Period{{Days: 30, Price: 100}}
	res, err := e.c.SaveTariffAs(ctx, core.AsActor(helper), cheap)
	if err != nil || !res.Pending || res.ConfirmID == 0 {
		t.Fatalf("новая цена: %+v %v", res, err)
	}
	if got, _ := e.c.Tariff(ctx, base.ID); got.Periods[0].Price != 10000 {
		t.Fatalf("цена изменилась до «Да»: %+v", got.Periods)
	}
	// Для старых вызовов цена помощника тоже не применяется молча.
	if _, err := e.c.SaveTariff(ctx, core.AsActor(helper), cheap); !errors.Is(err, core.ErrConfirmPending) {
		t.Fatalf("SaveTariff помощником: %v", err)
	}

	// Новый срок тоже идёт через «Да».
	more := base
	more.Periods = []core.Period{{Days: 30, Price: 10000}, {Days: 90, Price: 100}}
	if res, err := e.c.SaveTariffAs(ctx, core.AsActor(helper), more); err != nil || !res.Pending {
		t.Fatalf("новый срок: %+v %v", res, err)
	}
	// И новый тариф с ценами.
	created, err := e.c.SaveTariffAs(ctx, core.AsActor(helper), tariffOf(100))
	if err != nil || !created.Pending {
		t.Fatalf("новый тариф: %+v %v", created, err)
	}

	// После «Да» владельца тариф создаётся.
	e.approve(t, created.ConfirmID)
	e.process(t)
	list, _ := e.c.AllTariffs(ctx, core.AsActor(owner))
	if len(list) < 2 {
		t.Fatalf("тарифов %d, новый тариф после «Да» не создан", len(list))
	}

	// Владелец меняет цену сразу.
	if res, err := e.c.SaveTariffAs(ctx, core.AsActor(owner), cheap); err != nil || res.Pending {
		t.Fatalf("владелец: %+v %v", res, err)
	}
	if got, _ := e.c.Tariff(ctx, base.ID); got.Periods[0].Price != 100 {
		t.Fatalf("владелец не поменял цену: %+v", got.Periods)
	}
}

// «Да» по заявке отказывает конфликтом ErrTariffChanged, если тариф успел измениться после запроса.
func TestTariffRequestRefusedWhenTariffChanged(t *testing.T) {
	e := newSecEnv(t)
	ctx := context.Background()
	e.addHelper(t, core.PermTariffs)
	base, err := e.c.SaveTariff(ctx, core.AsActor(owner), tariffOf(10000))
	if err != nil {
		t.Fatal(err)
	}
	cheap := base
	cheap.Periods = []core.Period{{Days: 30, Price: 100}}
	res, err := e.c.SaveTariffAs(ctx, core.AsActor(helper), cheap)
	if err != nil || !res.Pending {
		t.Fatalf("%+v %v", res, err)
	}
	// Владелец успел поменять тариф: подтверждение старой заявки не применяется.
	changed := base
	changed.Devices = 5
	if _, err := e.c.SaveTariff(ctx, core.AsActor(owner), changed); err != nil {
		t.Fatal(err)
	}
	if err := e.c.AnswerConfirm(ctx, res.ConfirmID, owner, true); !errors.Is(err, core.ErrTariffChanged) {
		t.Fatalf("заявка на устаревшее состояние: %v, ждали ErrTariffChanged", err)
	}
	if got, _ := e.c.Tariff(ctx, base.ID); got.Periods[0].Price != 10000 || got.Devices != 5 {
		t.Fatalf("тариф: %+v", got)
	}
}
