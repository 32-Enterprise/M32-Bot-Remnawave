package core_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

func addonEnv(t *testing.T) (*env, core.Tariff) {
	t.Helper()
	e := newEnv(t)
	for k, v := range map[string]string{"addons.traffic": "10:15000,50:50000", "addons.device_month": "10000"} {
		if err := e.cfg.Set(k, v); err != nil {
			t.Fatal(err)
		}
	}
	tr, err := e.c.SaveTariff(context.Background(), core.AsActor(owner), core.Tariff{Name: "Месяц", Active: true, TrafficBytes: 100 << 30,
		Devices: 3, Squads: []string{"a"}, Periods: []core.Period{{Days: 30, Price: 25000}}})

	if err != nil {
		t.Fatal(err)
	}
	e.topup(t, 100000)
	if _, err := e.c.Buy(context.Background(), e.user.ID, tr.ID, 30); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	return e, tr
}

func TestBuyTraffic(t *testing.T) {
	ctx := context.Background()
	e, _ := addonEnv(t)
	before := e.balance(t)
	if _, err := e.c.BuyTraffic(ctx, e.user.ID, 10); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	if e.balance(t) != before-15000 {
		t.Fatalf("за 10 ГБ списано %d", before-e.balance(t))
	}
	if pu, _ := e.panel.User("u1001"); pu.TrafficBytes != 110<<30 {
		t.Fatalf("лимит в панели %d, ждали 110 ГБ", pu.TrafficBytes)
	}
	if _, err := e.c.BuyTraffic(ctx, e.user.ID, 7); !errors.Is(err, core.ErrAddonOff) {
		t.Fatalf("пакета 7 ГБ нет: %v", err)
	}
}

func TestBuyDeviceProrated(t *testing.T) {
	ctx := context.Background()
	e, _ := addonEnv(t)
	e.clock.Add(15 * day) // осталось 15 дней из 30
	before := e.balance(t)
	if _, err := e.c.BuyDevice(ctx, e.user.ID); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	if got := before - e.balance(t); got != 5000 {
		t.Fatalf("устройство на 15 дней стоило %d, ждали 5000", got)
	}
	if pu, _ := e.panel.User("u1001"); pu.Devices != 4 {
		t.Fatalf("устройств в панели %d, ждали 4", pu.Devices)
	}
}

// Цена устройства, которую видел абонент, сверяется в транзакции покупки: другая цена даёт ErrPriceChanged,
// ничего не списано и не докуплено, цена ноль отказ ErrInvalid. С текущей ценой тот же ключ покупает.
func TestBuyDevicePriceChecked(t *testing.T) {
	ctx := context.Background()
	e, _ := addonEnv(t)
	offer, err := e.c.Addons(ctx, e.user.ID)
	if err != nil || offer.DevicePrice != 10000 {
		t.Fatalf("цена устройства %d: %v", offer.DevicePrice, err)
	}
	before := e.balance(t)
	if err := e.cfg.Set("addons.device_month", "30000"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := e.c.BuyDeviceOnce(ctx, e.user.ID, offer.DevicePrice, "dev-key-000000000001"); !errors.Is(err, core.ErrPriceChanged) {
		t.Fatalf("старая цена: %v", err)
	}
	if _, _, err := e.c.BuyDeviceOnce(ctx, e.user.ID, 0, "dev-key-000000000001"); !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("цена ноль: %v", err)
	}
	if sub, _ := e.c.Sub(ctx, e.user.ID); sub.ExtraDevices != 0 || e.balance(t) != before {
		t.Fatalf("докуплено %d, списано %d", sub.ExtraDevices, before-e.balance(t))
	}
	if _, _, err := e.c.BuyDeviceOnce(ctx, e.user.ID, 30000, "dev-key-000000000001"); err != nil || e.balance(t) != before-30000 {
		t.Fatalf("новая цена: %v, списано %d", err, before-e.balance(t))
	}
}

// Цена пакета трафика, которую видел абонент, сверяется в транзакции покупки: другая цена даёт ErrPriceChanged,
// ничего не списано и не докуплено, цена ноль отказ ErrInvalid. С текущей ценой тот же ключ покупает.
func TestBuyTrafficPriceChecked(t *testing.T) {
	ctx := context.Background()
	e, _ := addonEnv(t)
	before := e.balance(t)
	if err := e.cfg.Set("addons.traffic", "10:45000"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := e.c.BuyTrafficOnce(ctx, e.user.ID, 10, 15000, "trf-key-000000000001"); !errors.Is(err, core.ErrPriceChanged) {
		t.Fatalf("старая цена: %v", err)
	}
	if _, _, err := e.c.BuyTrafficOnce(ctx, e.user.ID, 10, 0, "trf-key-000000000001"); !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("цена ноль: %v", err)
	}
	if sub, _ := e.c.Sub(ctx, e.user.ID); sub.ExtraTrafficBytes != 0 || e.balance(t) != before {
		t.Fatalf("докуплено %d, списано %d", sub.ExtraTrafficBytes, before-e.balance(t))
	}
	if _, _, err := e.c.BuyTrafficOnce(ctx, e.user.ID, 10, 45000, "trf-key-000000000001"); err != nil || e.balance(t) != before-45000 {
		t.Fatalf("новая цена: %v, списано %d", err, before-e.balance(t))
	}
}

func TestRenewWithDevices(t *testing.T) {
	ctx := context.Background()
	e, tr := addonEnv(t)
	for range 2 {
		if _, err := e.c.BuyDevice(ctx, e.user.ID); err != nil {
			t.Fatal(err)
		}
	}
	q, err := e.c.Quote(ctx, e.user.ID, tr.ID, 30)
	if err != nil || q.Price != 25000+2*10000 {
		t.Fatalf("продление с двумя устройствами: %+v %v", q, err)
	}
	before := e.balance(t)
	sub, err := e.c.Buy(ctx, e.user.ID, tr.ID, 30)
	if err != nil || before-e.balance(t) != 45000 || sub.ExtraDevices != 2 {
		t.Fatalf("продление: списано %d, устройств %d (%v)", before-e.balance(t), sub.ExtraDevices, err)
	}
}

// У тарифа стало «без лимита» устройств: докупленные устройства ничего не дают, и за них не платят ни при продлении,
// ни в автопродлении, ни в сумме автоплатежа. Расчёт равен цене срока, как на кнопке срока.
func TestRenewNoDeviceFeeOnUnlimitedTariff(t *testing.T) {
	ctx := context.Background()
	e, tr := addonEnv(t)
	for range 2 {
		if _, err := e.c.BuyDevice(ctx, e.user.ID); err != nil {
			t.Fatal(err)
		}
	}
	tr.Devices = 0
	if _, err := e.c.SaveTariff(ctx, core.AsActor(owner), tr); err != nil {
		t.Fatal(err)
	}
	if q, err := e.c.Quote(ctx, e.user.ID, tr.ID, 30); err != nil || q.Price != 25000 {
		t.Fatalf("расчёт продления: %+v %v", q, err)
	}
	if pr, err := e.c.ConsentProposal(ctx, e.user.ID); err != nil || pr.Amount != 25000 {
		t.Fatalf("сумма автоплатежа: %+v %v", pr, err)
	}
	if err := e.c.SetAutoRenew(ctx, e.user.ID, true); err != nil {
		t.Fatal(err)
	}
	e.clock.Add(29*day + time.Hour)
	before := e.balance(t)
	if n, err := e.c.AutoRenewDue(ctx); err != nil || n != 1 {
		t.Fatalf("автопродление: %d %v", n, err)
	}
	if got := before - e.balance(t); got != 25000 {
		t.Fatalf("автопродление списало %d, ждали цену срока 25000", got)
	}
}

func TestAddonsNeedLimits(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	if err := e.cfg.Set("addons.device_month", "10000"); err != nil {
		t.Fatal(err)
	}
	if err := e.cfg.Set("addons.traffic", "10:15000"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.BuyDevice(ctx, e.user.ID); !errors.Is(err, core.ErrNoSub) {
		t.Fatalf("без подписки: %v", err)
	}
	unl, _ := e.c.SaveTariff(ctx, core.AsActor(owner), core.Tariff{Name: "Безлимит", Active: true, Squads: []string{"a"}, Periods: []core.Period{{Days: 30, Price: 100}}})
	e.topup(t, 1000)
	if _, err := e.c.Buy(ctx, e.user.ID, unl.ID, 30); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.BuyTraffic(ctx, e.user.ID, 10); !errors.Is(err, core.ErrUnlimited) {
		t.Fatalf("безлимит трафика: %v", err)
	}
	if _, err := e.c.BuyDevice(ctx, e.user.ID); !errors.Is(err, core.ErrUnlimited) {
		t.Fatalf("безлимит устройств: %v", err)
	}
}

func TestExtrasResetOnExpire(t *testing.T) {
	ctx := context.Background()
	e, _ := addonEnv(t)
	if _, err := e.c.BuyTraffic(ctx, e.user.ID, 10); err != nil {
		t.Fatal(err)
	}
	e.clock.Add(31 * day)
	if _, err := e.c.ExpireDue(ctx); err != nil {
		t.Fatal(err)
	}
	if s, _ := e.c.Sub(ctx, e.user.ID); s.ExtraTrafficBytes != 0 || s.ExtraDevices != 0 {
		t.Fatalf("докупленное после окончания: %+v", s)
	}
}
