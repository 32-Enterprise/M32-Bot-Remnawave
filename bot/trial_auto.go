package bot

import (
	"context"
	"strconv"

	"github.com/32-Enterprise/worker/core"
)

// startMenu это первый экран по /start. С trial.auto новый абонент сразу получает пробный: в режиме Mini App
// экран «Открыть» говорит, что пробный включён, на сколько и до какого числа, в текстовом бот показывает
// подключение, как после кнопки пробного.
func (b *Bot) startMenu(ctx context.Context, r *req) error {
	// Подписка со своего сайта владельца переезжает раньше пробного: человек сразу видит свою подписку.
	moved, ok, err := b.core.ExtPullUser(ctx, r.user)
	if err != nil {
		return err
	}
	if ok {
		return b.showMoved(ctx, r, moved)
	}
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
	traffic, devices := b.core.TrialShown()
	s.Text = b.t(r, "bot.trial_started", map[string]string{
		"app":     b.setting(r, "app.name"),
		"days":    strconv.Itoa(sub.PeriodDays),
		"traffic": b.gb(r, traffic),
		"devices": strconv.Itoa(devices),
		"until":   b.day(r, sub.ExpiresAt),
	})
	return b.show(ctx, r, s)
}

// showMoved это первый экран, когда при /start подписка переехала со своего сайта: в режиме Mini App экран
// «Открыть» говорит, что подписка здесь, до какого числа и сколько дней подарено, в текстовом бот показывает
// подключение.
func (b *Bot) showMoved(ctx context.Context, r *req, m core.ExtMoved) error {
	r.user.TrialUsed = true
	sub := m.Sub
	vars := map[string]string{"app": b.setting(r, "app.name"), "until": b.day(r, sub.ExpiresAt)}
	key := "bot.ext_moved"
	if m.Gift > 0 {
		key, vars["days"] = "bot.ext_moved_gift", strconv.Itoa(m.Gift)
	}
	text := b.t(r, key, vars)
	if !b.appMode(r) {
		return b.showConnectAfter(ctx, r, text)
	}
	s, err := b.appScreen(ctx, r, sub, true)
	if err != nil {
		return err
	}
	s.Text = text
	return b.show(ctx, r, s)
}
