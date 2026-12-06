package bot

import (
	"context"
	"errors"
	"strconv"

	"github.com/32-Enterprise/worker/core"
)

func (b *Bot) registerPaidTrial() {
	b.acts["trial"] = b.onTrialEntry
	b.acts["trialf"] = b.onTrial
	b.acts["ptt"] = func(ctx context.Context, r *req, _ Data) error { return b.showPaidTrialTariffs(ctx, r) }
	b.acts["ptp"] = b.onPaidTrialPeriods
	b.acts["ptc"] = b.onPaidTrialConfirm
	b.acts["ptk"] = b.onPaidTrialBuy
}

// onTrialEntry ведёт к нужному пробному: платный, бесплатный или выбор между ними.
func (b *Bot) onTrialEntry(ctx context.Context, r *req, d Data) error {
	_, paid := b.core.PaidTrial()
	free := b.core.FreeTrialOn()
	switch {
	case paid && free:
		offer, _ := b.core.PaidTrial()
		return b.show(ctx, r, Screen{Text: b.t(r, "trial.choose", nil), Rows: [][]Button{
			{b.btn(r, "btn.trial_free", "trialf")},
			{{Key: "btn.trial_paid", Text: b.t(r, "btn.trial_paid", map[string]string{"price": money(offer.Price)}), Data: "ptt"}},
			b.up(r, "trial_choose")}})
	case paid:
		return b.showPaidTrialTariffs(ctx, r)
	}
	return b.onTrial(ctx, r, d)
}

func (b *Bot) showPaidTrialTariffs(ctx context.Context, r *req) error {
	offer, on := b.core.PaidTrial()
	if !on {
		return core.ErrTrialOff
	}
	list, err := b.core.Tariffs(ctx)
	if err != nil {
		return err
	}
	s := Screen{Text: b.t(r, "trial.paid_tariffs", map[string]string{"price": money(offer.Price), "days": strconv.Itoa(offer.Days)})}
	if len(list) == 0 {
		s.Text = b.t(r, "buy.no_tariffs", nil)
	}
	for _, t := range list {
		s.Rows = append(s.Rows, []Button{{Text: t.Name, Data: data("ptp", t.ID)}})
	}
	s.Rows = append(s.Rows, b.up(r, "trial_tariffs"))
	return b.show(ctx, r, s)
}

func (b *Bot) onPaidTrialPeriods(ctx context.Context, r *req, d Data) error {
	id, ok := d.Int(0)
	if !ok {
		return core.ErrInvalid
	}
	t, err := b.core.Tariff(ctx, id)
	if err != nil {
		return err
	}
	s := Screen{Text: b.t(r, "trial.paid_periods", map[string]string{"tariff": t.Name})}
	for _, p := range t.Periods {
		s.Rows = append(s.Rows, []Button{{Key: "btn.period", Text: b.t(r, "btn.period", map[string]string{"days": strconv.Itoa(p.Days), "price": money(p.Price)}),
			Data: data("ptc", t.ID, p.Days)}})
	}
	s.Rows = append(s.Rows, b.up(r, "trial_periods"))
	return b.show(ctx, r, s)
}

// onPaidTrialConfirm показывает цену пробного и тариф после него. Денег не хватает: недостача и пополнение на разницу.
func (b *Bot) onPaidTrialConfirm(ctx context.Context, r *req, d Data) error {
	id, days, ok := d.pair()
	if !ok {
		return core.ErrInvalid
	}
	offer, on := b.core.PaidTrial()
	if !on {
		return core.ErrTrialOff
	}
	t, err := b.core.Tariff(ctx, id)
	if err != nil {
		return err
	}
	u, err := b.core.User(ctx, r.user.ID)
	if err != nil {
		return err
	}
	vars := map[string]string{"days": strconv.Itoa(offer.Days), "tariff": t.Name, "after_days": strconv.FormatInt(days, 10),
		"price": money(offer.Price), "balance": money(u.Balance), "missing": money(max(offer.Price-u.Balance, 0))}
	if u.Balance >= offer.Price {
		return b.show(ctx, r, Screen{Text: b.t(r, "trial.paid_confirm", vars), Rows: [][]Button{
			{{Key: "btn.trial_pay", Text: b.t(r, "btn.trial_pay", vars), Data: data("ptk", id, days, offer.Price)}}, b.up(r, "trial_confirm", id)}})
	}
	return b.show(ctx, r, Screen{Text: b.t(r, "trial.paid_need", vars), Rows: [][]Button{
		{{Key: "btn.topup_missing", Text: b.t(r, "btn.topup_missing", vars), Data: data("ptk", id, days, offer.Price)}}, b.up(r, "trial_confirm", id)}})
}

// onPaidTrialBuy покупает пробный с баланса. Не хватает денег: ядро запоминает выбор, дальше пополнение на разницу.
func (b *Bot) onPaidTrialBuy(ctx context.Context, r *req, d Data) error {
	id, days, ok := d.pair()
	if !ok {
		return core.ErrInvalid
	}
	price, ok := d.Int(2)
	if !ok {
		return b.onPaidTrialConfirm(ctx, r, d) // кнопка до сверки цены: покажем подтверждение с текущей ценой
	}
	if !b.once(r, d) {
		return b.answer(ctx, r, b.t(r, "bot.busy", nil))
	}
	out, err := b.core.BuyTrial(ctx, r.user.ID, id, int(days), price, pressID(r))
	if err != nil {
		b.forget(pressKey(r.from.ID, r.msgID, d))
	}
	if errors.Is(err, core.ErrPriceChanged) {
		_ = b.fail(ctx, r, err)
		return b.onPaidTrialConfirm(ctx, r, d)
	}
	if err != nil {
		return err
	}
	if out.Short != nil {
		return b.showGateways(ctx, r, out.Short.Missing)
	}
	r.user.TrialUsed = true
	return b.showConnectAfter(ctx, r, b.t(r, "trial.paid_done", map[string]string{"days": strconv.Itoa(out.Sub.PeriodDays)}))
}
