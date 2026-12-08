package core

import (
	"context"
	"errors"
)

// AutoTrial включает пробный период при первом входе в бота, если владелец включил trial.auto: человек заходит
// в бота и в Mini App уже с пробным. Пробный, который выдать нельзя (уже брал, подписка есть, канал, предел в час,
// условия не приняты), не ошибка: started ложно, и бот показывает обычный первый экран. Ошибка базы возвращается.
func (c *Core) AutoTrial(ctx context.Context, u User) (sub Subscription, started bool, err error) {
	if !c.cfg.Bool("trial.auto") || u.TrialUsed {
		return Subscription{}, false, nil
	}
	sub, err = c.Trial(ctx, u.ID)
	var human *Error
	if errors.As(err, &human) {
		return Subscription{}, false, nil
	}
	return sub, err == nil, err
}
