package core

import (
	"context"
	"errors"
	"sync"
)

// longWork это работа долгого действия после «Да»: идёт в фоне, отдаёт итог.
type longWork func(ctx context.Context) error

// background это работа после «Да», которая идёт дольше обработки нажатия: импорт из панели и переезд из бота.
// Она живёт не сроком кнопки, а жизнью службы (Live): остановка службы её отменяет, Settle ждёт, пока она выйдет.
// Что записано до остановки, остаётся: перенос пишет порциями, повтор дописывает остальное.
type background struct {
	mu   sync.Mutex
	idle *sync.Cond
	n    int             // сколько работ идёт
	life context.Context // жизнь службы; nil, пока Live не звали (команды, тесты): работа идёт без отмены
}

// Live отдаёт работе после «Да», которая идёт в фоне, жизнь службы ctx: отмена ctx её останавливает. Служба зовёт
// Live при запуске, а после отмены ctx и до закрытия базы ждёт, пока работа выйдет (Settle).
func (c *Core) Live(ctx context.Context) {
	c.bg.mu.Lock()
	defer c.bg.mu.Unlock()
	c.bg.life = ctx
}

// Settle ждёт, пока выйдет работа после «Да», которая идёт в фоне.
func (c *Core) Settle() {
	c.bg.mu.Lock()
	defer c.bg.mu.Unlock()
	for c.bg.n > 0 {
		c.bg.cond().Wait()
	}
}

// run запускает fn в фоне. Из контекста нажатия берутся только значения: срок и отмена кнопки работу не обрывают,
// обрывает её только остановка службы.
func (g *background) run(ctx context.Context, fn func(context.Context)) {
	work := context.WithoutCancel(ctx)
	g.mu.Lock()
	if g.life != nil {
		work = lifeCtx{Context: g.life, values: work}
	}
	g.n++
	g.mu.Unlock()
	go func() {
		defer g.done()
		fn(work)
	}()
}

// lifeCtx это контекст работы в фоне: срок и отмена от жизни службы, значения от нажатия.
type lifeCtx struct {
	context.Context
	values context.Context
}

func (c lifeCtx) Value(key any) any { return c.values.Value(key) }

func (g *background) done() {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.n--; g.n == 0 {
		g.cond().Broadcast()
	}
}

// cond это ожидание конца работы. Зовётся под g.mu.
func (g *background) cond() *sync.Cond {
	if g.idle == nil {
		g.idle = sync.NewCond(&g.mu)
	}
	return g.idle
}

// runApproved выполняет опасное действие после «Да» владельца. Идёт после транзакции подтверждения:
// запись настроек использует ту же базу и не должна ждать открытую транзакцию. Долгое действие здесь только
// начинается и идёт в фоне (runLong): running истинно, итог потом.
func (c *Core) runApproved(ctx context.Context, cf Confirm) (running bool, err error) {
	if act, ok := c.actions[cf.Kind]; ok && act.start != nil {
		return c.runLong(ctx, cf, act)
	}
	return false, c.approved(ctx, cf, c.execute(ctx, cf, c.clock.Now()))
}

// approved записывает итог действия после «Да»: сбой в журнал процесса, удача тревогой владельцу.
func (c *Core) approved(ctx context.Context, cf Confirm, err error) error {
	if err != nil {
		c.log.Error("подтверждённое действие не выполнилось", "kind", cf.Kind, "confirm", cf.ID, "err", err)
		return err
	}
	now := c.clock.Now()
	return c.tx(ctx, func(tx Tx) error {
		return c.alert(tx, "admin.changed", map[string]string{"kind": cf.Kind}, now)
	})
}

// runLong начинает долгое действие после «Да»: start сразу проверяет, можно ли начать (замок, файл заявки), и отдаёт
// работу, которая идёт в фоне. Отказ start это итог нажатия, как у обычного действия.
func (c *Core) runLong(ctx context.Context, cf Confirm, act action) (bool, error) {
	data, err := c.approvedData(ctx, cf, act)
	var work longWork
	if err == nil {
		work, err = act.start(ctx, data)
	}
	if err != nil {
		return false, c.approved(ctx, cf, err)
	}
	c.bg.run(ctx, func(ctx context.Context) { c.finishLong(ctx, cf, work(ctx)) })
	return true, nil
}

// finishLong записывает итог долгого действия: удача как у любого действия после «Да», сбой ещё и владельцу
// сообщением с кодом ошибки. Админка видит итог в списке заявок. Итог пишется и при остановке службы: база
// закрывается после Settle.
func (c *Core) finishLong(ctx context.Context, cf Confirm, err error) {
	ctx = context.WithoutCancel(ctx)
	if err != nil {
		code := ErrInternal.Code
		var ce *Error
		if errors.As(err, &ce) {
			code = ce.Code
		}
		now := c.clock.Now()
		if aerr := c.tx(ctx, func(tx Tx) error {
			return c.alert(tx, "admin.import_failed", map[string]string{"kind": cf.Kind, "code": code}, now)
		}); aerr != nil {
			c.log.Error("владельцу не ушло, что перенос не закончен", "kind", cf.Kind, "confirm", cf.ID, "err", aerr)
		}
	}
	c.runs.finish(cf.ID, c.approved(ctx, cf, err))
}
