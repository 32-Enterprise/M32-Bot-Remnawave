package core_test

import (
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Цена срока за 30 дней до целого рубля и выгода к самому короткому сроку того же тарифа: их показывают все виды
// кабинета, считает только ядро.
func TestPeriodPerMonthAndSaving(t *testing.T) {
	month := core.Period{Days: 30, Price: 25000}
	quarter := core.Period{Days: 90, Price: 60000}
	year := core.Period{Days: 365, Price: 199000}
	cases := []struct {
		name     string
		p        core.Period
		periods  []core.Period
		perMonth int64
		saving   int
	}{
		{"один срок", month, []core.Period{month}, 25000, 0},
		{"30 дней самый короткий", month, []core.Period{month, quarter, year}, 25000, 0},
		{"90 дней", quarter, []core.Period{month, quarter, year}, 20000, 20},
		{"365 дней", year, []core.Period{year, quarter, month}, 16400, 35},
		{"неровные дни", core.Period{Days: 45, Price: 33300}, []core.Period{{Days: 7, Price: 7000}, {Days: 45, Price: 33300}}, 22200, 26},
		{"нулевая цена срока", core.Period{Days: 90, Price: 0}, []core.Period{month, {Days: 90, Price: 0}}, 0, 100},
		{"нулевая цена самого короткого", quarter, []core.Period{{Days: 30, Price: 0}, quarter}, 20000, 0},
		{"длинный дороже: выгода 0, не минус", core.Period{Days: 90, Price: 90000}, []core.Period{month, {Days: 90, Price: 90000}}, 30000, 0},
		{"округление до рубля вверх", core.Period{Days: 7, Price: 4990}, []core.Period{{Days: 7, Price: 4990}}, 21400, 0},
		{"округление до рубля вниз", core.Period{Days: 90, Price: 75140}, []core.Period{{Days: 90, Price: 75140}}, 25000, 0},
		{"выгода с половиной процента вверх", core.Period{Days: 60, Price: 39000}, []core.Period{{Days: 30, Price: 20000}, {Days: 60, Price: 39000}}, 19500, 3},
		{"срок без дней", core.Period{Days: 0, Price: 25000}, []core.Period{month}, 0, 0},
		{"без сроков тарифа", quarter, nil, 20000, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.p.PerMonth(); got != c.perMonth {
				t.Errorf("PerMonth = %d, want %d", got, c.perMonth)
			}
			if got := c.p.Saving(c.periods); got != c.saving {
				t.Errorf("Saving = %d, want %d", got, c.saving)
			}
		})
	}
}
