package bot

import (
	"context"
	"strconv"
)

// startMenu это первый экран по /start. С trial.auto новый абонент сразу получает пробный: в режиме Mini App
// экран «Открыть» говорит, что пробный включён, на сколько и до какого числа, в текстовом бот показывает
// подключение, как после кнопки пробного.
func (b *Bot) startMenu(ctx context.Context, r *req) error {
	sub, started, err := b.core.AutoTrial(ctx, r.user)
	if err != nil {
		return err
	}
	if !started {
		return b.showMenu(ctx, r)
	}
	r.user.TrialUsed = true
	if !b.appMode(r) {
		return b.showConnectAfter(ctx, r, b.t(r, "trial.done", map[string]string{"days": strconv.Itoa(sub.PeriodDays)}))
	}
	s, err := b.appScreen(ctx, r, sub, true)
	if err != nil {
		return err
	}
	traffic, devices := b.trialLimits(r)
	s.Text = b.t(r, "bot.trial_started", map[string]string{
		"app":     b.appName(r),
		"days":    strconv.Itoa(sub.PeriodDays),
		"traffic": traffic,
		"devices": devices,
		"until":   b.day(r, sub.ExpiresAt),
	})
	return b.show(ctx, r, s)
}

// trialLimits пишет лимиты пробного для приветствия так, как их видит абонент (core.TrialShown): «10 ГБ трафика»
// или «без лимита трафика», «2 устройства» или «без лимита устройств».
func (b *Bot) trialLimits(r *req) (traffic, devices string) {
	tb, dv := b.core.TrialShown()
	traffic = b.t(r, "bot.trial_traffic_any", nil)
	if tb > 0 {
		traffic = b.t(r, "bot.trial_traffic_gb", map[string]string{"gb": strconv.FormatInt(tb>>30, 10)})
	}
	devices = b.t(r, "bot.trial_devices_any", nil)
	if dv > 0 {
		devices = b.t(r, "bot.trial_devices_n", map[string]string{"n": strconv.Itoa(dv)})
	}
	return traffic, devices
}
