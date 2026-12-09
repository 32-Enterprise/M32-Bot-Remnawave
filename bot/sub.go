package bot

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/tg"
)

// showSub показывает подписку: тариф, срок, лимиты, ссылку и действия.
func (b *Bot) showSub(ctx context.Context, r *req) error {
	sub, hasSub, err := b.sub(ctx, r)
	if err != nil {
		return err
	}
	if !hasSub {
		s := Screen{Photo: "sub", Text: b.t(r, "sub.none", nil)}
		if b.trialOpen(r, false) {
			s.Rows = append(s.Rows, []Button{b.btn(r, "btn.trial", "trial")})
		}
		s.Rows = append(s.Rows, []Button{b.btn(r, "btn.buy", "buy").as(stylePay)}, b.up(r, "sub"))
		return b.show(ctx, r, s)
	}
	var name, traffic, devices string
	switch {
	case sub.Imported:
		tb, dv := core.Limits(sub, core.Tariff{})
		name, traffic, devices = b.t(r, "sub.imported_name", nil), b.gb(r, tb), b.devicesMax(r, dv)
	case sub.Trial:
		tb, dv := b.core.TrialShown()
		name, traffic, devices = b.t(r, "sub.trial_name", nil), b.gb(r, tb), b.devicesMax(r, dv)
	default:
		t, err := b.core.Tariff(ctx, sub.TariffID)
		if err != nil {
			return err
		}
		tb, dv := core.Limits(sub, t)
		name, traffic, devices = t.Name, b.gb(r, tb), b.devicesMax(r, dv)
	}
	if sub.InGrace(b.now()) { // в мягком доступе трафик свой, устройства как были
		traffic = b.gb(r, max(b.cfg.Int("grace.traffic_gb"), 1)<<30)
	}
	auto := b.t(r, "sub.off", nil)
	if sub.AutoRenew {
		auto = b.t(r, "sub.on", nil)
	}
	rows := append([][]tg.TableCell{b.row(r, "row.tariff", name)}, b.statusRows(r, sub, true)...)
	rows = append(rows, b.row(r, "row.traffic", tg.HTMLToRich(traffic)), b.row(r, "row.devices", tg.HTMLToRich(devices)),
		b.row(r, "row.autorenew", tg.HTMLToRich(auto)))
	s := Screen{Photo: "sub", Blocks: []tg.RichBlock{tg.NewHeading(b.tr(r, "sub.title", nil), 2), table(rows)}}
	s.Blocks = append(s.Blocks, tg.HTMLParagraphs(b.t(r, "sub.show", map[string]string{"tariff": name, "status": b.status(r, sub, true),
		"traffic": traffic, "devices": devices, "autorenew": auto}))...)
	if sub.SubURL == "" {
		s.Blocks = append(s.Blocks, tg.HTMLParagraphs(b.t(r, "sub.pending", nil))...)
		s.Rows = append(s.Rows, []Button{b.btn(r, "btn.refresh", "sub")})
	} else {
		s.Rows = append(s.Rows, []Button{Button{Key: "btn.copy", Text: b.t(r, "btn.copy", nil), Copy: sub.SubURL}.as(styleMain)})
	}
	if sub.NextTariffID != 0 {
		key := "sub.next"
		if sub.NextGift {
			key = "sub.next_gift" // подарок отменить нельзя, кнопки отмены нет
		}
		if t, err := b.core.Tariff(ctx, sub.NextTariffID); err == nil {
			s.Blocks = append(s.Blocks, tg.HTMLParagraphs(b.t(r, key, map[string]string{"tariff": t.Name, "date": b.day(r, sub.ExpiresAt)}))...)
		}
		if !sub.NextGift {
			s.Rows = append(s.Rows, []Button{b.btn(r, "btn.cancel_plan", "pcan")})
		}
	}
	s.Rows = append(s.Rows, []Button{b.btn(r, "btn.connect", "con"), b.btn(r, "btn.extend", "buy").as(stylePay)})
	if offer, err := b.core.Addons(ctx, r.user.ID); err == nil {
		var row []Button
		if len(offer.Traffic) > 0 {
			row = append(row, b.btn(r, "btn.buy_traffic", "at"))
		}
		if offer.DevicePrice > 0 {
			row = append(row, b.btn(r, "btn.buy_device", "ad"))
		}
		if len(row) > 0 {
			s.Rows = append(s.Rows, row)
		}
	}
	if renewable(sub) || b.hasAutopay(ctx, r) {
		s.Rows = append(s.Rows, []Button{b.btn(r, "btn.autorenew", "auto")})
	}
	s.Rows = append(s.Rows, []Button{b.on(core.FeatureDevices, b.btn(r, "btn.devices", "dev")), b.btn(r, "btn.revoke", "rv")}, b.up(r, "sub"))
	return b.show(ctx, r, s)
}

// renewable говорит, что подписку можно продлевать с баланса: пробный и перенесённая из панели не продлеваются.
func renewable(s core.Subscription) bool { return !s.Trial && !s.Imported }

// showAuto это выбор, как подписка продлевается сама: с баланса (переключатель) и автоплатёж с карты или звёздами.
func (b *Bot) showAuto(ctx context.Context, r *req) error {
	sub, hasSub, err := b.sub(ctx, r)
	if err != nil {
		return err
	}
	if !hasSub {
		return b.showSub(ctx, r)
	}
	s := Screen{Text: b.t(r, "auto.screen_autopay", nil)}
	if renewable(sub) {
		state, toggle := b.t(r, "sub.off", nil), b.btn(r, "btn.autorenew_on", "ar:1")
		if sub.AutoRenew {
			state, toggle = b.t(r, "sub.on", nil), b.btn(r, "btn.autorenew_off", "ar:0")
		}
		s.Text = b.t(r, "auto.screen", map[string]string{"state": state})
		s.Rows = append(s.Rows, []Button{toggle})
	}
	if b.hasAutopay(ctx, r) {
		s.Rows = append(s.Rows, []Button{b.btn(r, "btn.autopay", "rec")})
	}
	s.Rows = append(s.Rows, b.up(r, "auto"))
	return b.show(ctx, r, s)
}

func (b *Bot) onAutoRenew(ctx context.Context, r *req, d Data) error {
	on := len(d.Args) == 1 && d.Args[0] == "1"
	if err := b.core.SetAutoRenew(ctx, r.user.ID, on); err != nil {
		return err
	}
	return b.showAuto(ctx, r)
}

func (b *Bot) onRevokeAsk(ctx context.Context, r *req, _ Data) error {
	return b.show(ctx, r, Screen{Text: b.t(r, "revoke.ask", nil),
		Rows: [][]Button{{b.btn(r, "btn.revoke", "rvok").as(styleDanger), b.btn(r, "btn.cancel", "sub")}}})
}

func (b *Bot) onRevoke(ctx context.Context, r *req, _ Data) error {
	if _, err := b.core.RevokeLink(ctx, r.user.ID); err != nil {
		return err
	}
	if err := b.answer(ctx, r, b.t(r, "revoke.done", nil)); err != nil {
		return err
	}
	return b.showSub(ctx, r)
}

// onTrial выдаёт пробный период. Не подписан на канал: кнопка канала и «Проверить».
func (b *Bot) onTrial(ctx context.Context, r *req, _ Data) error {
	sub, err := b.core.Trial(ctx, r.user.ID)
	if errors.Is(err, core.ErrNotSubscribed) {
		return b.show(ctx, r, Screen{Text: b.t(r, "trial.channel", nil), Rows: [][]Button{
			{{Key: "btn.channel", Text: b.t(r, "btn.channel", nil), URL: channelURL(b.cfg.String("trial.channel_url"), b.cfg.String("trial.channel"))}},
			{b.btn(r, "btn.check", "trial")},
			b.up(r, "trial_channel"),
		}})
	}
	if err != nil {
		return err
	}
	r.user.TrialUsed = true
	return b.showConnectAfter(ctx, r, b.t(r, "trial.done", map[string]string{"days": strconv.Itoa(sub.PeriodDays)}))
}

// channelURL делает ссылку на канал: ссылка из настройки, если она есть (нужна для закрытого канала
// с числовым id), иначе из @имени.
func channelURL(link, ch string) string {
	if strings.HasPrefix(link, "https://") {
		return link
	}
	return "https://t.me/" + strings.TrimPrefix(ch, "@")
}

// hasAutopay говорит, что экран автоплатежа нужен: автоплатёж включён в настройках, есть согласие или автоплатёж звёздами.
func (b *Bot) hasAutopay(ctx context.Context, r *req) bool {
	if b.core.RecurringOn() {
		return true
	}
	if _, err := b.core.LiveConsent(ctx, r.user.ID); err == nil {
		return true
	}
	subs, err := b.core.LiveStarSubs(ctx, r.user.ID)
	return err == nil && len(subs) > 0
}
