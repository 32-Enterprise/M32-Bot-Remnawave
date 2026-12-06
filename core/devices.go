package core

import (
	"context"
	"errors"
)

// panelSub отдаёт подписку абонента, у которой уже есть абонент в панели.
func (c *Core) panelSub(ctx context.Context, userID int64) (Subscription, error) {
	s, err := c.store.SubByUser(ctx, userID)
	if err != nil {
		return s, err
	}
	if s.PanelUUID == "" {
		return s, ErrPanelPending
	}
	return s, nil
}

// panelErr прячет ошибку панели от абонента за понятным кодом, а саму ошибку пишет в журнал.
func (c *Core) panelErr(op string, err error) error {
	if err == nil || errors.Is(err, ErrPanelPending) || errors.Is(err, ErrNotFound) {
		return err
	}
	c.log.Warn("панель не ответила", "op", op, "err", err)
	return ErrPanelDown
}

// Devices отдаёт устройства абонента из панели: к ним добавлены своё имя абонента и приложение из белого списка.
func (c *Core) Devices(ctx context.Context, userID int64) ([]PanelDevice, error) {
	if err := c.Need(FeatureDevices); err != nil {
		return nil, err
	}
	s, err := c.panelSub(ctx, userID)
	if err != nil {
		return nil, err
	}
	list, err := c.panel.Devices(ctx, s.PanelUUID)
	if err := c.panelErr("devices", err); err != nil {
		return nil, err
	}
	names, err := c.store.DeviceNames(ctx, userID)
	if err != nil { // имена не главное: список устройств важнее
		c.log.Warn("имена устройств не прочитаны", "user", userID, "err", err)
	}
	for i := range list {
		list[i].App = appFromAgent(list[i].UserAgent)
		list[i].Name = names[list[i].HWID]
	}
	return list, nil
}

// DeleteDevice отвязывает одно устройство абонента. Действие идёт через очередь и выполняется сразу.
func (c *Core) DeleteDevice(ctx context.Context, userID int64, hwid string) error {
	if err := c.Need(FeatureDevices); err != nil {
		return err
	}
	if err := c.asUser(ctx, userID, userAct{}, "", nil); err != nil {
		return err
	}
	if hwid == "" {
		return ErrInvalid
	}
	return c.userPanelOp(ctx, userID, PanelOpTask{Op: opDeleteDevice, HWID: hwid})
}

// ResetDevices отвязывает все устройства абонента. Действие идёт через очередь и выполняется сразу.
func (c *Core) ResetDevices(ctx context.Context, userID int64) error {
	if err := c.Need(FeatureDevices); err != nil {
		return err
	}
	if err := c.asUser(ctx, userID, userAct{}, "", nil); err != nil {
		return err
	}
	return c.userPanelOp(ctx, userID, PanelOpTask{Op: opResetDevices})
}

// RevokeLink перевыпускает ссылку подписки. Старая перестаёт работать, новая сохраняется в базе.
// Действие идёт через очередь и выполняется сразу.
func (c *Core) RevokeLink(ctx context.Context, userID int64) (Subscription, error) {
	if err := c.asUser(ctx, userID, userAct{}, "", nil); err != nil {
		return Subscription{}, err
	}
	if err := c.userPanelOp(ctx, userID, PanelOpTask{Op: opRevokeLink}); err != nil {
		return Subscription{}, err
	}
	return c.store.SubByUser(ctx, userID)
}

// userPanelOp ставит действие абонента с панелью в очередь и сразу выполняет его.
func (c *Core) userPanelOp(ctx context.Context, userID int64, t PanelOpTask) error {
	s, err := c.panelSub(ctx, userID)
	if err != nil {
		return err
	}
	t.SubID = s.ID
	var id int64
	// Без сигнала воркеру: действие выполняет сам сценарий, воркер нужен, только если сценарий не успел.
	if err := c.store.Tx(ctx, func(tx Tx) error {
		var err error
		id, err = queuePanelOp(tx, t, c.clock.Now())
		return err
	}); err != nil {
		return err
	}
	return c.runQueuedOp(ctx, id, t)
}
