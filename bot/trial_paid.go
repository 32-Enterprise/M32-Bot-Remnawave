package bot

import (
	"context"
	"crypto/rand"
	"encoding/hex"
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
			{{Text: b.t(r, "btn.trial_paid", map[string]string{"price": money(offer.Price)}), Data: "ptt"}},
			b.back(r, "m")}})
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
	s.Rows = append(s.Rows, b.back(r, "m"))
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
		s.Rows = append(s.Rows, []Button{{Text: b.t(r, "btn.period", map[string]string{"days": strconv.Itoa(p.Days), "price": money(p.Price)}),
			Data: data("ptc", t.ID, p.Days)}})
	}
	s.Rows = append(s.Rows, b.back(r, "ptt"))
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
			{{Text: b.t(r, "btn.trial_pay", vars), Data: data("ptk", id, days)}}, b.back(r, data("ptp", id))}})
	}
	return b.show(ctx, r, Screen{Text: b.t(r, "trial.paid_need", vars), Rows: [][]Button{
		{{Text: b.t(r, "btn.topup_missing", vars), Data: data("ptk", id, days)}}, b.back(r, data("ptp", id))}})
}

// onPaidTrialBuy покупает пробный с баланса. Не хватает денег: ядро запоминает выбор, дальше пополнение на разницу.
func (b *Bot) onPaidTrialBuy(ctx context.Context, r *req, d Data) error {
	id, days, ok := d.pair()
	if !ok {
		return core.ErrInvalid
	}
	if !b.once(r, d) {
		return b.answer(ctx, r, b.t(r, "bot.busy", nil))
	}
	raw := make([]byte, 16)
	_, _ = rand.Read(raw) // rand.Read в Go не возвращает ошибку
	out, err := b.core.BuyTrial(ctx, r.user.ID, id, int(days), hex.EncodeToString(raw))
	if err != nil {
		b.forget(pressKey(r.from.ID, r.msgID, d))
		return err
	}
	if out.Short != nil {
		return b.showGateways(ctx, r, out.Short.Missing)
	}
	r.user.TrialUsed = true
	if err := b.say(ctx, r.chatID, b.t(r, "trial.paid_done", map[string]string{"days": strconv.Itoa(out.Sub.PeriodDays)})); err != nil {
		return err
	}
	return b.showConnect(ctx, r)
}
