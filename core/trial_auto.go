package core

import (
	"context"
	"errors"
)

// AutoTrial включает пробный период при первом входе в бота, если владелец включил trial.auto: человек заходит
// в бота и в Mini App уже с пробным. Пробный, который выдать нельзя (уже брал, подписка есть, канал, предел в час,
// условия не приняты), не ошибка: started ложно, и бот показывает обычный первый экран. Ошибка базы возвращается.
// Кому пробный не предлагается (TrialOpen: уже брал, подписка есть), до Trial не доходит: /start платящих
// не спрашивает Telegram о подписке на канал.
func (c *Core) AutoTrial(ctx context.Context, u User) (sub Subscription, started bool, err error) {
	if !c.cfg.Bool("trial.auto") || !c.FreeTrialOn() {
		return Subscription{}, false, nil
	}
	_, err = c.store.SubByUser(ctx, u.ID)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return Subscription{}, false, err
	}
	if !c.TrialOpen(u, err == nil) {
		return Subscription{}, false, nil
	}
	sub, err = c.Trial(ctx, u.ID)
	var human *Error
	if errors.As(err, &human) {
		return Subscription{}, false, nil
	}
	return sub, err == nil, err
}
