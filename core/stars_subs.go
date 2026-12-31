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
// Первое списание второй подписки на тариф, пока идёт первая, номер первой не затирает (на абонента и тариф хранится
// один номер): twice, вторую отменяет ChargeRecurring.
func noteStarSub(tx Tx, userID, tariffID int64, chargeID string, first bool, now time.Time) (twice bool, err error) {
	s, err := tx.StarSub(userID, tariffID)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return false, err
	}
	if err == nil && (!first || s.ChargeID == chargeID) {
		return false, nil
	}
	if err == nil && s.CanceledAt.IsZero() {
		return true, nil
	}
	return false, tx.SaveStarSub(StarSub{UserID: userID, TariffID: tariffID, ChargeID: chargeID, CreatedAt: now})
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
		if err := enqueueStarCancel(tx, u, s.ChargeID, now); err != nil {
			return n, err
		}
	}
	return n, nil
}

// enqueueStarCancel ставит в очередь отмену в Telegram автоплатежа звёздами с первым списанием chargeID.
func enqueueStarCancel(tx Tx, u User, chargeID string, now time.Time) error {
	if u.TgID == 0 {
		return nil // звёзды платят из Telegram: без него отменять в Telegram нечего
	}
	body, err := json.Marshal(starCancelTask{UserID: u.ID, TgID: u.TgID, ChargeID: chargeID})
	if err != nil {
		return err
	}
	_, err = tx.Enqueue(KindStarsCancel, body, now)
	return err
}

// dropSecondStarSub отменяет в Telegram вторую подписку на тариф, оформленную, пока идёт первая: её первое списание
// остаётся деньгами на балансе, абонент получает сообщение. Номер первой остаётся, её отменяют отключение, бан
// и смена тарифа.
func dropSecondStarSub(tx Tx, userID int64, chargeID string, amount int64, now time.Time) error {
	u, err := tx.User(userID)
	if err != nil {
		return err
	}
	if err := enqueueStarCancel(tx, u, chargeID, now); err != nil {
		return err
	}
	return enqueueNotify(tx, NotifyTask{UserID: userID, Key: "notify.stars_sub_twice",
		Vars: map[string]string{"amount": itoa(amount)}}, now)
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
