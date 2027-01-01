package core

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

// KindPanelOp это действие абонента или админа с панелью: отвязать устройство, сбросить все, перевыпустить ссылку.
const KindPanelOp = "panel.op"

// Действия с панелью.
const (
	opDeleteDevice = "delete_device"
	opResetDevices = "reset_devices"
	opRevokeLink   = "revoke_link"
)

// opHold это на сколько воркер откладывает действие, которое сценарий выполняет сам сразу после транзакции.
// Процесс упал посреди вызова: воркер доделает действие после этой паузы.
const opHold = 2 * time.Minute

// PanelOpTask это действие с панелью для подписки. Абонент в панели берётся из подписки в момент выполнения.
type PanelOpTask struct {
	SubID int64  `json:"sub_id"`
	Op    string `json:"op"`
	HWID  string `json:"hwid,omitempty"`
}

// errOpSaved значит, что панель действие выполнила, а итог в базу не записался: задачу надо повторить.
type errOpSaved struct{ err error }

func (e errOpSaved) Error() string {
	return "итог действия с панелью не записан: " + e.err.Error()
}
func (e errOpSaved) Unwrap() error { return e.err }

// queuePanelOp кладёт действие в очередь в транзакции сценария. Воркер возьмёт его только через opHold.
func queuePanelOp(tx Tx, t PanelOpTask, now time.Time) (int64, error) {
	body, err := json.Marshal(t)
	if err != nil {
		return 0, err
	}
	return tx.Enqueue(KindPanelOp, body, now.Add(opHold))
}

// runQueuedOp выполняет записанное действие сразу, чтобы абонент увидел итог. Панель не ответила: ничего
// не изменилось, задача закрывается, абонент получает ErrPanelDown и решает сам, повторить ли. Панель выполнила,
// а база не записала: задача остаётся, воркер повторит её и доведёт базу до панели. Задача закрывается и тогда,
// когда срок обработчика вышел, пока панель висела: иначе воркер повторил бы действие сам через opHold.
// Абонента в панели нет ни под номером, ни под именем: задача закрывается, абонент получает ErrPanelPending.
func (c *Core) runQueuedOp(ctx context.Context, id int64, t PanelOpTask) error {
	err := c.runPanelOp(ctx, t)
	keep := context.WithoutCancel(ctx)
	var saved errOpSaved
	if errors.As(err, &saved) {
		if ferr := c.store.TaskFailed(keep, id, 1, c.clock.Now().Add(backoff(1)), c.shortErr(err)); ferr != nil {
			c.log.Warn("действие с панелью не отложено", "task", id, "err", ferr)
		}
		return saved.err
	}
	if derr := c.store.TaskDone(keep, id, c.clock.Now()); derr != nil {
		c.log.Warn("действие с панелью не закрыто", "task", id, "err", derr)
	}
	if errors.Is(err, ErrNotFound) {
		err = ErrPanelPending
	}
	return c.panelErr(t.Op, err)
}

func runPanelOpTask(ctx context.Context, c *Core, payload []byte) error {
	var t PanelOpTask
	if err := json.Unmarshal(payload, &t); err != nil {
		return err
	}
	if err := c.runPanelOp(ctx, t); !errors.Is(err, ErrNotFound) {
		return err
	}
	return nil // абонента в панели нет: делать нечего
}

// runPanelOp выполняет действие с панелью и записывает итог в базу. Подписки или номера в панели уже нет: делать
// нечего. Действие достаётся абоненту, которого нашла бы синхронизация, а не тому, кто сейчас под сохранённым
// номером; нет такого: ErrNotFound.
func (c *Core) runPanelOp(ctx context.Context, t PanelOpTask) error {
	var sub Subscription
	var who PanelUser
	err := c.store.Tx(ctx, func(tx Tx) error {
		var err error
		if sub, err = tx.Sub(t.SubID); err != nil || sub.PanelUUID == "" {
			return err
		}
		u, err := tx.User(sub.UserID)
		if err != nil {
			return err
		}
		who = panelWho(sub, u)
		return freePanelName(tx, &who, sub, u)
	})
	if errors.Is(err, ErrNotFound) || (err == nil && sub.PanelUUID == "") {
		return nil
	}
	if err != nil {
		return err
	}
	var apply func(Tx) error
	switch t.Op {
	case opDeleteDevice:
		err = c.panel.DeleteDevice(ctx, who, t.HWID)
		apply = func(tx Tx) error { return tx.DeleteDeviceNames(sub.UserID, t.HWID) }
	case opResetDevices:
		err = c.panel.ResetDevices(ctx, who)
		apply = func(tx Tx) error { return tx.DeleteDeviceNames(sub.UserID, "") }
	case opRevokeLink:
		var res PanelResult
		res, err = c.panel.RevokeLink(ctx, who)
		apply = func(tx Tx) error {
			fresh, err := tx.Sub(sub.ID)
			if err != nil {
				return err
			}
			fresh.SubURL = res.SubURL
			_, err = tx.SaveSub(fresh)
			return err
		}
	default:
		return nil // неизвестное действие из старой версии: повторять бессмысленно
	}
	if err != nil {
		return err
	}
	if err := c.tx(ctx, apply); err != nil {
		return errOpSaved{err}
	}
	return nil
}
