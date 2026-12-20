package core

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"
)

// KindConnectCheck проверяет, подключился ли абонент после того, как впервые появился в панели. Не подключился:
// одно напоминание с предложением помочь.
const KindConnectCheck = "connect.check"

// ConnectCheckTask это задача проверки подключения: в ней только id подписки, остальное берётся в момент выполнения.
type ConnectCheckTask struct {
	SubID int64 `json:"sub_id"`
}

// connectMinutes это через сколько минут после выдачи подписки проверять подключение. 0 выключает напоминание.
func (c *Core) connectMinutes() int64 { return c.cfg.Int("notify.connect_minutes") }

// enqueueConnectCheck откладывает проверку подключения на notify.connect_minutes. Ставится в той же транзакции,
// что и первая запись абонента из панели, поэтому одна на подписку.
func (c *Core) enqueueConnectCheck(tx Tx, subID int64, now time.Time) error {
	minutes := c.connectMinutes()
	if minutes <= 0 {
		return nil
	}
	body, err := json.Marshal(ConnectCheckTask{SubID: subID})
	if err != nil {
		return err
	}
	_, err = tx.Enqueue(KindConnectCheck, body, now.Add(time.Duration(minutes)*time.Minute))
	return err
}

// runConnectCheck напоминает абоненту, который так и не подключился: подписка ещё идёт, абонент не забанен, а панель
// сообщает первые подключения и его подключения не знает. Напоминание одно на подписку. Ошибка панели возвращается: очередь повторит.
func (c *Core) runConnectCheck(ctx context.Context, payload []byte) error {
	var t ConnectCheckTask
	if err := json.Unmarshal(payload, &t); err != nil {
		return err
	}
	if c.connectMinutes() <= 0 {
		return nil // напоминание выключили, пока задача ждала
	}
	sub, ok, err := c.nudgeSub(ctx, t.SubID)
	if err != nil || !ok {
		return err
	}
	want, _, err := c.loadWant(ctx, sub.ID)
	var got PanelResult
	if err == nil {
		got, err = c.panel.Get(ctx, want)
	}
	if errors.Is(err, ErrNotFound) {
		return nil // подписки или абонента в панели уже нет: подключаться не к чему
	}
	if err != nil {
		return err
	}
	if !got.ConnectKnown || !got.FirstConnectedAt.IsZero() {
		return nil // подключился, или панель не сообщает подключений: напоминать не о чем
	}
	return c.tx(ctx, func(tx Tx) error {
		now := c.clock.Now()
		fresh, err := tx.AddNotice(sub.UserID, "connect_nudge", strconv.FormatInt(sub.ID, 10), now)
		if err != nil || !fresh {
			return err
		}
		return enqueueNotify(tx, NotifyTask{UserID: sub.UserID, Key: "notify.not_connected"}, now)
	})
}

// nudgeSub читает подписку для напоминания. ok ложно, если напоминать некому: подписку удалили, она кончилась,
// абонент забанен или в панели его нет.
func (c *Core) nudgeSub(ctx context.Context, subID int64) (Subscription, bool, error) {
	var sub Subscription
	var ok bool
	err := c.store.Tx(ctx, func(tx Tx) error {
		var err error
		if sub, err = tx.Sub(subID); err != nil {
			return err
		}
		u, err := tx.User(sub.UserID)
		if err != nil {
			return err
		}
		ok = sub.Live(c.clock.Now()) && u.BannedAt.IsZero() && sub.PanelUUID != ""
		return nil
	})
	if errors.Is(err, ErrNotFound) {
		return sub, false, nil
	}
	return sub, ok, err
}
