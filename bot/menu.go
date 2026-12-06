package bot

import (
	"context"
	"errors"
	"math"
	"strconv"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/tg"
)

// register связывает действия кнопок с обработчиками. Короткие имена экономят 64 байта данных кнопки.
func (b *Bot) register() {
	b.acts["m"] = func(ctx context.Context, r *req, _ Data) error { return b.showMenu(ctx, r) }
	b.acts["tos"] = b.onLegal
	b.acts["help"] = func(ctx context.Context, r *req, _ Data) error { return b.showHelp(ctx, r) }
	b.acts["sub"] = func(ctx context.Context, r *req, _ Data) error { return b.showSub(ctx, r) }
	b.acts["ar"] = b.onAutoRenew
	b.acts["auto"] = func(ctx context.Context, r *req, _ Data) error { return b.showAuto(ctx, r) }
	b.acts["rv"] = b.onRevokeAsk
	b.acts["rvok"] = b.onRevoke
	b.acts["dev"] = func(ctx context.Context, r *req, d Data) error {
		page, _ := d.Int(0)
		return b.showDevicesPage(ctx, r, int(page), "")
	}
	b.acts["devdel"] = b.onDeviceDelete
	b.acts["devrst"] = b.onDeviceReset
	b.acts["devren"] = b.onDeviceRenameAsk
	b.acts["buy"] = func(ctx context.Context, r *req, _ Data) error { return b.showTariffs(ctx, r) }
	b.acts["bt"] = b.onTariff
	b.acts["bp"] = b.onPeriod
	b.acts["bok"] = b.onBuy
	b.acts["bal"] = func(ctx context.Context, r *req, _ Data) error { return b.showBalance(ctx, r) }
	b.acts["ref"] = func(ctx context.Context, r *req, _ Data) error { return b.showRef(ctx, r) }
	b.acts["promo"] = b.onPromoAsk
	b.acts["lang"] = func(ctx context.Context, r *req, _ Data) error { return b.showLangs(ctx, r) }
	b.acts["ln"] = b.onLang
	b.acts["pchk"] = b.onCheckPay
	b.acts["con"] = func(ctx context.Context, r *req, _ Data) error { return b.showConnect(ctx, r) }
	b.acts["tp"] = b.onTopup
	b.acts["tpown"] = b.onOwnAmount
	b.acts["tpg"] = b.onGateway
	b.registerRecurring()
	b.registerPaidTrial()
	b.acts["ss"] = b.onStarsSub
	b.acts["pcan"] = b.onCancelPlanAsk
	b.acts["pcanok"] = b.onCancelPlan
	b.acts["at"] = b.onTrafficPacks
	b.acts["ad"] = b.onDevice
	b.acts["wl"] = b.onWebLogin
	b.acts["lk"] = b.onLink
	b.acts["gf"] = func(ctx context.Context, r *req, _ Data) error { return b.showGiftTariffs(ctx, r) }
	b.acts["gt"] = b.onGiftTariff
	b.acts["gp"] = b.onGiftPeriod
	b.acts["gok"] = b.onGiftBuy
	b.acts["gl"] = func(ctx context.Context, r *req, _ Data) error { return b.showMyGifts(ctx, r) }
	b.acts["gs"] = b.onGiftShow
	b.acts["gr"] = b.onGiftBack
	b.inputs[waitPromo] = b.onPromoInput
	b.inputs[waitAmount] = b.onAmountInput
	b.inputs[waitDevName] = b.onDeviceNameInput
}

// showMenu показывает главное меню.
func (b *Bot) showMenu(ctx context.Context, r *req) error {
	s, err := b.menu(ctx, r)
	if err != nil {
		return err
	}
	return b.show(ctx, r, s)
}

func (b *Bot) menu(ctx context.Context, r *req) (Screen, error) {
	sub, hasSub, err := b.sub(ctx, r)
	if err != nil {
		return Screen{}, err
	}
	rows := b.statusRows(r, sub, hasSub)
	if b.core.Feature(core.FeatureBalance) {
		rows = append(rows, b.row(r, "row.balance", money(r.user.Balance)))
	}
	s := Screen{Blocks: []tg.RichBlock{
		tg.NewHeading(b.tr(r, "menu.title", nil), 2),
		table(rows),
	}}
	s.Blocks = append(s.Blocks, tg.HTMLParagraphs(b.t(r, "bot.menu", map[string]string{"status": b.status(r, sub, hasSub), "balance": money(r.user.Balance)}))...)
	if b.trialOpen(r, hasSub) {
		s.Rows = append(s.Rows, []Button{b.btn(r, "btn.trial", "trial").as(stylePay)})
	}
	s.Rows = append(s.Rows,
		[]Button{b.btn(r, "btn.sub", "sub").as(styleMain), b.btn(r, "btn.connect", "con")},
		[]Button{b.btn(r, "btn.buy", "buy").as(stylePay), b.on(core.FeatureBalance, b.btn(r, "btn.balance", "bal"))},
		[]Button{b.on(core.FeatureReferrals, b.btn(r, "btn.ref", "ref")), b.on(core.FeaturePromo, b.btn(r, "btn.promo", "promo"))},
		[]Button{b.on(core.FeatureSupport, b.btn(r, "btn.support", "help")), b.on(core.FeatureGifts, b.btn(r, "btn.gift", "gf"))},
	)
	if len(b.tx.Langs()) > 1 {
		s.Rows = append(s.Rows, []Button{b.on(core.FeatureLang, b.btn(r, "btn.lang", "lang"))})
	}
	return s, nil
}

// sub берёт подписку абонента. hasSub=false, если её никогда не было.
func (b *Bot) sub(ctx context.Context, r *req) (core.Subscription, bool, error) {
	s, err := b.core.Sub(ctx, r.user.ID)
	if errors.Is(err, core.ErrNotFound) {
		return s, false, nil
	}
	return s, err == nil, err
}

// trialOpen говорит, показывать ли кнопку пробного периода: включён, не брали и подписки не было.
func (b *Bot) trialOpen(r *req, hasSub bool) bool {
	return b.core.TrialOpen(r.user, hasSub)
}

// status пишет строку о подписке: активна, пробная, закончилась или нет.
func (b *Bot) status(r *req, s core.Subscription, hasSub bool) string {
	now := b.now()
	switch {
	case !hasSub:
		return b.t(r, "status.none", nil)
	case s.InGrace(now):
		return b.t(r, "status.grace", map[string]string{"date": date(s.GraceUntil)})
	case s.Status != core.SubActive || !s.ExpiresAt.After(now):
		return b.t(r, "status.expired", map[string]string{"date": date(s.ExpiresAt)})
	case s.Trial:
		return b.t(r, "status.trial", map[string]string{"date": date(s.ExpiresAt), "days": daysLeft(s.ExpiresAt, now)})
	}
	return b.t(r, "status.active", map[string]string{"date": date(s.ExpiresAt), "days": daysLeft(s.ExpiresAt, now)})
}

// btn это кнопка с текстом по ключу и данными действия.
func (b *Bot) btn(r *req, key, data string) Button {
	return Button{Text: b.t(r, key, nil), Data: data, Emoji: buttonEmoji(b.cfg.String("bot.button_emoji"), key)}
}

func date(t time.Time) string { return t.Format("02.01.2006") }

// daysLeft считает оставшиеся дни с округлением вверх: 1 час до конца это «1 дн.», а не «0».
func daysLeft(until, now time.Time) string {
	d := until.Sub(now).Hours() / 24
	return strconv.Itoa(int(math.Max(0, math.Ceil(d))))
}

// showPaySupport это ответ на /paysupport: как написать о платеже и возврате. Команду требует Telegram для приёма Stars.
func (b *Bot) showPaySupport(ctx context.Context, r *req) error {
	return b.show(ctx, r, Screen{Text: b.t(r, "paysupport.text", nil), Rows: [][]Button{b.up(r, "paysupport")}})
}

// showHelp это экран поддержки, его открывают кнопка «Поддержка» и /help. Есть группа поддержки: вопрос пишется
// сюда сообщением. Нет: контакт из настроек с кнопкой, а без контакта, что поддержка не подключена.
func (b *Bot) showHelp(ctx context.Context, r *req) error {
	if err := b.core.Need(core.FeatureSupport); err != nil {
		return err
	}
	on, err := b.supportChatOn(ctx)
	if err != nil {
		return err
	}
	s := Screen{Text: b.t(r, "help.text", nil)}
	if !on {
		s.Text = b.t(r, "support.screen_none", nil)
		if contact, link := b.supportContact(); contact != "" {
			s.Text = b.t(r, "support.screen_contact", map[string]string{"contact": contact})
			if link != "" {
				s.Rows = append(s.Rows, []Button{{Text: b.t(r, "btn.support", nil), URL: link}})
			}
		}
	}
	s.Rows = append(s.Rows, b.up(r, "support"))
	return b.show(ctx, r, s)
}
