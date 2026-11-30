package core_test

import (
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

// TestFaultLifecycle: сбой хранилища в истечении с мягким доступом и сменой тарифа, переносе из панели и из бота, рассылке
// и смене пароля не оставляет полусостояния, следующий прогон доводит дело.
func TestFaultLifecycle(t *testing.T) {
	sweep(t, []sweepCase{
		{name: "истечение с мягким доступом", swallow: true, heal: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newEnv(t)
			graceOn(t, e)
			e.bought(t)
			e.clock.Add(31 * 24 * time.Hour)
			return e.st, func() error { _, err := e.c.ExpireDue(ctxBg); return err }
		}},
		{name: "конец мягкого доступа", swallow: true, heal: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newEnv(t)
			graceOn(t, e)
			e.bought(t)
			e.clock.Add(31 * 24 * time.Hour)
			if _, err := e.c.ExpireDue(ctxBg); err != nil {
				t.Fatal(err)
			}
			e.process(t)
			e.clock.Add(4 * 24 * time.Hour)
			return e.st, func() error { _, err := e.c.ExpireDue(ctxBg); return err }
		}},
		{name: "смена тарифа в конце срока", swallow: true, heal: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newEnv(t)
			e.bought(t)
			tr := e.tariff(t, "Другой", core.Period{Days: 30, Price: 100})
			if _, err := e.c.Buy(ctxBg, e.user.ID, tr.ID, 30); err != nil {
				t.Fatal(err)
			}
			e.clock.Add(31 * 24 * time.Hour)
			return e.st, func() error { _, err := e.c.ExpireDue(ctxBg); return err }
		}},
		{name: "докупленные устройства кончаются", swallow: true, heal: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e, _ := addonEnv(t)
			if _, err := e.c.BuyDevice(ctxBg, e.user.ID); err != nil {
				t.Fatal(err)
			}
			if _, _, err := e.c.GrantDaysOnce(ctxBg, core.AsActor(owner), e.user.ID, 10, "grant-key-0000000001"); err != nil {
				t.Fatal(err)
			}
			e.clock.Add(31 * 24 * time.Hour)
			return e.st, func() error { _, err := e.c.ExpireDue(ctxBg); return err }
		}},
		{name: "перенос из панели", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newEnv(t)
			e.listed("r1", "old_one", 2001, 0)
			e.listed("r2", "no_tg", 0, 1)
			e.listed("r3", "ivan", e.user.TgID, 0)
			return e.st, func() error { _, err := e.c.ImportPanel(ctxBg, core.AsActor(owner), true); return err }
		}},
		{name: "переезд из бота", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newEnv(t)
			e.inPanel(1, 40, "ACTIVE")
			b := core.MigBundle{Source: core.MigBedolaga,
				Users:     []core.MigUser{{Ref: 1, TgID: 5001, Balance: 700, Banned: true}, {Ref: 2, TgID: e.user.TgID, ReferrerRef: 1, Balance: 300}},
				Subs:      []core.MigSub{{Ref: 1, UserRef: 1, PanelUUID: botUUID(1), ExpireAt: t0.AddDate(0, 0, 40), Status: "active"}},
				Promos:    []core.MigPromo{{Ref: 1, Code: "CASH500", Kind: core.PromoMoney, Value: 5000, MaxUses: 10, Active: true}},
				PromoUses: []core.MigPromoUse{{Code: "CASH500", UserRef: 2}}}
			return e.st, func() error { _, err := e.c.ImportBot(ctxBg, core.AsActor(owner), b, true); return err }
		}},
		{name: "рассылка", swallow: true, heal: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newBcEnv(t)
			e.running(t, 3)
			return e.st, func() error { _, err := e.c.RunBroadcast(ctxBg); return err }
		}},
		{name: "отмена идущей рассылки", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newBcEnv(t)
			b := e.running(t, 3)
			return e.st, func() error { return e.c.CancelBroadcast(ctxBg, core.AsActor(owner), b.ID) }
		}},
		{name: "пароль владельца", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newEnv(t)
			return e.st, func() error { return e.c.SetOwnerPassword(ctxBg, ownerPass) }
		}},
		{name: "письма из очереди", swallow: true, heal: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := mailEnv(t)
			if err := e.c.EmailStart(ctxBg, "ivan@example.com", "ru", web); err != nil {
				t.Fatal(err)
			}
			return e.st, func() error { _, err := e.c.ProcessDue(ctxBg); return err }
		}},
		{name: "сводка админам", swallow: true, heal: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newCfgEnv(t)
			e.clock.Add(24 * time.Hour)
			return e.st, func() error { _, err := e.c.SendSummary(ctxBg); return err }
		}},
	})
}
