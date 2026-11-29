package core

import "context"

// SetNotifyMail включает и выключает уведомления на почту для абонента с Telegram. Нужна подтверждённая почта.
// Абонент без Telegram получает письма всегда: другого канала у него нет.
func (c *Core) SetNotifyMail(ctx context.Context, userID int64, on bool) error {
	return c.tx(ctx, func(tx Tx) error {
		u, err := activeUser(tx, userID)
		if err != nil {
			return err
		}
		if on && u.Email == "" {
			return ErrInvalid
		}
		return tx.SetNotifyMail(userID, on)
	})
}

// SetMailSubscription возвращает абоненту напоминания и новости на почту (on) или отписывает от них (off).
// Служебные письма идут в любом случае.
func (c *Core) SetMailSubscription(ctx context.Context, userID int64, on bool) error {
	return c.tx(ctx, func(tx Tx) error {
		if _, err := tx.User(userID); err != nil {
			return err
		}
		return tx.SetMailOff(userID, !on)
	})
}
