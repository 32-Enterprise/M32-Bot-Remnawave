package core_test

import (
	"errors"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// step это одно действие сценария денег. weight это как часто оно выбирается.
type step struct {
	name   string
	weight int
	run    func(w *world) error
}

var steps = []step{
	{"платёж", 6, func(w *world) error {
		amounts := []int64{10000, 30000, 50000}
		p, _, err := w.c.CreatePayment(w.ctx, w.user(), "fake", amounts[w.pick.intn(len(amounts))])
		if err == nil {
			w.pays = append(w.pays, p)
		}
		return err
	}},
	// Зачисление и повтор того же вебхука: повтор выпадает, когда платёж выбирается второй раз.
	{"вебхук оплаты", 6, func(w *world) error {
		p, ok := w.payment()
		if !ok {
			return nil
		}
		return w.c.Credit(w.ctx, "fake", core.GatewayEvent{ExternalID: p.ExternalID, ExtAmount: p.ExtAmount, Status: core.PayPaid})
	}},
	{"вебхук с неверной суммой", 2, func(w *world) error {
		p, ok := w.payment()
		if !ok {
			return nil
		}
		return w.c.Credit(w.ctx, "fake", core.GatewayEvent{ExternalID: p.ExternalID, ExtAmount: p.ExtAmount + 1, Status: core.PayPaid})
	}},
	{"вебхук с чужим номером", 2, func(w *world) error {
		p, ok := w.payment()
		q, ok2 := w.payment()
		if !ok || !ok2 || p.ID == q.ID {
			return nil
		}
		return w.c.Credit(w.ctx, "fake", core.GatewayEvent{PaymentID: p.ID, ExternalID: q.ExternalID, ExtAmount: p.ExtAmount, Status: core.PayPaid})
	}},
	{"возврат", 2, func(w *world) error {
		p, ok := w.payment()
		if !ok {
			return nil
		}
		w.shrink[p.UserID] = true // возврат срезает дни, которые не покрыл баланс
		return w.c.Credit(w.ctx, "fake", core.GatewayEvent{ExternalID: p.ExternalID, ExtAmount: p.ExtAmount, Status: core.PayRefunded})
	}},
	// Покупка и смена тарифа: другой тариф при живой подписке встаёт в очередь.
	{"покупка", 6, func(w *world) error {
		uid, tr := w.user(), w.tariff()
		days := w.period(tr)
		q, err := w.c.Quote(w.ctx, uid, tr.ID, days)
		if err != nil {
			return err
		}
		key := w.key("buy")
		out, err := w.c.BuyOrRemember(w.ctx, uid, tr.ID, days, q.Price, key)
		if err != nil {
			return err
		}
		return w.once(uid, "buy", key, out.Short == nil, out.Replayed)
	}},
	{"отмена смены тарифа", 1, func(w *world) error {
		uid, key := w.user(), w.key("cancel")
		replayed, err := w.c.CancelPlanOnce(w.ctx, uid, key)
		if err != nil {
			return err
		}
		return w.once(uid, "cancel", key, true, replayed)
	}},
	{"докупка трафика", 2, func(w *world) error {
		uid, key := w.user(), w.key("traffic")
		_, replayed, err := w.c.BuyTrafficOnce(w.ctx, uid, 10, 15000, key)
		if err != nil {
			return err
		}
		return w.once(uid, "traffic", key, true, replayed)
	}},
	{"докупка устройства", 2, func(w *world) error {
		uid, key := w.user(), w.key("device")
		offer, err := w.c.Addons(w.ctx, uid)
		if err != nil {
			return err
		}
		_, replayed, err := w.c.BuyDeviceOnce(w.ctx, uid, offer.DevicePrice, key)
		if err != nil {
			return err
		}
		return w.once(uid, "device", key, true, replayed)
	}},
	{"промокод на деньги", 2, func(w *world) error {
		_, err := w.c.ApplyPromo(w.ctx, w.user(), " cash-500")
		return err
	}},
	{"промокод на дни", 2, func(w *world) error {
		_, err := w.c.ApplyPromo(w.ctx, w.user(), "DAYS-07")
		return err
	}},
	{"покупка подарка", 3, func(w *world) error {
		uid, tr, key := w.user(), w.tariff(), w.key("gift")
		days := w.period(tr)
		q, err := w.c.GiftQuote(w.ctx, uid, tr.ID, days)
		if err != nil {
			return err
		}
		out, err := w.c.BuyGift(w.ctx, uid, tr.ID, days, q.Price, key)
		if err != nil {
			return err
		}
		if out.Code != "" && !out.Replayed {
			w.gifts = append(w.gifts, giftRef{id: out.Gift.ID, buyer: uid, code: out.Code})
		}
		return w.once(uid, "gift", key, out.Short == nil, out.Replayed)
	}},
	{"подарок забирают", 3, func(w *world) error {
		if len(w.gifts) == 0 {
			return nil
		}
		g := w.gifts[w.pick.intn(len(w.gifts))]
		_, err := w.c.ClaimGift(w.ctx, w.user(), g.code)
		return err
	}},
	{"подарок отменяет покупатель", 1, func(w *world) error {
		if len(w.gifts) == 0 {
			return nil
		}
		g := w.gifts[w.pick.intn(len(w.gifts))]
		_, err := w.c.CancelGift(w.ctx, g.buyer, g.id)
		return err
	}},
	{"возврат незабранных подарков", 1, func(w *world) error {
		n, err := w.c.RefundDueGifts(w.ctx)
		w.jobs["возврат незабранных подарков"] += n
		return err
	}},
	{"автопродление вкл/выкл", 3, func(w *world) error {
		return w.c.SetAutoRenew(w.ctx, w.user(), w.pick.intn(4) > 0)
	}},
	// Абонент включает автопродление, и часы доходят до его окна: иначе окно, включённое автопродление
	// и деньги на балансе совпадали бы редко.
	{"автопродление с баланса", 3, func(w *world) error {
		uid := w.user()
		if err := w.c.SetAutoRenew(w.ctx, uid, true); !expected(err) {
			return err
		}
		sub, err := w.st.SubByUser(w.ctx, uid)
		if err != nil && !errors.Is(err, core.ErrNotFound) {
			return err
		}
		if left := sub.ExpiresAt.Sub(w.clock.Now()) - 5*24*time.Hour; err == nil && left > 0 {
			w.clock.Add(left)
		}
		n, err := w.c.AutoRenewDue(w.ctx)
		w.jobs["автопродление с баланса"] += n
		return err
	}},
	{"часы", 3, func(w *world) error {
		shifts := []time.Duration{time.Hour, 12 * time.Hour, 3 * 24 * time.Hour, 6 * 24 * time.Hour, 20 * 24 * time.Hour}
		w.clock.Add(shifts[w.pick.intn(len(shifts))])
		return nil
	}},
	{"истечение", 2, func(w *world) error {
		n, err := w.c.ExpireDue(w.ctx)
		w.jobs["истечение"] += n
		return err
	}},
	{"ручная правка денег", 3, func(w *world) error {
		amounts := []int64{20000, 5000, -3000, -50000}
		uid, key := w.user(), w.key("adjust")
		_, replayed, err := w.c.AdminAdjustOnce(w.ctx, core.AsActor(owner), uid, amounts[w.pick.intn(len(amounts))], "сценарий", key)
		if err != nil {
			return err
		}
		if !replayed {
			w.adjusts[uid]++
		}
		return w.once(uid, "adjust", key, true, replayed)
	}},
	{"ручные дни", 1, func(w *world) error {
		uid, key := w.user(), w.key("grant")
		_, replayed, err := w.c.GrantDaysOnce(w.ctx, core.AsActor(owner), uid, 1+w.pick.intn(10), key)
		if err != nil {
			return err
		}
		return w.once(uid, "grant", key, true, replayed)
	}},
	{"бан", 1, func(w *world) error { return w.c.Ban(w.ctx, core.AsActor(owner), w.user(), "сценарий") }},
	{"разбан", 1, func(w *world) error { return w.c.Unban(w.ctx, core.AsActor(owner), w.user(), "сценарий") }},
	{"рефералка", 1, func(w *world) error {
		if len(w.users) >= maxUsers {
			return nil
		}
		return w.register()
	}},
	// Переезд из бота заводит знакомых сценарию абонентов по их Telegram ID: исходный id один и тот же, поэтому
	// повторный переезд того же абонента выпадает часто и не должен второй раз зачислить баланс.
	{"переезд из бота", 1, func(w *world) error {
		var users []core.MigUser
		for _, u := range w.users {
			if w.pick.intn(2) == 0 {
				users = append(users, core.MigUser{Ref: u.TgID, TgID: u.TgID, Lang: "en", Balance: int64(1+w.pick.intn(3)) * 1000,
					Banned: w.pick.intn(4) == 0, TrialUsed: true})
			}
		}
		if _, err := w.c.ImportBot(w.ctx, core.AsActor(owner), core.MigBundle{Source: core.MigBedolaga, Users: users}, true); err != nil {
			return err
		}
		moved := map[string]int{}
		for _, l := range w.st.AllLedger() {
			if l.Reason == core.ReasonImport {
				if moved[l.Key]++; moved[l.Key] > 1 || l.RefType != core.RefImport {
					return violation("баланс из бота по ключу %s зачислен второй раз или не своим видом %q", l.Key, l.RefType)
				}
			}
		}
		return nil
	}},
	{"очередь", 2, func(w *world) error {
		_, err := w.c.ProcessDue(w.ctx)
		return err
	}},
}

var stepsWeight = func() int {
	n := 0
	for _, s := range steps {
		n += s.weight
	}
	return n
}()

// next выбирает шаг по весам.
func (w *world) next() step {
	n := w.pick.intn(stepsWeight)
	for _, s := range steps {
		if n < s.weight {
			return s
		}
		n -= s.weight
	}
	return steps[len(steps)-1]
}
