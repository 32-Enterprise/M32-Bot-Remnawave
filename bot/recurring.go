package bot

import (
	"context"
	"errors"
	"strconv"

	"github.com/bini69-oi/worker/core"
)

func (b *Bot) registerRecurring() {
	b.acts["tpc"] = b.onConsentAsk
	b.acts["tpa"] = b.onGatewaySaving
	b.acts["rec"] = func(ctx context.Context, r *req, _ Data) error { return b.showRecurring(ctx, r) }
	b.acts["recoff"] = b.onRecurringOff
	b.acts["rcf"] = b.onRecurringConfirm
}

// autopayRows добавляет к кассам варианты «с автоплатежом»: нужен запомненный выбор тарифа, по которому подключается автоплатёж.
func (b *Bot) autopayRows(ctx context.Context, r *req, s *Screen, amount int64) {
	if !b.core.RecurringOn() {
		return
	}
	if _, ok := b.core.PendingChoice(ctx, r.user.ID); !ok {
		return
	}
	for _, g := range b.core.RecurringGateways() {
		s.Rows = append(s.Rows, []Button{{Text: b.t(r, "btn.gw_autopay", map[string]string{"title": g.Title}), Data: data("tpc", g.Name, amount)}})
	}
}

// onConsentAsk показывает условия автоплатежа до оплаты. Кнопка «Согласен, оплатить» это явное согласие.
func (b *Bot) onConsentAsk(ctx context.Context, r *req, d Data) error {
	amount, ok := d.Int(1)
	if len(d.Args) != 2 || !ok {
		return core.ErrInvalid
	}
	pb, ok := b.core.PendingChoice(ctx, r.user.ID)
	if !ok {
		return core.ErrNotFound
	}
	terms, _, err := b.core.ConsentTerms(ctx, r.user.ID, pb.TariffID, pb.Days)
	if err != nil {
		return err
	}
	return b.show(ctx, r, Screen{Text: b.t(r, "recurring.consent_ask", map[string]string{"terms": terms}), Rows: [][]Button{
		{b.btn(r, "btn.agree_pay", data("tpa", d.Args[0], amount))}, b.back(r, data("tp", amount))}})
}

// onGatewaySaving создаёт платёж с сохранением способа оплаты. Согласие даёт нажатие кнопки после показа условий.
func (b *Bot) onGatewaySaving(ctx context.Context, r *req, d Data) error {
	amount, ok := d.Int(1)
	if len(d.Args) != 2 || !ok {
		return core.ErrInvalid
	}
	pb, ok := b.core.PendingChoice(ctx, r.user.ID)
	if !ok {
		return core.ErrNotFound
	}
	if !b.once(r, d) {
		return b.answer(ctx, r, b.t(r, "bot.busy", nil))
	}
	_, inv, err := b.core.CreateSavingPayment(ctx, r.user.ID, d.Args[0], amount, "",
		core.ConsentRequest{TariffID: pb.TariffID, Days: pb.Days, Agree: true, Trial: pb.Trial})
	if err != nil {
		b.forget(pressKey(r.from.ID, r.msgID, d))
	}
	var le *core.LimitError
	if errors.As(err, &le) {
		return b.say(ctx, r.chatID, b.t(r, "topup.limits", map[string]string{"min": b.limit(r, le.Min), "max": b.limit(r, le.Max)}))
	}
	if err != nil {
		return err
	}
	vars := map[string]string{"amount": money(amount)}
	s := Screen{Text: b.t(r, "topup.link", vars)}
	if inv.URL != "" {
		s.Rows = append(s.Rows, []Button{{Text: b.t(r, "btn.pay", vars), URL: inv.URL}})
	}
	s.Rows = append(s.Rows, b.back(r, "m"))
	return b.show(ctx, r, s)
}

// showRecurring показывает автоплатёж: состояние, отключение и подтверждение новых условий.
func (b *Bot) showRecurring(ctx context.Context, r *req) error {
	cs, err := b.core.LiveConsent(ctx, r.user.ID)
	if errors.Is(err, core.ErrNoConsent) {
		return b.show(ctx, r, Screen{Text: b.t(r, "recurring.screen_none", nil), Rows: [][]Button{b.back(r, "sub")}})
	}
	if err != nil {
		return err
	}
	name := ""
	if t, err := b.core.Tariff(ctx, cs.TariffID); err == nil {
		name = t.Name
	}
	vars := map[string]string{"tariff": name, "amount": money(cs.Amount), "days": strconv.Itoa(cs.Days)}
	key := "recurring.screen_on"
	if cs.Status == core.ConsentPaused {
		key = "recurring.screen_paused_" + cs.Why
	}
	s := Screen{Text: b.t(r, key, vars)}
	if cs.Status == core.ConsentPaused && (cs.Why == core.PausePrice || cs.Why == core.PauseTariff) {
		s.Rows = append(s.Rows, []Button{b.btn(r, "btn.autopay_confirm", "rcf")})
	}
	s.Rows = append(s.Rows, []Button{b.btn(r, "btn.autopay_off", "recoff")}, b.back(r, "sub"))
	return b.show(ctx, r, s)
}

func (b *Bot) onRecurringOff(ctx context.Context, r *req, _ Data) error {
	if err := b.core.DisableRecurring(ctx, r.user.ID); err != nil && !errors.Is(err, core.ErrNoConsent) {
		return err
	}
	if err := b.answer(ctx, r, b.t(r, "recurring.off_done", nil)); err != nil {
		return err
	}
	return b.showRecurring(ctx, r)
}

func (b *Bot) onRecurringConfirm(ctx context.Context, r *req, _ Data) error {
	if _, err := b.core.ConfirmConsent(ctx, r.user.ID); err != nil {
		return err
	}
	return b.showRecurring(ctx, r)
}
