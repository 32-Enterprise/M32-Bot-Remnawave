package bot

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/32-Enterprise/worker/core"
)

func (b *Bot) registerRecurring() {
	b.acts["tpc"] = b.onConsentAsk
	b.acts["tpa"] = b.onGatewaySaving
	b.acts["rec"] = func(ctx context.Context, r *req, _ Data) error { return b.showRecurring(ctx, r) }
	b.acts["recoff"] = b.onRecurringOff
	b.acts["rcf"] = b.onRecurringConfirm
}

// autopayRows добавляет к кассам варианты «с автоплатежом»: нужен запомненный выбор тарифа, по которому подключается автоплатёж.
// Кассы для выбора отдаёт ядро: касса-подписка с пределами срока и суммы видна не на каждый выбор.
func (b *Bot) autopayRows(ctx context.Context, r *req, s *Screen, amount int64) {
	if !b.core.RecurringOn() {
		return
	}
	if _, ok := b.core.PendingChoice(ctx, r.user.ID); !ok {
		return
	}
	for _, g := range b.core.AutopayGateways(ctx, r.user.ID) {
		s.Rows = append(s.Rows, []Button{{Key: "btn.gw_autopay", Text: b.t(r, "btn.gw_autopay", map[string]string{"title": g.Title}), Data: data("tpc", g.Name, amount)}})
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
	terms, price, err := b.core.ConsentTerms(ctx, r.user.ID, pb.TariffID, pb.Days)
	if err != nil {
		return err
	}
	// Кнопка несёт сумму списания из показанных условий: изменилась цена, согласие не оформится вслепую.
	return b.show(ctx, r, Screen{Text: b.t(r, "recurring.consent_ask", map[string]string{"terms": terms}), Rows: [][]Button{
		{b.btn(r, "btn.agree_pay", data("tpa", d.Args[0], amount, price))}, b.up(r, "consent", amount)}})
}

// onGatewaySaving создаёт платёж с сохранением способа оплаты. Согласие даёт нажатие кнопки после показа условий.
func (b *Bot) onGatewaySaving(ctx context.Context, r *req, d Data) error {
	amount, ok := d.Int(1)
	shown, ok2 := d.Int(2)
	if len(d.Args) != 3 || !ok || !ok2 {
		return core.ErrInvalid
	}
	pb, ok := b.core.PendingChoice(ctx, r.user.ID)
	if !ok {
		return core.ErrNotFound
	}
	if !b.once(r, d) {
		return b.answer(ctx, r, b.t(r, "bot.busy", nil))
	}
	p, inv, err := b.core.CreateSavingPayment(ctx, r.user.ID, d.Args[0], amount, "",
		core.ConsentRequest{TariffID: pb.TariffID, Days: pb.Days, Agree: true, Amount: shown, Trial: pb.Trial})
	if errors.Is(err, core.ErrConsentChanged) {
		b.forget(pressKey(r.from.ID, r.msgID, d))
		return b.onConsentAsk(ctx, r, Data{Act: "tpc", Args: d.Args[:2]}) // условия изменились: показываем заново
	}
	if err != nil {
		b.forget(pressKey(r.from.ID, r.msgID, d))
	}
	var le *core.LimitError
	if errors.As(err, &le) {
		return b.say(ctx, r.chatID, b.limits(r, le))
	}
	if err != nil {
		return err
	}
	vars := map[string]string{"amount": money(amount)}
	s := Screen{Text: b.t(r, "topup.link", vars)}
	if inv.URL != "" {
		s.Rows = append(s.Rows, []Button{{Key: "btn.pay", Text: b.t(r, "btn.pay", vars), URL: inv.URL}})
	}
	s.Rows = append(s.Rows, []Button{b.btn(r, "btn.check_pay", data("pchk", p.ID))}, b.up(r, "invoice"))
	return b.show(ctx, r, s)
}

// showRecurring показывает автоплатёж: состояние, автоплатежи звёздами, отключение и подтверждение новых условий.
func (b *Bot) showRecurring(ctx context.Context, r *req) error {
	stars, err := b.starSubsText(ctx, r)
	if err != nil {
		return err
	}
	cs, err := b.core.LiveConsent(ctx, r.user.ID)
	if errors.Is(err, core.ErrNoConsent) {
		if stars == "" {
			return b.show(ctx, r, Screen{Text: b.t(r, "recurring.screen_none", nil),
				Rows: [][]Button{{b.btn(r, "btn.choose_tariff", "buy")}, b.up(r, "recurring")}})
		}
		return b.show(ctx, r, Screen{Text: stars, Rows: [][]Button{{b.btn(r, "btn.autopay_off", "recoff")}, b.up(r, "recurring")}})
	}
	if err != nil {
		return err
	}
	vars := map[string]string{"tariff": b.tariffName(ctx, cs.TariffID), "amount": money(cs.Amount), "days": strconv.Itoa(cs.Days)}
	key := "recurring.screen_on"
	var confirm []Button
	if cs.Status == core.ConsentPaused {
		key = "recurring.screen_paused_" + cs.Why
		if cs.Why == core.PausePrice || cs.Why == core.PauseTariff {
			// Показываем новые условия, кнопка несёт именно их.
			if pr, err := b.core.ConsentProposal(ctx, r.user.ID); err == nil {
				vars["tariff"], vars["amount"], vars["days"] = pr.Tariff, money(pr.Amount), strconv.Itoa(pr.Days)
				confirm = []Button{b.btn(r, "btn.autopay_confirm", data("rcf", pr.TariffID, pr.Amount))}
			}
		}
	}
	s := Screen{Text: b.t(r, key, vars)}
	if stars != "" {
		s.Text += "\n\n" + stars
	}
	if confirm != nil {
		s.Rows = append(s.Rows, confirm)
	}
	s.Rows = append(s.Rows, []Button{b.btn(r, "btn.autopay_off", "recoff")}, b.up(r, "recurring"))
	return b.show(ctx, r, s)
}

// starSubsText описывает идущие автоплатежи звёздами абонента, по строке на тариф. Нет их: пустая строка.
func (b *Bot) starSubsText(ctx context.Context, r *req) (string, error) {
	subs, err := b.core.LiveStarSubs(ctx, r.user.ID)
	if err != nil {
		return "", err
	}
	lines := make([]string, 0, len(subs))
	for _, s := range subs {
		lines = append(lines, b.t(r, "recurring.screen_stars", map[string]string{"tariff": b.tariffName(ctx, s.TariffID)}))
	}
	return strings.Join(lines, "\n"), nil
}

// tariffName отдаёт название тарифа, удалённый тариф без названия.
func (b *Bot) tariffName(ctx context.Context, id int64) string {
	if t, err := b.core.Tariff(ctx, id); err == nil {
		return t.Name
	}
	return ""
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

func (b *Bot) onRecurringConfirm(ctx context.Context, r *req, d Data) error {
	tariff, ok := d.Int(0)
	amount, ok2 := d.Int(1)
	if !ok || !ok2 {
		return core.ErrInvalid
	}
	if _, err := b.core.ConfirmConsent(ctx, r.user.ID, tariff, amount); errors.Is(err, core.ErrConsentChanged) {
		_ = b.answer(ctx, r, b.t(r, "err.consent_changed", nil))
		return b.showRecurring(ctx, r) // условия изменились: экран с новыми
	} else if err != nil {
		return err
	}
	return b.showRecurring(ctx, r)
}
