package core_test

import (
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

// userCase это сценарий абонента с подпиской «Месяц» (env.bought): do получает env и делает действие.
func userCase(name string, do func(t *testing.T, e *env) func() error) sweepCase {
	return sweepCase{name: name, build: func(t *testing.T) (coretest.Inspect, func() error) {
		e := newEnv(t)
		e.bought(t)
		return e.st, do(t, e)
	}}
}

// lenientCase разрешает сценарию не отдавать сбой наверх (показ без необязательной части).
func lenientCase(sc sweepCase) sweepCase {
	sc.swallow = true
	return sc
}

// withDevice это подписка с устройством «a» в панели.
func withDevice(t *testing.T, e *env) {
	t.Helper()
	sub, err := e.c.Sub(ctxBg, e.user.ID)
	if err != nil {
		t.Fatal(err)
	}
	e.panel.AddDevice(sub.PanelUUID, "a")
}

// TestFaultUser: сбой хранилища в действиях абонента и в чтениях кабинета доходит до вызывающего,
// не меняет деньги и сроки наполовину, повтор проходит как без сбоя.
func TestFaultUser(t *testing.T) {
	sweep(t, []sweepCase{
		userCase("язык", func(t *testing.T, e *env) func() error {
			return func() error { return e.c.SetLang(ctxBg, e.user.ID, "en") }
		}),
		userCase("экран", func(t *testing.T, e *env) func() error {
			return func() error { return e.c.SetScreen(ctxBg, e.user.ID, 42) }
		}),
		userCase("заблокировал бота", func(t *testing.T, e *env) func() error {
			return func() error { return e.c.MarkUnreachable(ctxBg, e.user.ID) }
		}),
		userCase("оферта", func(t *testing.T, e *env) func() error {
			if err := e.cfg.Set("legal.offer_url", "https://example.com/offer"); err != nil {
				t.Fatal(err)
			}
			return func() error { return e.c.AcceptLegal(ctxBg, e.user.ID, "1") }
		}),
		userCase("автопродление", func(t *testing.T, e *env) func() error {
			return func() error { return e.c.SetAutoRenew(ctxBg, e.user.ID, true) }
		}),
		userCase("корзина", func(t *testing.T, e *env) func() error {
			tr := e.tariff(t, "Год", core.Period{Days: 365, Price: 1_000_000})
			return func() error { return e.c.RememberBuy(ctxBg, e.user.ID, tr.ID, 365, 1_000_000) }
		}),
		userCase("смена тарифа и её отмена", func(t *testing.T, e *env) func() error {
			tr := e.tariff(t, "Другой", core.Period{Days: 30, Price: 100})
			if _, err := e.c.Buy(ctxBg, e.user.ID, tr.ID, 30); err != nil {
				t.Fatal(err)
			}
			return func() error { _, err := e.c.CancelPlanOnce(ctxBg, e.user.ID, "plan-key-0000000001"); return err }
		}),
		userCase("смена тарифа", func(t *testing.T, e *env) func() error {
			tr := e.tariff(t, "Другой", core.Period{Days: 30, Price: 100})
			return func() error { _, err := e.c.Buy(ctxBg, e.user.ID, tr.ID, 30); return err }
		}),
		// Свои имена устройств при сбое не показываются, список из панели остаётся.
		lenientCase(userCase("устройства", func(t *testing.T, e *env) func() error {
			withDevice(t, e)
			return func() error { _, err := e.c.Devices(ctxBg, e.user.ID); return err }
		})),
		userCase("имя устройства", func(t *testing.T, e *env) func() error {
			withDevice(t, e)
			return func() error { return e.c.RenameDevice(ctxBg, e.user.ID, "a", "Телефон") }
		}),
		userCase("отвязка устройства", func(t *testing.T, e *env) func() error {
			withDevice(t, e)
			return func() error { return e.c.DeleteDevice(ctxBg, e.user.ID, "a") }
		}),
		userCase("сброс устройств", func(t *testing.T, e *env) func() error {
			withDevice(t, e)
			return func() error { return e.c.ResetDevices(ctxBg, e.user.ID) }
		}),
		userCase("новая ссылка", func(t *testing.T, e *env) func() error {
			return func() error { _, err := e.c.RevokeLink(ctxBg, e.user.ID); return err }
		}),
		userCase("цена", func(t *testing.T, e *env) func() error {
			tr := e.tariff(t, "Другой", core.Period{Days: 30, Price: 100})
			return func() error { _, err := e.c.Quote(ctxBg, e.user.ID, tr.ID, 30); return err }
		}),
		userCase("история", func(t *testing.T, e *env) func() error {
			return func() error { _, err := e.c.History(ctxBg, e.user.ID, 10); return err }
		}),
		userCase("рефералка", func(t *testing.T, e *env) func() error {
			return func() error { _, err := e.c.RefStats(ctxBg, e.user.ID); return err }
		}),
		userCase("подарки", func(t *testing.T, e *env) func() error {
			return func() error { _, err := e.c.MyGifts(ctxBg, e.user.ID); return err }
		}),
		userCase("цена подарка", func(t *testing.T, e *env) func() error {
			sub, _ := e.c.Sub(ctxBg, e.user.ID)
			return func() error { _, err := e.c.GiftQuote(ctxBg, e.user.ID, sub.TariffID, 30); return err }
		}),
		userCase("код подарка", func(t *testing.T, e *env) func() error {
			sub, _ := e.c.Sub(ctxBg, e.user.ID)
			q, _ := e.c.GiftQuote(ctxBg, e.user.ID, sub.TariffID, 30)
			if _, err := e.c.BuyGift(ctxBg, e.user.ID, sub.TariffID, 30, q.Price, giftKey); err != nil {
				t.Fatal(err)
			}
			gifts, _ := e.c.MyGifts(ctxBg, e.user.ID)
			return func() error { _, _, err := e.c.GiftCode(ctxBg, e.user.ID, gifts[0].ID); return err }
		}),
		userCase("сообщение в поддержку", func(t *testing.T, e *env) func() error {
			return func() error { return e.c.LinkSupport(ctxBg, -5, 77, e.user.ID) }
		}),
		userCase("карточка поддержки", func(t *testing.T, e *env) func() error {
			return func() error { _, err := e.c.SupportCard(ctxBg, e.user.ID); return err }
		}),
		userCase("событие панели", func(t *testing.T, e *env) func() error {
			sub, _ := e.c.Sub(ctxBg, e.user.ID)
			return func() error {
				return e.c.HandlePanelEvent(ctxBg, core.PanelEvent{Scope: "user", Name: core.EventTrafficLimited, TgID: e.user.TgID, PanelUUID: sub.PanelUUID})
			}
		}),
		userCase("сверка с панелью", func(t *testing.T, e *env) func() error {
			e.panel.Edit("u1001", func(u *core.PanelUser) { u.Devices = 0 })
			return func() error { _, err := e.c.Reconcile(ctxBg); return err }
		}),
		userCase("ошибка админам", func(t *testing.T, e *env) func() error {
			return func() error { return e.c.ReportError(ctxBg, "admin.error", map[string]string{"what": "x"}) }
		}),
		{name: "приход по кампании", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newEnv(t)
			newCampaign(t, e, "blog1", 10)
			return e.st, func() error { _, err := e.c.RegisterCampaign(ctxBg, 2002, "petr", "ru", "blog1"); return err }
		}},
		{name: "чистка кабинета", swallow: true, heal: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newEnv(t)
			if _, _, err := e.c.OpenSession(ctxBg, e.user.ID, core.SessionWeb, web); err != nil {
				t.Fatal(err)
			}
			e.clock.Add(400 * 24 * time.Hour)
			return e.st, func() error { _, err := e.c.CleanCabinet(ctxBg); return err }
		}},
		{name: "чистка поддержки", swallow: true, heal: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newEnv(t)
			if err := e.c.LinkSupport(ctxBg, -5, 77, e.user.ID); err != nil {
				t.Fatal(err)
			}
			e.clock.Add(400 * 24 * time.Hour)
			return e.st, func() error { _, err := e.c.CleanSupport(ctxBg); return err }
		}},
	})
}

// TestFaultAddons: сбой хранилища при докупке устройств, трафика и платного пробного не списывает деньги наполовину.
func TestFaultAddons(t *testing.T) {
	sweep(t, []sweepCase{
		{name: "устройство", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e, _ := addonEnv(t)
			return e.st, func() error {
				_, _, err := e.c.BuyDeviceOnce(ctxBg, e.user.ID, 10000, "dev-key-000000000001")
				return err
			}
		}},
		{name: "трафик", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e, _ := addonEnv(t)
			return e.st, func() error {
				_, _, err := e.c.BuyTrafficOnce(ctxBg, e.user.ID, 10, 15000, "trf-key-000000000001")
				return err
			}
		}},
		{name: "предложение докупок", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e, _ := addonEnv(t)
			return e.st, func() error { _, err := e.c.Addons(ctxBg, e.user.ID); return err }
		}},
		{name: "платный пробный", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newTrialEnv(t, "paid")
			e.topup(t, trialPrice)
			return e.st, func() error { _, err := e.buyTrial(t, "trial-key-000000001"); return err }
		}},
		// Не прочитали баланс для суммы нехватки: отказ остаётся «не хватает денег», без суммы.
		{name: "платный пробный без денег", closed: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newTrialEnv(t, "paid")
			return e.st, func() error { _, err := e.buyTrial(t, "trial-key-000000001"); return err }
		}},
		{name: "корзина после оплаты", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newPayEnv(t)
			tr := e.tariff(t, "Месяц", core.Period{Days: 30, Price: 25000})
			if err := e.c.RememberBuy(ctxBg, e.user.ID, tr.ID, 30, 25000); err != nil {
				t.Fatal(err)
			}
			p, inv, err := e.c.CreatePayment(ctxBg, e.user.ID, "fake", 30000)
			if err != nil {
				t.Fatal(err)
			}
			ext := e.st.Payment(p.ID).ExternalID
			return e.st, func() error {
				return e.c.Credit(ctxBg, "fake", core.GatewayEvent{PaymentID: p.ID, ExternalID: ext, ExtAmount: inv.ExtAmount, Status: core.PayPaid})
			}
		}},
		{name: "проверка оплаты абонентом", build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newPayEnv(t)
			p, inv, err := e.c.CreatePayment(ctxBg, e.user.ID, "fake", 30000)
			if err != nil {
				t.Fatal(err)
			}
			e.fake.Paid[p.ExternalID] = true
			return e.st, func() error { return e.c.CheckPayment(ctxBg, e.user.ID, "fake", p.ID, inv.ExtAmount) }
		}},
		// Сбой отметки «проверяли кассу» только пропускает проверку: абонент видит платёж как есть.
		{name: "мой платёж", swallow: true, build: func(t *testing.T) (coretest.Inspect, func() error) {
			e := newPayEnv(t)
			p, _, err := e.c.CreatePayment(ctxBg, e.user.ID, "fake", 30000)
			if err != nil {
				t.Fatal(err)
			}
			return e.st, func() error { _, err := e.c.MyPayment(ctxBg, e.user.ID, p.ID); return err }
		}},
	})
}
