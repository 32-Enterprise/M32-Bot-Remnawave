package core

import (
	"context"
	"time"
)

// unlinkWindow это сколько после привязки Telegram её можно отменить из кабинета: если привязали не вы
// (нажали «Да» на чужой ссылке), в кабинете это видно и ошибка исправляется.
const unlinkWindow = 10 * time.Minute

// trialTgMark это общая отметка (ref: Telegram ID): Telegram отвязали от аккаунта, который уже брал пробный.
// Пробный остаётся у аккаунта, а Telegram помнит его, как при вливании: иначе один Telegram брал бы пробный
// снова, привязываясь к новой почте или заводя новый аккаунт в боте.
const trialTgMark = "trial_tg"

// keepTgTrial отмечает пробный использованным у аккаунта userID, если Telegram tgID уже был у аккаунта с пробным.
func keepTgTrial(tx Tx, userID, tgID int64) (bool, error) {
	used, err := tx.HasNotice(0, trialTgMark, itoa(tgID))
	if err != nil || !used {
		return false, err
	}
	return true, tx.SetTrialUsed(userID)
}

// TgUnlinkUntil говорит, до какого времени можно отменить привязку Telegram. Нулевое время: отменять нечего или поздно.
func (c *Core) TgUnlinkUntil(ctx context.Context, u User) time.Time {
	if u.TgID == 0 || u.Email == "" {
		return time.Time{}
	}
	var until time.Time
	_ = c.store.Tx(ctx, func(tx Tx) error {
		l, err := tx.LastAccountLink(u.ID, LinkKindTelegram)
		if err == nil && c.clock.Now().Before(l.At.Add(unlinkWindow)) {
			until = l.At.Add(unlinkWindow)
		}
		return nil
	})
	return until
}

// UnlinkTelegram отменяет привязку Telegram в течение десяти минут после неё. Аккаунт остаётся с почтой: без почты
// отвязывать нельзя, абонент остался бы без входа. Об отмене узнают и в Telegram, и на почту. Пробный, если его
// брали, остаётся за аккаунтом, а Telegram получает отметку trialTgMark. Доступ, который дал этот Telegram (Mini App
// и вход в браузере через бота), закрывается вместе с привязкой; сессии входа по почте остаются.
func (c *Core) UnlinkTelegram(ctx context.Context, userID int64) error {
	return c.tx(ctx, func(tx Tx) error {
		now := c.clock.Now()
		u, err := activeUser(tx, userID)
		if err != nil {
			return err
		}
		l, lerr := tx.LastAccountLink(userID, LinkKindTelegram)
		if u.TgID == 0 || u.Email == "" || lerr != nil || !now.Before(l.At.Add(unlinkWindow)) {
			return ErrUnlinkLate
		}
		// Уведомление в Telegram ставится до отвязки: после неё писать уже некуда.
		if err := notifyAll(tx, userID, "notify.unlink_tg", nil, now); err != nil {
			return err
		}
		if u.TrialUsed {
			if _, err := tx.AddNotice(0, trialTgMark, itoa(u.TgID), now); err != nil {
				return err
			}
		}
		if err := tx.CloseTgSessions(userID, u.TgID, now); err != nil {
			return err
		}
		if err := tx.ClearUserTg(userID); err != nil {
			return err
		}
		if s, err := tx.SubByUser(userID); err == nil {
			return enqueueSync(tx, s.ID, now)
		} else if err != ErrNotFound {
			return err
		}
		return nil
	})
}
