package core

import (
	"context"
	"time"
)

// importPreviewEvery это как часто можно просить пробный прогон: он читает всю панель.
const importPreviewEvery = time.Minute

// RequestImport просит владельца подтвердить импорт абонентов из панели кнопкой «Да» в Telegram. Только владелец.
// Сначала страница показывает отчёт пробного прогона (ImportPanel без записи), запись идёт после «Да» в фоне: та же
// функция, что у команды `worker import panel`. Итог импорта пишется в журнал действий и приходит владельцу.
func (c *Core) RequestImport(ctx context.Context, actor Actor) (Pending, error) {
	if _, err := c.readAs(ctx, actor, PermOwner, "import.request"); err != nil {
		return Pending{}, err
	}
	return c.requestAction(ctx, actor, "import", struct{}{})
}

// startImport начинает импорт после «Да» владельца. Импорт один за раз: пока идёт другой перенос или пробный
// прогон, отказ ErrImportBusy сразу. Сам импорт идёт в фоне и держит замок до конца.
func (c *Core) startImport(context.Context, []byte) (longWork, error) {
	if !c.importMu.TryLock() {
		return nil, ErrImportBusy
	}
	return func(ctx context.Context) error {
		defer c.importMu.Unlock()
		_, err := c.ImportPanel(ctx, c.ownerActor(), true)
		return err
	}, nil
}

// PreviewImport это пробный прогон импорта для админки: отчёт без записи. Только владелец. Прогон читает всех
// пользователей панели, поэтому идёт не чаще раза в минуту и не больше одного за раз: иначе ErrTooManyTries.
func (c *Core) PreviewImport(ctx context.Context, actor Actor) (ImportReport, error) {
	if _, err := c.readAs(ctx, actor, PermOwner, "import.preview"); err != nil {
		return ImportReport{}, err
	}
	if !c.importMu.TryLock() {
		return ImportReport{}, ErrTooManyTries
	}
	defer c.importMu.Unlock()
	now := c.clock.Now()
	if last, ok := c.importAt.Load().(time.Time); ok && now.Sub(last) < importPreviewEvery {
		return ImportReport{}, ErrTooManyTries
	}
	c.importAt.Store(now)
	return c.importPanel(ctx, actor, false)
}
