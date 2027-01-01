package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

// resetGiveUp это после скольких неудачных попыток задача перестаёт ждать сброса счётчика трафика: подписка
// всё равно приводится к состоянию, а админы узнают о сбое, когда синхронизация прошла.
const resetGiveUp = 5

func runPanelSync(ctx context.Context, c *Core, payload []byte, attempts int) error {
	var t PanelSyncTask
	if err := json.Unmarshal(payload, &t); err != nil {
		return err
	}
	gaveUp := false
	if t.ResetTraffic {
		var err error
		if gaveUp, err = c.resetTraffic(ctx, t, attempts); err != nil {
			return err
		}
	}
	if err := c.syncSub(ctx, t.SubID); err != nil || !gaveUp {
		return err
	}
	return c.resetFailed(ctx, t)
}

// resetTraffic обнуляет счётчик трафика до синхронизации, если подписка всё ещё в том положении, ради которого
// сброс ставили: тот же мягкий доступ идёт (вход), он тот же закончился продлением (выход) или подписка уже
// не пробная и не в мягком доступе (переход с пробного на тариф). Иначе ничего не делает. После resetGiveUp
// неудач перестаёт ждать сброса и отвечает gaveUp: синхронизация идёт без него.
func (c *Core) resetTraffic(ctx context.Context, t PanelSyncTask, attempts int) (gaveUp bool, err error) {
	want, sub, err := c.loadWant(ctx, t.SubID)
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	same := sub.GraceUntil.Unix() == t.Grace
	switch {
	case t.Trial:
		same = !sub.Trial && sub.GraceUntil.IsZero()
	case t.Leave:
		same = sub.GraceUntil.IsZero() && sub.GraceEndedAt.Unix() == t.Grace
	}
	if !same || sub.PanelUUID == "" {
		return false, nil // положение изменилось или абонента в панели ещё нет: сбрасывать нечего
	}
	err = c.panel.ResetTraffic(ctx, want)
	if err == nil || errors.Is(err, ErrNotFound) {
		return false, nil
	}
	if attempts < resetGiveUp {
		return false, err
	}
	c.log.Warn("счётчик трафика не сброшен", "sub", sub.ID, "err", c.shortErr(err))
	return true, nil
}

// resetFailed сообщает админам, что подписка синхронизирована, а счётчик трафика так и не обнулён. Тревога одна на
// подписку и её вход в мягкий доступ или выход из него: повтор задачи админов не заваливает.
func (c *Core) resetFailed(ctx context.Context, t PanelSyncTask) error {
	return c.tx(ctx, func(tx Tx) error {
		sub, err := tx.Sub(t.SubID)
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		now := c.clock.Now()
		first, err := tx.AddNotice(sub.UserID, "traffic_reset_failed", fmt.Sprintf("%d:%d:%t", sub.ID, t.Grace, t.Leave), now)
		if err != nil || !first {
			return err
		}
		return enqueueAdmin(tx, AdminTask{Topic: TopicErrors, Key: "admin.traffic_reset_failed",
			Vars: map[string]string{"user_id": itoa(sub.UserID)}}, now)
	})
}
