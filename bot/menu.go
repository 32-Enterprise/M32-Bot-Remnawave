package bot

import (
	"context"
	"errors"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/32-Enterprise/worker/core"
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
	b.acts["wd"] = b.onWithdraw
	b.acts["wda"] = b.onWithdrawAll
	b.acts["wdok"] = b.onWithdrawSend
	b.acts["wdc"] = b.onWithdrawCancel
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
	b.acts["pg"] = b.onPage
	b.inputs[waitPromo] = b.onPromoInput
	b.inputs[waitAmount] = b.onAmountInput
	b.inputs[waitDevName] = b.onDeviceNameInput
	b.inputs[waitWdAmount] = b.onWithdrawAmount
	b.inputs[waitWdDetails] = b.onWithdrawDetails
	b.wrapMenuActs()
}

// showMenu показывает главное меню, в режиме Mini App экран «Открыть приложение».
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
	if b.appMode(r) {
		return b.appScreen(ctx, r, sub, hasSub)
	}
	return Screen{Photo: "menu", Text: b.startText(r, sub, hasSub), Rows: b.menuRows(r, hasSub)}, nil
}

// startText это текст первого экрана (меню и экран «Открыть» в режиме Mini App): обычной фразой, что с подпиской,
// и строкой баланс, если на нём есть деньги. Без заголовка и таблицы: название сервиса уже на фото и на кнопке.
// Свой текст bot.menu без {status} (так его правили, пока статус стоял таблицей) идёт под строкой о подписке.
func (b *Bot) startText(r *req, sub core.Subscription, hasSub bool) string {
	status := b.statusLines(r, sub, hasSub)
	return withStatus(b.t(r, "bot.menu", map[string]string{"status": status, "balance": money(r.user.Balance)}), status)
}

// appText это текст экрана «Открыть» режима Mini App: приветствие bot.app со строкой о подписке.
func (b *Bot) appText(r *req, sub core.Subscription, hasSub bool) string {
	status := b.statusLines(r, sub, hasSub)
	return withStatus(b.t(r, "bot.app", map[string]string{"app": b.appName(r), "status": status}), status)
}

// statusLines это строка о подписке и, если на балансе есть деньги, строка баланса.
func (b *Bot) statusLines(r *req, sub core.Subscription, hasSub bool) string {
	status := b.status(r, sub, hasSub)
	if b.feature(r, core.FeatureBalance) && r.user.Balance != 0 {
		status += "\n" + b.t(r, "status.balance", map[string]string{"balance": money(r.user.Balance)})
	}
	return status
}

// withStatus ставит строку о подписке над своим текстом владельца, если в нём нет {status}.
func withStatus(text, status string) string {
	if !strings.Contains(text, status) {
		return status + "\n\n" + text
	}
	return text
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

// status пишет строку о подписке: активна, пробная, закончилась или нет. Подписки не было, а пробный открыт:
// строка говорит, сколько дней можно попробовать и за сколько.
func (b *Bot) status(r *req, s core.Subscription, hasSub bool) string {
	now := b.now()
	switch {
	case !hasSub:
		return b.noSubStatus(r)
	case s.InGrace(now):
		return b.t(r, "status.grace", map[string]string{"date": b.day(r, s.GraceUntil)})
	case s.Status != core.SubActive || !s.ExpiresAt.After(now):
		return b.t(r, "status.expired", map[string]string{"date": b.day(r, s.ExpiresAt)})
	case s.Trial:
		return b.t(r, "status.trial", map[string]string{"date": b.day(r, s.ExpiresAt), "days": daysLeft(s.ExpiresAt, now)})
	}
	return b.t(r, "status.active", map[string]string{"date": b.day(r, s.ExpiresAt), "days": daysLeft(s.ExpiresAt, now)})
}

// noSubStatus это строка для того, у кого подписки не было: с пробным, если его можно взять.
func (b *Bot) noSubStatus(r *req) string {
	if !b.trialOpen(r, false) || !b.feature(r, core.FeatureTrial) {
		return b.t(r, "status.none", nil)
	}
	if b.core.FreeTrialOn() {
		return b.t(r, "status.none_trial", map[string]string{"days": strconv.FormatInt(b.cfg.Int("trial.days"), 10)})
	}
	if offer, ok := b.core.PaidTrial(); ok {
		return b.t(r, "status.none_trial_paid", map[string]string{"days": strconv.Itoa(offer.Days), "price": money(offer.Price)})
	}
	return b.t(r, "status.none", nil)
}

// btn это кнопка с текстом по ключу и данными действия.
func (b *Bot) btn(r *req, key, data string) Button {
	return Button{Key: key, Text: b.t(r, key, nil), Data: data}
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
	s := Screen{Photo: "help", Text: b.t(r, "help.text", nil)}
	if !on {
		s.Text = b.t(r, "support.screen_none", nil)
		if contact, link := b.supportContact(); contact != "" {
			s.Text = b.t(r, "support.screen_contact", map[string]string{"contact": contact})
			if link != "" {
				s.Rows = append(s.Rows, []Button{{Key: "btn.support", Text: b.t(r, "btn.support", nil), URL: link}})
			}
		}
	}
	s.Rows = append(s.Rows, b.up(r, "support"))
	return b.show(ctx, r, s)
}
