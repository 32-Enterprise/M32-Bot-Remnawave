package core_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/pay/stars"
)

type starsEnv struct {
	*env
	gw     *stars.Gateway
	tariff core.Tariff
	refund error // что ответит Telegram на возврат
	asked  []string
}

func newStarsEnv(t *testing.T) *starsEnv {
	t.Helper()
	e := &starsEnv{env: newEnv(t)}
	if err := e.cfg.Set("stars.enabled", "true"); err != nil {
		t.Fatal(err)
	}
	e.gw = stars.New(e.cfg)
	e.gw.Refunder = func(_ context.Context, tg int64, charge string) error {
		e.asked = append(e.asked, charge)
		return e.refund
	}
	e.c = core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner,
		Gateways: []core.Gateway{e.gw}})
	e.tariff = e.env.tariff(t, "Месяц", core.Period{Days: 30, Price: 15000})
	return e
}

func TestRecurringCharge(t *testing.T) {
	e := newStarsEnv(t)
	ctx := context.Background()
	sub, err := e.c.ChargeRecurring(ctx, e.user.ID, e.tariff.ID, "charge-1", 100, false)
	if err != nil {
		t.Fatal(err)
	}
	if !sub.ExpiresAt.Equal(t0.Add(30 * 24 * time.Hour)) {
		t.Fatalf("первое списание: срок %v", sub.ExpiresAt)
	}
	if _, err := e.c.ChargeRecurring(ctx, e.user.ID, e.tariff.ID, "charge-1", 100, false); err != nil {
		t.Fatal(err)
	}
	again, _ := e.c.Sub(ctx, e.user.ID)
	if !again.ExpiresAt.Equal(sub.ExpiresAt) {
		t.Fatalf("повтор того же списания продлил подписку: %v", again.ExpiresAt)
	}
	e.clock.Add(30 * 24 * time.Hour)
	next, err := e.c.ChargeRecurring(ctx, e.user.ID, e.tariff.ID, "charge-2", 100, false)
	if err != nil {
		t.Fatal(err)
	}
	if !next.ExpiresAt.Equal(t0.Add(60 * 24 * time.Hour)) {
		t.Fatalf("второе списание: срок %v", next.ExpiresAt)
	}
	if b := balance(t, e.st, e.user.ID); b != 0 {
		t.Fatalf("деньги автоплатежа звёздами должны уйти на продление, баланс %d", b)
	}
}

func TestRecurringCanceledLivesToEnd(t *testing.T) {
	e := newStarsEnv(t)
	ctx := context.Background()
	if _, err := e.c.ChargeRecurring(ctx, e.user.ID, e.tariff.ID, "charge-1", 100, false); err != nil {
		t.Fatal(err)
	}
	// Абонент отменил автоплатёж звёздами в Telegram: следующего списания нет.
	e.clock.Add(29 * 24 * time.Hour)
	if n, _ := e.c.ExpireDue(ctx); n != 0 {
		t.Fatal("подписка отключилась до конца оплаченного срока")
	}
	e.clock.Add(24 * time.Hour)
	if n, _ := e.c.ExpireDue(ctx); n != 1 {
		t.Fatal("подписка без списания не закончилась в срок")
	}
}

func TestRefundStars(t *testing.T) {
	e := newStarsEnv(t)
	ctx := context.Background()
	p, inv, err := e.c.CreatePayment(ctx, e.user.ID, "stars", 30000)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.c.Credit(ctx, "stars", core.GatewayEvent{PaymentID: p.ID, ExternalID: "charge-9", ExtAmount: inv.ExtAmount, Status: core.PayPaid}); err != nil {
		t.Fatal(err)
	}
	if err := e.c.RefundStars(core.WithIP(ctx, "203.0.113.9"), core.AsActor(1), p.ID); err != nil {
		t.Fatal(err)
	}
	e.process(t)
	web := 0
	for _, n := range e.notes.ToAdmins {
		if n.Key == "admin.owner_stars_refund" && n.Vars["ip"] == "203.0.113.9" {
			web++
			// Сумма звёздами и рублями, как в других тревогах о звёздах: копейки бот пишет рублями.
			if n.Vars["payment"] != fmt.Sprint(p.ID) || n.Vars["stars"] != fmt.Sprint(inv.ExtAmount) || n.Vars["amount"] != "30000" {
				t.Fatalf("сумма в уведомлении о возврате: %+v", n.Vars)
			}
		}
	}
	if web != 1 {
		t.Fatalf("возврат из веб-сессии без уведомления владельцу: %d", web)
	}
	if len(e.asked) != 1 || e.asked[0] != "charge-9" {
		t.Fatalf("Telegram не спросили о возврате: %v", e.asked)
	}
	if got := e.st.Payment(p.ID).Status; got != core.PayRefunded {
		t.Fatalf("платёж после возврата: %s", got)
	}
	if b := balance(t, e.st, e.user.ID); b != 0 {
		t.Fatalf("после возврата баланс %d, ждали 0", b)
	}
	if err := e.c.RefundStars(ctx, core.AsActor(1), p.ID); !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("повторный возврат: ждали ErrInvalid, получили %v", err)
	}
}

func TestRefundCutsDaysWhenMoneySpent(t *testing.T) {
	e := newStarsEnv(t)
	ctx := context.Background()
	sub, err := e.c.ChargeRecurring(ctx, e.user.ID, e.tariff.ID, "charge-1", 100, false)
	if err != nil {
		t.Fatal(err)
	}
	var paid core.Payment
	for id := int64(1); id < 50; id++ {
		if p := e.st.Payment(id); p.Recurring {
			paid = p
		}
	}
	if err := e.c.RefundStars(ctx, core.AsActor(1), paid.ID); err != nil {
		t.Fatal(err)
	}
	after, _ := e.c.Sub(ctx, e.user.ID)
	if !after.ExpiresAt.Equal(sub.ExpiresAt.Add(-30 * 24 * time.Hour)) {
		t.Fatalf("деньги потрачены на подписку, ждали срез 30 дней: было %v, стало %v", sub.ExpiresAt, after.ExpiresAt)
	}
}

// Срок, купленный с докупленным устройством, срезается при возврате по цене этой покупки: снимаются ровно её дни,
// дни прежнего платежа и устройство остаются.
func TestRefundCutCountsExtraDevices(t *testing.T) {
	e := newStarsEnv(t)
	ctx := context.Background()
	if err := e.cfg.Set("addons.device_month", "3000"); err != nil {
		t.Fatal(err)
	}
	e.tariff.Devices = 2
	if _, err := e.c.SaveTariff(ctx, core.AsActor(owner), e.tariff); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.ChargeRecurring(ctx, e.user.ID, e.tariff.ID, "charge-1", 100, false); err != nil {
		t.Fatal(err)
	}
	e.topup(t, 3000)
	if _, err := e.c.BuyDevice(ctx, e.user.ID); err != nil {
		t.Fatal(err)
	}
	p, inv, err := e.c.CreatePayment(ctx, e.user.ID, "stars", 18000)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.c.Credit(ctx, "stars", core.GatewayEvent{PaymentID: p.ID, ExternalID: "charge-d", ExtAmount: inv.ExtAmount, Status: core.PayPaid}); err != nil {
		t.Fatal(err)
	}
	sub, err := e.c.Buy(ctx, e.user.ID, e.tariff.ID, 30)
	if err != nil || balance(t, e.st, e.user.ID) != 0 || !sub.ExpiresAt.Equal(t0.Add(60*24*time.Hour)) {
		t.Fatalf("продление с устройством: %+v, баланс %d, %v", sub, balance(t, e.st, e.user.ID), err)
	}
	if err := e.c.RefundStars(ctx, core.AsActor(owner), p.ID); err != nil {
		t.Fatal(err)
	}
	after, _ := e.c.Sub(ctx, e.user.ID)
	if !after.ExpiresAt.Equal(t0.Add(30*24*time.Hour)) || after.ExtraDevices != 1 {
		t.Fatalf("после возврата срок %v и устройств %d, ждали %v и 1", after.ExpiresAt, after.ExtraDevices, t0.Add(30*24*time.Hour))
	}
}

func TestRefundRejectedByTelegram(t *testing.T) {
	e := newStarsEnv(t)
	ctx := context.Background()
	e.refund = errors.New("CHARGE_ALREADY_REFUNDED")
	p, inv, err := e.c.CreatePayment(ctx, e.user.ID, "stars", 30000)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.c.Credit(ctx, "stars", core.GatewayEvent{PaymentID: p.ID, ExternalID: "charge-7", ExtAmount: inv.ExtAmount, Status: core.PayPaid}); err != nil {
		t.Fatal(err)
	}
	err = e.c.RefundStars(ctx, core.AsActor(1), p.ID)
	if !errors.Is(err, core.ErrRefundFailed) || !strings.Contains(err.Error(), "CHARGE_ALREADY_REFUNDED") {
		t.Fatalf("ждали отказ с причиной, получили %v", err)
	}
	if got := e.st.Payment(p.ID).Status; got != core.PayPaid {
		t.Fatalf("после отказа платёж изменился: %s", got)
	}
	if b := balance(t, e.st, e.user.ID); b != 30000 {
		t.Fatalf("после отказа баланс %d", b)
	}
}

func TestRecurringKeepsMoneyWhenRenewFails(t *testing.T) {
	e := newStarsEnv(t)
	ctx := context.Background()
	hidden := e.tariff
	hidden.Active = false
	if _, err := e.c.SaveTariff(ctx, core.AsActor(owner), hidden); err != nil {
		t.Fatal(err)
	}
	// Новый абонент, тариф скрыт: продлить нельзя, но звёзды Telegram уже списал.
	if _, err := e.c.ChargeRecurring(ctx, e.user.ID, e.tariff.ID, "charge-x", 100, false); err == nil {
		t.Fatal("ждали ошибку продления")
	}
	if b := balance(t, e.st, e.user.ID); b != 15000 {
		t.Fatalf("деньги за списанные звёзды пропали: баланс %d", b)
	}
	if _, err := e.c.ChargeRecurring(ctx, e.user.ID, e.tariff.ID, "charge-x", 100, false); !errors.Is(err, core.ErrTariffHidden) {
		t.Fatalf("повтор при всё ещё скрытом тарифе: %v", err)
	}
	if b := balance(t, e.st, e.user.ID); b != 15000 {
		t.Fatalf("повтор списания зачислил второй раз: %d", b)
	}
	e.process(t)
	if notified(e.env, "notify.recurring_failed") == 0 {
		t.Fatalf("абонент не узнал, что продления нет: %+v", e.notes.ToUsers)
	}
}

func TestRecurringPaysByActualStars(t *testing.T) {
	e := newStarsEnv(t)
	ctx := context.Background()
	// Цену подняли, а Telegram списывает по старому счёту 100 звёзд (15000 по курсу 150).
	e.tariff.Periods = []core.Period{{Days: 30, Price: 20000}}
	if _, err := e.c.SaveTariff(ctx, core.AsActor(owner), e.tariff); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.ChargeRecurring(ctx, e.user.ID, e.tariff.ID, "charge-old", 100, false); !errors.Is(err, core.ErrNotEnoughMoney) {
		t.Fatalf("по старой цене новая подписка не продлевается: %v", err)
	}
	if b := balance(t, e.st, e.user.ID); b != 15000 {
		t.Fatalf("на баланс должно прийти ровно уплаченное: %d", b)
	}
}

func TestRefundAlreadyDoneInTelegram(t *testing.T) {
	e := newStarsEnv(t)
	ctx := context.Background()
	e.refund = fmt.Errorf("CHARGE_ALREADY_REFUNDED: %w", core.ErrAlreadyRefunded)
	p, inv, err := e.c.CreatePayment(ctx, e.user.ID, "stars", 30000)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.c.Credit(ctx, "stars", core.GatewayEvent{PaymentID: p.ID, ExternalID: "charge-r", ExtAmount: inv.ExtAmount, Status: core.PayPaid}); err != nil {
		t.Fatal(err)
	}
	if err := e.c.RefundStars(ctx, core.AsActor(owner), p.ID); err != nil {
		t.Fatalf("повтор возврата после сбоя должен доводить отмену: %v", err)
	}
	if e.st.Payment(p.ID).Status != core.PayRefunded || balance(t, e.st, e.user.ID) != 0 {
		t.Fatal("отмена зачисления не доведена")
	}
}

func TestRecurringRetryFinishesRenewal(t *testing.T) {
	e := newStarsEnv(t)
	ctx := context.Background()
	hidden := e.tariff
	hidden.Active = false
	if _, err := e.c.SaveTariff(ctx, core.AsActor(owner), hidden); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.ChargeRecurring(ctx, e.user.ID, e.tariff.ID, "charge-y", 100, false); err == nil {
		t.Fatal("ждали сбой продления")
	}
	hidden.Active, hidden.Version = true, tariffVersion(t, e.c, hidden.ID)
	if _, err := e.c.SaveTariff(ctx, core.AsActor(owner), hidden); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err := e.c.ChargeRecurring(ctx, e.user.ID, e.tariff.ID, "charge-y", 100, false); err != nil {
			t.Fatal(err)
		}
	}
	sub, err := e.c.Sub(ctx, e.user.ID)
	if err != nil || !sub.ExpiresAt.Equal(t0.Add(30*24*time.Hour)) || balance(t, e.st, e.user.ID) != 0 {
		t.Fatalf("повтор не довёл продление или продлил дважды: %+v, баланс %d", sub, balance(t, e.st, e.user.ID))
	}
}

// Автоплатёж звёздами на другой тариф, пока идёт текущий, не оформляется: тариф встал бы ждущей сменой, а Telegram
// списывает раз в 30 дней от первой оплаты. На свой тариф и после конца срока оформляется.
func TestCheckStarsSubQueuedSwitch(t *testing.T) {
	e := newStarsEnv(t)
	ctx := context.Background()
	pro := e.env.tariff(t, "Про", core.Period{Days: 30, Price: 30000})
	if err := e.c.CheckStarsSub(ctx, e.user.ID, pro.ID); err != nil {
		t.Fatalf("без подписки: %v", err)
	}
	e.topup(t, 15000)
	if _, err := e.c.Buy(ctx, e.user.ID, e.tariff.ID, 30); err != nil {
		t.Fatal(err)
	}
	if err := e.c.CheckStarsSub(ctx, e.user.ID, pro.ID); !errors.Is(err, core.ErrSubscribeLater) {
		t.Fatalf("другой тариф при идущей подписке: %v", err)
	}
	if err := e.c.CheckStarsSub(ctx, e.user.ID, e.tariff.ID); err != nil {
		t.Fatalf("свой тариф: %v", err)
	}
	if err := e.c.CheckStarsSub(ctx, e.user.ID, 9999); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("нет тарифа: %v", err)
	}
	e.clock.Add(31 * 24 * time.Hour)
	if err := e.c.CheckStarsSub(ctx, e.user.ID, pro.ID); err != nil {
		t.Fatalf("после конца срока: %v", err)
	}
}

// Автоплатёж звёздами и докупленные устройства: счёт считает цену срока вместе с ними, как продление. Устройство
// докупили после оформления: сумма в Telegram прежняя, её хватает на срок без устройства, и подписка продлевается,
// а устройство работает до конца оплаченного срока. Абонент об этом знает.
func TestStarsRenewWithExtraDevice(t *testing.T) {
	const month = 30 * 24 * time.Hour
	newDevEnv := func(t *testing.T) *starsEnv {
		e := newStarsEnv(t)
		for k, v := range map[string]string{"stars.subscription": "true", "addons.device_month": "3000"} {
			if err := e.cfg.Set(k, v); err != nil {
				t.Fatal(err)
			}
		}
		e.tariff.Devices = 2
		if _, err := e.c.SaveTariff(context.Background(), core.AsActor(owner), e.tariff); err != nil {
			t.Fatal(err)
		}
		if _, err := e.c.ChargeRecurring(context.Background(), e.user.ID, e.tariff.ID, "charge-1", 100, true); err != nil {
			t.Fatal(err)
		}
		e.topup(t, 3000)
		if _, err := e.c.BuyDevice(context.Background(), e.user.ID); err != nil {
			t.Fatal(err)
		}
		return e
	}
	t.Run("счёт вместе с устройством", func(t *testing.T) {
		e := newDevEnv(t)
		ctx := context.Background()
		stars, err := e.c.StarsFor30(ctx, e.user.ID, e.tariff)
		if err != nil || stars != 120 {
			t.Fatalf("звёзд за срок с устройством %d (%v), ждали 120", stars, err)
		}
		sub, err := e.c.ChargeRecurring(ctx, e.user.ID, e.tariff.ID, "charge-2", stars, false)
		if err != nil || !sub.ExpiresAt.Equal(t0.Add(2*month)) || sub.ExtraDevices != 1 || !sub.ExtraDevicesUntil.IsZero() {
			t.Fatalf("продление вместе с устройством: %+v %v", sub, err)
		}
	})
	t.Run("устройство докупили после оформления", func(t *testing.T) {
		e := newDevEnv(t)
		ctx := context.Background()
		e.clock.Add(29 * 24 * time.Hour)
		sub, err := e.c.ChargeRecurring(ctx, e.user.ID, e.tariff.ID, "charge-2", 100, false)
		if err != nil || !sub.ExpiresAt.Equal(t0.Add(2*month)) {
			t.Fatalf("списание не продлило подписку: %+v %v", sub, err)
		}
		if sub.ExtraDevices != 1 || !sub.ExtraDevicesUntil.Equal(t0.Add(month)) || balance(t, e.st, e.user.ID) != 0 {
			t.Fatalf("устройство должно дожить оплаченный срок: %+v, баланс %d", sub, balance(t, e.st, e.user.ID))
		}
		e.process(t)
		if notified(e.env, "notify.stars_no_devices") != 1 || notified(e.env, "notify.recurring_failed") != 0 {
			t.Fatalf("уведомления: %+v", e.notes.ToUsers)
		}
		e.clock.Add(2 * 24 * time.Hour)
		if _, err := e.c.ExpireDue(ctx); err != nil {
			t.Fatal(err)
		}
		sub, err = e.c.ChargeRecurring(ctx, e.user.ID, e.tariff.ID, "charge-3", 100, false)
		if err != nil || !sub.ExpiresAt.Equal(t0.Add(3*month)) || sub.ExtraDevices != 0 {
			t.Fatalf("следующее списание: %+v %v", sub, err)
		}
	})
	t.Run("не хватает и на срок без устройства", func(t *testing.T) {
		e := newDevEnv(t)
		ctx := context.Background()
		if _, err := e.c.ChargeRecurring(ctx, e.user.ID, e.tariff.ID, "charge-2", 90, false); !errors.Is(err, core.ErrNotEnoughMoney) {
			t.Fatalf("списание меньше цены срока: %v", err)
		}
		if sub, _ := e.c.Sub(ctx, e.user.ID); !sub.ExpiresAt.Equal(t0.Add(month)) || !sub.ExtraDevicesUntil.IsZero() {
			t.Fatalf("подписка без продления изменилась: %+v", sub)
		}
	})
}
