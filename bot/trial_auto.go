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
	s.Text = b.t(r, "bot.trial_started", map[string]string{
		"app":     b.setting(r, "app.name"),
		"days":    strconv.Itoa(sub.PeriodDays),
		"traffic": b.gb(r, b.cfg.Int("trial.traffic_gb")<<30),
		"devices": strconv.FormatInt(b.cfg.Int("trial.devices"), 10),
		"until":   b.day(r, sub.ExpiresAt),
	})
	return b.show(ctx, r, s)
}
