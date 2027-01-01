package bot

import (
	"context"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

func TestAddonScreens(t *testing.T) {
	e := newEnv(t)
	e.set(t, "addons.traffic", "10:15000,50:50000", "addons.device_month", "10000")
	u := e.start(t)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
	e.topup(t, u.ID, 100000)
	if _, err := coretest.Buy(context.Background(), e.c, u.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	e.sync(t)
	e.press(t, userTg, 5, "sub")
	if got := render(e.api.take()); !strings.Contains(got, "→ at]") || !strings.Contains(got, "→ ad]") {
		t.Fatalf("на экране подписки нет докупки: %s", got)
	}
	e.press(t, userTg, 5, "at")
	golden(t, "addons_traffic", e.api.take())
	e.press(t, userTg, 5, "at:10:15000")
	e.press(t, userTg, 5, "at:10:15000") // двойной клик
	if got, _ := e.c.UserByTg(context.Background(), userTg); got.Balance != 100000-25000-15000 {
		t.Fatalf("двойной клик по пакету: баланс %d", got.Balance)
	}
	e.api.take()
	e.press(t, userTg, 5, "ad")
	golden(t, "addons_device", e.api.take())
	e.press(t, userTg, 5, "ad:ok:10000")
	sub, _ := e.c.Sub(context.Background(), u.ID)
	if sub.ExtraDevices != 1 || sub.ExtraTrafficBytes != 10<<30 {
		t.Fatalf("докуплено: %+v", sub)
	}
}

func TestAddonNotEnoughMoney(t *testing.T) {
	e := newEnv(t)
	e.set(t, "addons.traffic", "10:15000")
	u := e.start(t)
	tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
	e.topup(t, u.ID, 25000)
	if _, err := coretest.Buy(context.Background(), e.c, u.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	e.press(t, userTg, 5, "at:10:15000")
	if got := render(e.api.take()); !strings.Contains(got, "Не хватает <b>150 ₽</b>") || !strings.Contains(got, "tp:15000") {
		t.Fatalf("не хватает на пакет: %s", got)
	}
}

// Кнопка «Докупить» несёт цену устройства с экрана. Цена изменилась или кнопка старая, без цены: ничего не куплено
// и не списано, экран подтверждения показан заново с текущей ценой.
func TestAddonDevicePriceChecked(t *testing.T) {
	for name, press := range map[string]string{"цена изменилась": "ad:ok:10000", "старая кнопка": "ad:ok"} {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			e := newEnv(t)
			e.set(t, "addons.device_month", "30000")
			u := e.start(t)
			tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
			e.topup(t, u.ID, 100000)
			if _, err := coretest.Buy(ctx, e.c, u.ID, tr.ID, 30); err != nil {
				t.Fatal(err)
			}
			e.sync(t)
			e.api.take()
			e.press(t, userTg, 5, press)
			sub, _ := e.c.Sub(ctx, u.ID)
			if got, _ := e.c.UserByTg(ctx, userTg); sub.ExtraDevices != 0 || got.Balance != 100000-25000 {
				t.Fatalf("куплено: устройств %d, баланс %d", sub.ExtraDevices, got.Balance)
			}
			if got := render(e.api.take()); !strings.Contains(got, "[Докупить за 300 ₽ → ad:ok:30000]") {
				t.Fatalf("нет подтверждения с текущей ценой: %s", got)
			}
		})
	}
}

// Кнопка пакета трафика несёт цену с экрана. Цена изменилась или кнопка старая, без цены: ничего не куплено
// и не списано, пакеты показаны заново с текущими ценами.
func TestAddonTrafficPriceChecked(t *testing.T) {
	for name, press := range map[string]string{"цена изменилась": "at:10:15000", "старая кнопка": "at:10"} {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			e := newEnv(t)
			e.set(t, "addons.traffic", "10:45000")
			u := e.start(t)
			tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
			e.topup(t, u.ID, 100000)
			if _, err := coretest.Buy(ctx, e.c, u.ID, tr.ID, 30); err != nil {
				t.Fatal(err)
			}
			e.sync(t)
			e.api.take()
			e.press(t, userTg, 5, press)
			sub, _ := e.c.Sub(ctx, u.ID)
			if got, _ := e.c.UserByTg(ctx, userTg); sub.ExtraTrafficBytes != 0 || got.Balance != 100000-25000 {
				t.Fatalf("куплено: трафика %d, баланс %d", sub.ExtraTrafficBytes, got.Balance)
			}
			if got := render(e.api.take()); !strings.Contains(got, "[+10 ГБ за 450 ₽ → at:10:45000]") {
				t.Fatalf("нет пакетов с текущей ценой: %s", got)
			}
		})
	}
}
