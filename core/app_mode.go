package core

import (
	"context"
	"strconv"
	"time"
)

// SetAppMode переводит бота в режим Mini App или обратно одной правкой. Только владелец. Включение пишет раздел
// Mini App, кнопку меню и режим app вместе, выключение возвращает только режим text: кнопка меню остаётся как была.
// Проверки те же, что у правки bot.mode (адрес сервиса на https), по тому, какими настройки станут вместе, и до
// записи: при отказе ничего не меняется. В журнал одна запись app.mode.
func (c *Core) SetAppMode(ctx context.Context, actor Actor, on bool) error {
	cfg, err := c.configAdmin()
	if err != nil {
		return err
	}
	if _, err := c.readAs(ctx, actor, PermOwner, "app.mode"); err != nil {
		return err
	}
	values := map[string]string{"bot.mode": "text"}
	if on {
		values = map[string]string{FeatureSetting(FeatureApp): "true", "app.miniapp": "true", "bot.mode": BotModeApp}
	}
	items, err := c.checkSettings(cfg, values)
	if err != nil {
		return err
	}
	return c.ownerAction(ctx, actor, "app.mode", func(tx Tx, now time.Time, res *ownerResult) error {
		for _, p := range items {
			if err := c.applySetting(tx, cfg, p, now, res); err != nil {
				return err
			}
		}
		res.Target, res.Details = "bot.mode", map[string]string{"on": strconv.FormatBool(on)}
		return nil
	})
}
