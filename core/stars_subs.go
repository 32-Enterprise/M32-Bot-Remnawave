package core

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

// StarSub это автоплатёж звёздами абонента на тариф: Telegram сам списывает звёзды раз в 30 дней.
type StarSub struct {
	UserID   int64
	TariffID int64
	// ChargeID это номер первого списания подписки: по нему Telegram её отменяет.
	ChargeID   string
	CreatedAt  time.Time
	CanceledAt time.Time // нулевое: подписка идёт
}

// StarSubCanceler отменяет автоплатёж звёздами в Telegram (editUserStarSubscription). Реализует бот.
type StarSubCanceler interface {
	CancelStarSub(ctx context.Context, userTgID int64, chargeID string) error
}

// StarSubTx это автоплатежи звёздами внутри транзакции.
type StarSubTx interface {
	// StarSub отдаёт автоплатёж звёздами абонента на тариф. Нет: ErrNotFound.
	StarSub(userID, tariffID int64) (StarSub, error)
	// SaveStarSub записывает автоплатёж звёздами: новая пара (абонент, тариф) добавляется, прежняя заменяется.
	SaveStarSub(s StarSub) error
	// LiveStarSubs отдаёт неотменённые автоплатежи звёздами абонента.
	LiveStarSubs(userID int64) ([]StarSub, error)
}

// KindStarsCancel отменяет автоплатёж звёздами в Telegram.
const KindStarsCancel = "stars.cancel"

type starCancelTask struct {
	UserID   int64  `json:"user_id"`
	TgID     int64  `json:"tg_id"`
	ChargeID string `json:"charge_id"`
}

// errNoStarSubs значит, что отменять автоплатёж звёздами некому: бот не подключён.
var errNoStarSubs = errors.New("отмена автоплатежа звёздами не подключена")

// noteStarSub запоминает автоплатёж звёздами по списанию. Первое списание новой подписки даёт её номер. Подписка уже
// известна: очередное списание ничего не меняет, а отменённую не оживляет, пока абонент не оформит её заново.
func noteStarSub(tx Tx, userID, tariffID int64, chargeID string, first bool, now time.Time) error {
	_, err := tx.StarSub(userID, tariffID)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return err
	}
	if err == nil && !first {
		return nil
	}
	return tx.SaveStarSub(StarSub{UserID: userID, TariffID: tariffID, ChargeID: chargeID, CreatedAt: now})
}

// cancelStarSubsTx отмечает отменёнными автоплатежи звёздами абонента (tariffID 0: все) и ставит их отмену в Telegram
// в очередь. Отдаёт, сколько отменено.
func cancelStarSubsTx(tx Tx, userID, tariffID int64, now time.Time) (int, error) {
	subs, err := tx.LiveStarSubs(userID)
	if err != nil || len(subs) == 0 {
		return 0, err
	}
	u, err := tx.User(userID)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, s := range subs {
		if tariffID != 0 && s.TariffID != tariffID {
			continue
		}
		s.CanceledAt = now
		if err := tx.SaveStarSub(s); err != nil {
			return n, err
		}
		n++
		if u.TgID == 0 {
			continue // звёзды платят из Telegram: без него отменять в Telegram нечего
		}
		body, err := json.Marshal(starCancelTask{UserID: userID, TgID: u.TgID, ChargeID: s.ChargeID})
		if err != nil {
			return n, err
		}
		if _, err := tx.Enqueue(KindStarsCancel, body, now); err != nil {
			return n, err
		}
	}
	return n, nil
}

// runStarCancel отменяет автоплатёж звёздами в Telegram. Ошибка: задача повторится по расписанию очереди.
func (c *Core) runStarCancel(ctx context.Context, payload []byte) error {
	var t starCancelTask
	if err := json.Unmarshal(payload, &t); err != nil {
		return err
	}
	if c.starSubs == nil {
		return errNoStarSubs
	}
	return c.starSubs.CancelStarSub(ctx, t.TgID, t.ChargeID)
}

// LiveStarSubs отдаёт идущие автоплатежи звёздами абонента: экран автоплатежа показывает их рядом с согласием
// на карту, кнопка отключения отменяет их через DisableRecurring.
func (c *Core) LiveStarSubs(ctx context.Context, userID int64) ([]StarSub, error) {
	var out []StarSub
	err := c.store.Tx(ctx, func(tx Tx) error {
		var err error
		out, err = tx.LiveStarSubs(userID)
		return err
	})
	return out, err
}
