package core_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

func TestTariffValidation(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	bad := []core.Tariff{
		{Name: "", Periods: []core.Period{{Days: 30, Price: 100}}},
		{Name: "Минус", Periods: []core.Period{{Days: 30, Price: -1}}},
		{Name: "Без сроков"},
		{Name: "Повтор", Periods: []core.Period{{Days: 30, Price: 1}, {Days: 30, Price: 2}}},
		{Name: "Сброс", Reset: "YEAR", Periods: []core.Period{{Days: 30, Price: 1}}},
	}
	for _, tr := range bad {
		if _, err := e.c.SaveTariff(ctx, core.AsActor(owner), tr); !errors.Is(err, core.ErrInvalid) {
			t.Errorf("%q: ждали ErrInvalid, получили %v", tr.Name, err)
		}
	}
}

// Срок тарифа от 1 до 3650 дней: другой срок не сохраняется, и админ видит ошибку с пределом.
func TestTariffDaysLimit(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	for _, days := range []int{0, -1, 3651, 200000} {
		tr := core.Tariff{Name: "Срок", Active: true, Periods: []core.Period{{Days: 30, Price: 100}, {Days: days, Price: 100}}}
		if _, err := e.c.SaveTariff(ctx, core.AsActor(owner), tr); !errors.Is(err, core.ErrTariffDays) {
			t.Errorf("срок %d дней: ждали ErrTariffDays, получили %v", days, err)
		}
	}
	tr := core.Tariff{Name: "Десять лет", Active: true, Periods: []core.Period{{Days: 1, Price: 100}, {Days: 3650, Price: 100}}}
	if _, err := e.c.SaveTariff(ctx, core.AsActor(owner), tr); err != nil {
		t.Fatalf("сроки 1 и 3650 дней: %v", err)
	}
}

func TestTariffsOrderAndHidden(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	month := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 15000})
	year := e.tariff(t, "Год", core.Period{Days: 365, Price: 150000})
	year.Sort = -1
	if _, err := e.c.SaveTariff(ctx, core.AsActor(owner), year); err != nil {
		t.Fatal(err)
	}
	list, _ := e.c.Tariffs(ctx)
	if len(list) != 2 || list[0].Name != "Год" {
		t.Fatalf("ждали «Год» первым: %+v", list)
	}
	month.Active = false
	if _, err := e.c.SaveTariff(ctx, core.AsActor(owner), month); err != nil {
		t.Fatal(err)
	}
	list, _ = e.c.Tariffs(ctx)
	if len(list) != 1 || list[0].Name != "Год" {
		t.Fatalf("скрытый тариф в продаже: %+v", list)
	}
}

// Тарифы для покупки себе: продаваемые и свой скрытый тариф подписки в порядке админа, и после окончания срока тоже.
// Другому абоненту скрытый тариф не показывается.
func TestTariffsForOwnHidden(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	old := e.tariff(t, "Старый", core.Period{Days: 30, Price: 100})
	e.tariff(t, "Новый", core.Period{Days: 30, Price: 200})
	e.topup(t, 1000)
	if _, err := e.c.Buy(ctx, e.user.ID, old.ID, 30); err != nil {
		t.Fatal(err)
	}
	old.Active = false
	if _, err := e.c.SaveTariff(ctx, core.AsActor(owner), old); err != nil {
		t.Fatal(err)
	}
	names := func(userID int64) string {
		list, err := e.c.TariffsFor(ctx, userID)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, x := range list {
			out = append(out, x.Name)
		}
		return strings.Join(out, ",")
	}
	if got := names(e.user.ID); got != "Старый,Новый" {
		t.Fatalf("тарифы абонента со скрытым тарифом: %s", got)
	}
	// Срок вышел: свой тариф всё равно продлевается.
	e.clock.Add(40 * 24 * time.Hour)
	if got := names(e.user.ID); got != "Старый,Новый" {
		t.Fatalf("после окончания срока: %s", got)
	}
	other, _ := e.c.Register(ctx, 2002, "petr", "ru")
	if got := names(other.ID); got != "Новый" {
		t.Fatalf("тарифы другого абонента: %s", got)
	}
}
