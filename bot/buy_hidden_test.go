package bot

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

// «Продлить» показывает тариф подписки, даже если он больше не продаётся: абонент продлевает его по своей цене.
// Другой абонент скрытого тарифа не видит.
func TestExtendOwnHiddenTariff(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	u := e.start(t)
	old := e.tariff(t, "Старый", core.Period{Days: 30, Price: 15000})
	e.tariff(t, "Новый", core.Period{Days: 30, Price: 25000})
	e.topup(t, u.ID, 50000)
	if _, err := coretest.Buy(ctx, e.c, u.ID, old.ID, 30); err != nil {
		t.Fatal(err)
	}
	old.Active = false
	if _, err := e.c.SaveTariff(ctx, e.c.ConsoleActor(), old); err != nil {
		t.Fatal(err)
	}
	id := strconv.FormatInt(old.ID, 10)

	e.press(t, userTg, 5, "buy")
	if got := render(e.api.take()); !strings.Contains(got, "[Старый → bt:"+id+"]") || !strings.Contains(got, "[Новый → bt:") {
		t.Fatalf("в «Продлить» нет своего скрытого тарифа: %s", got)
	}
	e.press(t, userTg, 5, "bok:"+id+":30:15000")
	e.api.take()
	if got, _ := e.c.UserByTg(ctx, userTg); got.Balance != 50000-2*15000 {
		t.Fatalf("продление своего скрытого тарифа: баланс %d", got.Balance)
	}

	const otherTg = 1002
	e.text(t, otherTg, "/start")
	e.api.take()
	e.press(t, otherTg, 6, "buy")
	if got := render(e.api.take()); strings.Contains(got, "Старый") {
		t.Fatalf("чужой скрытый тариф в списке: %s", got)
	}
}
