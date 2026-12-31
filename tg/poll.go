package tg

import (
	"context"
	"time"
)

const (
	pollTimeout = 30 // секунд длинного опроса
	pollPause   = 3 * time.Second
)

// Poll забирает обновления через getUpdates и кладёт их в out, пока не закончится ctx. urgent (может быть nil)
// обрабатывает обновление сразу, как вебхук до ответа Telegram: следующий getUpdates подтверждает его только после
// обработки. Сбой urgent оставляет обновление неподтверждённым, после паузы Telegram отдаёт его снова.
// После ошибки делает паузу. Возвращает ctx.Err().
func Poll(ctx context.Context, c *Client, out chan<- Update, urgent Urgent) error {
	var offset int64
	for ctx.Err() == nil {
		ups, err := c.GetUpdates(ctx, offset, pollTimeout)
		if err == nil {
			offset, err = deliver(ctx, ups, offset, out, urgent)
		}
		if err == nil {
			continue
		}
		if ctx.Err() != nil {
			break
		}
		if serr := c.sleep(ctx, pollPause); serr != nil {
			return serr
		}
	}
	return ctx.Err()
}

// deliver отдаёт пачку обновлений: срочные обрабатывает urgent, остальные кладёт в out. Отдаёт offset после
// последнего отданного обновления. Сбой urgent останавливает пачку: это обновление и следующие придут снова.
func deliver(ctx context.Context, ups []Update, offset int64, out chan<- Update, urgent Urgent) (int64, error) {
	for _, u := range ups {
		handled := false
		if urgent != nil {
			var err error
			if handled, err = urgent(ctx, u); handled && err != nil {
				return offset, err
			}
		}
		if !handled {
			select {
			case out <- u:
			case <-ctx.Done():
				return offset, ctx.Err()
			}
		}
		if u.UpdateID >= offset {
			offset = u.UpdateID + 1
		}
	}
	return offset, nil
}
