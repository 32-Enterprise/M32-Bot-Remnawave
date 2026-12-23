package core

import (
	"context"
	"errors"
	"time"
)

const (
	// connectedBatch это сколько абонентов задача connected спрашивает у панели за один проход.
	connectedBatch = 300
	// connectedWindow это сколько дней после прихода в бота задача спрашивает о неподключённом абоненте без живой
	// подписки. С живой подпиской спрашивает, пока не подключится.
	connectedWindow = 30 * 24 * time.Hour
)

// ConnectedCandidate это абонент, которого задача connected спросит у панели: ещё не подключался, а подписка
// уже есть в панели.
type ConnectedCandidate struct {
	UserID int64
	Ref    string
}

// ConnectedStore это чтение для задачи connected.
type ConnectedStore interface {
	// ConnectedCandidates отдаёт до limit неподключённых абонентов с подпиской в панели, новых первыми: у кого
	// подписка жива на now или кто пришёл не раньше since.
	ConnectedCandidates(ctx context.Context, since, now time.Time, limit int) ([]ConnectedCandidate, error)
}

// ConnectedTx это запись первого подключения.
type ConnectedTx interface {
	// SetConnected запоминает первое подключение абонента. Уже запомненное не меняется. Нет абонента: ErrNotFound.
	SetConnected(userID int64, at time.Time) error
}

// MarkConnected запоминает первое подключение абонентов, которые ещё не подключались: спрашивает панель о каждом,
// не больше connectedBatch за проход. По нему сводка делит новых на подключившихся и нет. Абонента, которого
// в панели уже нет, пропускает. Ошибка панели останавливает проход: следующий начнёт заново, запомненное
// остаётся. Отдаёт, скольких запомнил.
func (c *Core) MarkConnected(ctx context.Context) (int, error) {
	now := c.clock.Now()
	list, err := c.store.ConnectedCandidates(ctx, now.Add(-connectedWindow), now, connectedBatch)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, cand := range list {
		got, err := c.panel.Get(ctx, cand.Ref)
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return n, err
		}
		if got.FirstConnectedAt.IsZero() {
			continue
		}
		at := got.FirstConnectedAt
		if err := c.tx(ctx, func(tx Tx) error { return tx.SetConnected(cand.UserID, at) }); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}
