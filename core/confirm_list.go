package core

import (
	"context"
	"time"
)

// Состояния заявки «Да» для админки.
const (
	ConfirmWait    = "wait"    // ждёт ответа в Telegram
	ConfirmYes     = "yes"     // владелец нажал «Да»
	ConfirmNo      = "no"      // владелец нажал «Нет»
	ConfirmExpired = "expired" // срок вышел без ответа
)

// confirmRecent это сколько админка видит свои заявки после создания: ждущие и недавно отвеченные или истёкшие.
// Отвеченная заявка нужна экрану, чтобы убрать плашку и перечитать данные, даже если опрос пропустил момент ответа.
const confirmRecent = 10 * time.Minute

// ConfirmState это заявка «Да» глазами её автора: что просил, до какого срока и чем кончилось.
type ConfirmState struct {
	ID         int64
	Kind       string
	Status     string // ConfirmWait, ConfirmRunning, ConfirmYes, ConfirmFailed, ConfirmNo или ConfirmExpired
	Err        error  // почему действие после «Да» не выполнилось, только у ConfirmFailed
	CreatedAt  time.Time
	ExpiresAt  time.Time
	AnsweredAt time.Time // нулевое время, пока не ответили
}

// PendingConfirms отдаёт заявки «Да», которые этот админ создал за последние 10 минут, новые первыми: ждущие,
// выполняемые после «Да», выполненные, не выполнившиеся, отвеченные «Нет» и истёкшие. Чужих заявок админ не видит. Любой вошедший админ.
func (c *Core) PendingConfirms(ctx context.Context, actor Actor) ([]ConfirmState, error) {
	if _, err := c.readAs(ctx, actor, "", "confirm.list"); err != nil {
		return nil, err
	}
	now := c.clock.Now()
	list, err := c.store.ConfirmsBy(ctx, actor.tg, now.Add(-confirmRecent))
	if err != nil {
		return nil, err
	}
	out := make([]ConfirmState, 0, len(list))
	for _, cf := range list {
		st := ConfirmState{ID: cf.ID, Kind: cf.Kind, Status: confirmStatus(cf, now), CreatedAt: cf.CreatedAt,
			ExpiresAt: cf.ExpiresAt, AnsweredAt: cf.AnsweredAt}
		if st.Status == ConfirmYes {
			st.Status, st.Err = c.runs.status(cf.ID)
		}
		out = append(out, st)
	}
	return out, nil
}

func confirmStatus(cf Confirm, now time.Time) string {
	switch {
	case cf.Answer == "yes":
		return ConfirmYes
	case cf.Answer == "no":
		return ConfirmNo
	case now.Before(cf.ExpiresAt):
		return ConfirmWait
	}
	return ConfirmExpired
}
