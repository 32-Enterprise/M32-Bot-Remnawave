package bot

import (
	"context"
	"errors"
	"strconv"

	"github.com/32-Enterprise/worker/core"
)

// onCancelPlanAsk спрашивает, отменить ли ждущую смену тарифа.
func (b *Bot) onCancelPlanAsk(ctx context.Context, r *req, _ Data) error {
	return b.show(ctx, r, Screen{Text: b.t(r, "plan.cancel_ask", nil),
		Rows: [][]Button{{b.btn(r, "btn.cancel_plan_ok", "pcanok"), b.btn(r, "btn.keep", "sub")}}})
}

func (b *Bot) onCancelPlan(ctx context.Context, r *req, _ Data) error {
	if _, err := b.core.CancelPlanOnce(ctx, r.user.ID, pressID(r)); err != nil {
		return err
	}
	_ = b.answer(ctx, r, b.t(r, "plan.cancelled", nil))
	return b.showSub(ctx, r)
}

// onTrafficPacks показывает пакеты трафика с ценами. Без аргументов: список, с пакетом и ценой: покупка пакета.
// Кнопка несёт цену с экрана: цена изменилась или кнопка старая, без цены: ничего не списано, пакеты показаны
// заново с текущими ценами.
func (b *Bot) onTrafficPacks(ctx context.Context, r *req, d Data) error {
	gb, ok := d.Int(0)
	price, priced := d.Int(1)
	if !ok || !priced {
		return b.showTrafficPacks(ctx, r)
	}
	if !b.once(r, d) {
		return b.answer(ctx, r, b.t(r, "bot.busy", nil))
	}
	_, _, err := b.core.BuyTrafficOnce(ctx, r.user.ID, gb, price, pressID(r))
	if err != nil {
		b.forget(pressKey(r.from.ID, r.msgID, d))
	}
	if errors.Is(err, core.ErrPriceChanged) {
		_ = b.fail(ctx, r, err)
		return b.showTrafficPacks(ctx, r)
	}
	if err != nil {
		return b.addonError(ctx, r, err)
	}
	_ = b.answer(ctx, r, b.t(r, "addons.done", nil))
	return b.afterPaid(ctx, r, func() error { return b.showSub(ctx, r) })
}

// showTrafficPacks показывает пакеты трафика с текущими ценами, кнопка пакета несёт его цену.
func (b *Bot) showTrafficPacks(ctx context.Context, r *req) error {
	offer, err := b.core.Addons(ctx, r.user.ID)
	if err != nil {
		return err
	}
	s := Screen{Text: b.t(r, "addons.traffic_choose", nil)}
	for _, p := range offer.Traffic {
		s.Rows = append(s.Rows, []Button{{Key: "btn.traffic_pack", Text: b.t(r, "btn.traffic_pack", map[string]string{
			"gb": strconv.FormatInt(p.GB, 10), "price": money(p.Price)}), Data: data("at", p.GB, p.Price)}})
	}
	s.Rows = append(s.Rows, b.up(r, "addons_traffic"))
	return b.show(ctx, r, s)
}

// onDevice показывает цену устройства до конца периода и покупает после подтверждения. Кнопка несёт цену с экрана:
// цена изменилась или кнопка старая, без цены: ничего не списано, подтверждение показано с текущей ценой.
func (b *Bot) onDevice(ctx context.Context, r *req, d Data) error {
	if len(d.Args) == 0 || d.Args[0] != "ok" {
		return b.showDevice(ctx, r)
	}
	price, ok := d.Int(1)
	if !ok {
		return b.showDevice(ctx, r) // кнопка до сверки цены: покажем подтверждение с текущей ценой
	}
	if !b.once(r, d) {
		return b.answer(ctx, r, b.t(r, "bot.busy", nil))
	}
	_, _, err := b.core.BuyDeviceOnce(ctx, r.user.ID, price, pressID(r))
	if err != nil {
		b.forget(pressKey(r.from.ID, r.msgID, d))
	}
	if errors.Is(err, core.ErrPriceChanged) {
		_ = b.fail(ctx, r, err)
		return b.showDevice(ctx, r)
	}
	if err != nil {
		return b.addonError(ctx, r, err)
	}
	_ = b.answer(ctx, r, b.t(r, "addons.done", nil))
	return b.afterPaid(ctx, r, func() error { return b.showSub(ctx, r) })
}

// showDevice показывает цену устройства до конца периода и кнопку покупки с этой ценой.
func (b *Bot) showDevice(ctx context.Context, r *req) error {
	offer, err := b.core.Addons(ctx, r.user.ID)
	if err != nil {
		return err
	}
	if offer.DevicePrice <= 0 {
		return core.ErrAddonOff
	}
	vars := map[string]string{"price": money(offer.DevicePrice)}
	return b.show(ctx, r, Screen{Text: b.t(r, "addons.device_ask", vars), Rows: [][]Button{{{Key: "btn.device_buy",
		Text: b.t(r, "btn.device_buy", vars), Data: data("ad", "ok", offer.DevicePrice)}, b.btn(r, "btn.cancel", "sub")}}})
}

// addonError: не хватило денег на докупку, предлагаем пополнить на разницу. Остальное как обычная ошибка.
func (b *Bot) addonError(ctx context.Context, r *req, err error) error {
	var need *core.NeedMoney
	if errors.As(err, &need) {
		return b.show(ctx, r, Screen{Text: b.t(r, "addons.need", map[string]string{"missing": money(need.Missing)}),
			Rows: [][]Button{{{Key: "btn.topup_missing", Text: b.t(r, "btn.topup_missing", map[string]string{"missing": money(need.Missing)}),
				Data: data("tp", need.Missing)}}, b.up(r, "addons_need")}})
	}
	return err
}
