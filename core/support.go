package core

import (
	"context"
	"errors"
	"time"
)

// SupportCard это короткая карточка абонента для темы «Поддержка»: кто пишет и что у него с подпиской.
type SupportCard struct {
	User      User
	Tariff    string    // пусто, если подписки нет; у пробного «пробный»
	Trial     bool      // подписка пробная
	ExpiresAt time.Time // нулевое время, если подписки нет
}

// SupportCard собирает карточку абонента для поддержки. Только чтение, права не нужны:
// карточку видят админы в своей группе, абонент её не получает.
func (c *Core) SupportCard(ctx context.Context, userID int64) (SupportCard, error) {
	if err := c.Need(FeatureSupport); err != nil {
		return SupportCard{}, err
	}
	var card SupportCard
	u, err := c.store.User(ctx, userID)
	if err != nil {
		return card, err
	}
	card.User = u
	sub, err := c.store.SubByUser(ctx, userID)
	if errors.Is(err, ErrNotFound) {
		return card, nil
	}
	if err != nil {
		return card, err
	}
	card.Trial, card.ExpiresAt = sub.Trial, sub.ExpiresAt
	if sub.TariffID != 0 {
		err := c.store.Tx(ctx, func(tx Tx) error {
			t, err := tx.Tariff(sub.TariffID)
			card.Tariff = t.Name
			return err
		})
		if err != nil && !errors.Is(err, ErrNotFound) {
			return card, err
		}
	}
	return card, nil
}

// supportKeep это сколько живёт связь «сообщение в группе, абонент»: реплай на старое не уходит.
const supportKeep = 30 * 24 * time.Hour

// LinkSupport запоминает, что сообщение chatMsgID в группе chatID относится к абоненту userID.
func (c *Core) LinkSupport(ctx context.Context, chatID, chatMsgID, userID int64) error {
	if err := c.Need(FeatureSupport); err != nil {
		return err
	}
	return c.tx(ctx, func(tx Tx) error { return tx.AddSupportMsg(chatID, chatMsgID, userID, c.clock.Now()) })
}

// SupportUser отдаёт абонента, которому уходит реплай админа actor на сообщение в группе. Нужно право support.
// Реплай на сообщение абонента без права: ErrForbidden, отказ пишется в журнал и уходит владельцу тревогой.
// Реплай на сообщение без связи (событие, разговор админов) это не ответ абоненту: без права ErrForbidden
// без журнала, с правом ErrNotFound. Связь старше 30 дней: ErrNotFound.
func (c *Core) SupportUser(ctx context.Context, actor Actor, chatID, chatMsgID int64) (int64, error) {
	var uid int64
	var at time.Time
	err := c.store.Tx(ctx, func(tx Tx) error {
		var err error
		uid, at, err = tx.SupportMsg(chatID, chatMsgID)
		return err
	})
	if errors.Is(err, ErrNotFound) && !c.allows(ctx, actor, PermSupport) {
		return 0, ErrForbidden
	}
	if err != nil {
		return 0, err
	}
	if _, err := c.readAs(ctx, actor, PermSupport, "support.reply"); err != nil {
		return 0, err
	}
	if c.clock.Now().Sub(at) > supportKeep {
		return 0, ErrNotFound
	}
	return uid, nil
}

// SupportReplied пишет в журнал ответ поддержки, который реплай админа actor в группе доставил абоненту userID:
// кто, кому и начало текста. Ответ это копия сообщения через Telegram, поэтому запись идёт после доставки.
// Нужно право support. У ответа без слов (фото, голосовое) текста в записи нет.
func (c *Core) SupportReplied(ctx context.Context, actor Actor, userID int64, text string) error {
	return c.asAdmin(ctx, actor, PermSupport, "support.reply", func(Tx, Admin, time.Time) (string, map[string]string, error) {
		var details map[string]string
		if text != "" {
			details = map[string]string{"text": auditText(text)}
		}
		return userTarget(userID), details, nil
	})
}

// CleanSupport удаляет связи поддержки старше 30 дней. Фоновая задача раз в сутки.
func (c *Core) CleanSupport(ctx context.Context) (int, error) {
	return c.store.DeleteSupportBefore(ctx, c.clock.Now().Add(-supportKeep))
}
