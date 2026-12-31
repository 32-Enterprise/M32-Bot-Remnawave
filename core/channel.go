package core

import (
	"context"
	"strings"
	"time"
)

// ChannelNeeded это отказ «сначала подпишитесь на канал» со ссылкой на канал: бот, Mini App и кабинет показывают
// её рядом с отказом. errors.Is(err, ErrNotSubscribed) для него истинно.
type ChannelNeeded struct {
	URL string
}

func (e *ChannelNeeded) Error() string { return ErrNotSubscribed.Error() }
func (e *ChannelNeeded) Unwrap() error { return ErrNotSubscribed }

// trialChannel это канал из trial.channel, подписку на который проверяет пробный без оплаты. Пусто: проверки нет.
func (c *Core) trialChannel() string {
	if c.channels == nil {
		return ""
	}
	return c.cfg.String("trial.channel")
}

// channelURL это ссылка на канал пробного: из trial.channel_url, если она есть (нужна для закрытого канала
// с числовым id), иначе по @имени.
func (c *Core) channelURL() string {
	if link := c.cfg.String("trial.channel_url"); strings.HasPrefix(link, "https://") {
		return link
	}
	return "https://t.me/" + strings.TrimPrefix(c.cfg.String("trial.channel"), "@")
}

// checkChannel пускает к пробному периоду только подписчиков канала из trial.channel, остальным отказ со ссылкой
// на канал. Если Telegram не ответил или бот не админ канала, абонент проходит, а админ раз в час получает
// событие в тему «Ошибки»: кривая настройка не должна останавливать продажи.
func (c *Core) checkChannel(ctx context.Context, userID int64) error {
	channel := c.trialChannel()
	if channel == "" {
		return nil
	}
	u, err := c.store.User(ctx, userID)
	if err != nil || u.TrialUsed {
		return err // кто уже брал пробный, услышит об этом, а не о канале
	}
	if u.TgID == 0 {
		return ErrTrialOff // подписку на канал Telegram проверяет по Telegram ID, а его у абонента нет (mailTrialClosed)
	}
	ok, checkErr := c.channels.IsMember(ctx, channel, u.TgID)
	if checkErr == nil {
		if !ok {
			return &ChannelNeeded{URL: c.channelURL()}
		}
		return nil
	}
	c.log.Warn("не проверить подписку на канал", "channel", channel, "err", checkErr)
	now := c.clock.Now()
	_ = c.tx(ctx, func(tx Tx) error {
		first, err := tx.AddNotice(0, "channel_check", now.Truncate(time.Hour).Format(time.RFC3339), now)
		if err != nil || !first {
			return err
		}
		return enqueueAdmin(tx, AdminTask{Topic: TopicErrors, Key: "admin.channel_check",
			Vars: map[string]string{"channel": channel, "error": c.shortErr(checkErr)}}, now)
	})
	return nil
}
