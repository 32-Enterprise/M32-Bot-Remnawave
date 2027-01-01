package core

import (
	"context"
	"errors"
	"time"
)

// unlinkWindow это сколько после привязки Telegram её можно отменить из кабинета: если привязали не вы
// (нажали «Да» на чужой ссылке), в кабинете это видно и ошибка исправляется.
const unlinkWindow = 10 * time.Minute

// trialTgMark это общая отметка (ref: Telegram ID): Telegram отвязали от аккаунта, который уже брал пробный.
// Пробный остаётся у аккаунта, а Telegram помнит его, как при вливании: пробный один на Telegram за всё время.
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
		return time.Time{} // без второго входа отменять нечего: транзакция не нужна
	}
	var until time.Time
	_ = c.store.Tx(ctx, func(tx Tx) error {
		until, _ = tgUnlinkUntil(tx, u, c.clock.Now())
		return nil
	})
	return until
}

// tgUnlinkUntil это срок отмены привязки Telegram. Отменить можно только Telegram, который привязали к этому
// аккаунту в последние десять минут: последняя запись журнала связываний аккаунта это эта привязка. Записи влитого
// аккаунта стоят до записи о вливании и отмену не открывают. Нулевое время: отменять нечего или поздно.
func tgUnlinkUntil(tx Tx, u User, now time.Time) (time.Time, error) {
	if u.TgID == 0 || u.Email == "" {
		return time.Time{}, nil
	}
	l, err := tx.LastAccountLink(u.ID)
	if errors.Is(err, ErrNotFound) {
		return time.Time{}, nil
	}
	if err != nil {
		return time.Time{}, err
	}
	if l.Kind != LinkKindTelegram || !now.Before(l.At.Add(unlinkWindow)) {
		return time.Time{}, nil
	}
	return l.At.Add(unlinkWindow), nil
}

// UnlinkTelegram отменяет привязку Telegram в течение десяти минут после неё. Аккаунт остаётся с почтой: без почты
// отвязывать нельзя, абонент остался бы без входа. Об отмене узнают и в Telegram, и на почту. Пробный, если его
// брали, остаётся за аккаунтом, а Telegram получает отметку trialTgMark. Доступ, который дал этот Telegram (Mini App
// и вход в браузере через бота), закрывается вместе с привязкой; сессии входа по почте остаются. Подписка остаётся
// со своим пользователем панели и ссылкой, а новый аккаунт этого Telegram заводит в панели своего (freePanelName).
func (c *Core) UnlinkTelegram(ctx context.Context, userID int64) error {
	return c.tx(ctx, func(tx Tx) error {
		now := c.clock.Now()
		u, err := activeUser(tx, userID)
		if err != nil {
			return err
		}
		if until, err := tgUnlinkUntil(tx, u, now); err != nil || until.IsZero() {
			if err == nil {
				err = ErrUnlinkLate
			}
			return err
		}
		// Уведомление ставится до отвязки: оно запоминает этот Telegram, и бот напишет туда и после неё.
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
		s, err := tx.SubByUser(userID)
		if err != nil && !errors.Is(err, ErrNotFound) {
			return err
		}
		has := err == nil
		if has && s.Own.Username == "" {
			// Пользователь в панели мог быть заведён под именем этого Telegram: подписка запоминает имя и остаётся с ним.
			who := panelWho(s, u)
			if err := freePanelName(tx, &who, s, u); err != nil {
				return err
			}
			s.Own.Username = who.Username
			if _, err := tx.SaveSub(s); err != nil {
				return err
			}
		}
		if err := tx.ClearUserTg(userID); err != nil || !has {
			return err
		}
		return enqueueSync(tx, s.ID, now)
	})
}
