package core

import "context"

// Serving это то же правило для бота и кабинета: они зовут его на входе и показывают текст о работах.
func (c *Core) Serving(ctx context.Context, userID int64) error { return c.serving(ctx, userID) }

// serving пускает абонента к сценарию. Во время техработ (maintenance.on) отказывает всем, кроме админов:
// они проверяют бота, пока абоненты ждут. Его зовёт только Serving: действия абонента проверяют то же в asUser,
// поэтому зачисление оплат, списание Stars-подписки, автопродление и синхронизация с панелью работают и во время
// техработ.
func (c *Core) serving(ctx context.Context, userID int64) error {
	if !c.cfg.Bool("maintenance.on") {
		return nil
	}
	return c.store.Tx(ctx, func(tx Tx) error {
		u, err := tx.User(userID)
		if err != nil {
			return err
		}
		return c.maintenanceFor(tx, u)
	})
}

// maintenanceFor это правило техработ для абонента u: работы идут, а он не админ, ErrMaintenance. Сбой базы при
// чтении прав не отказ «админ», а «не админ»: абонента это не пустит, а админ повторит.
func (c *Core) maintenanceFor(tx Tx, u User) error {
	if !c.cfg.Bool("maintenance.on") {
		return nil
	}
	if u.TgID != 0 { // у абонента без Telegram админских прав быть не может
		if _, err := c.admin(tx, u.TgID); err == nil {
			return nil
		}
	}
	return ErrMaintenance
}

// isStaff говорит, админ ли это: владелец или помощник хоть с одним правом.
func (c *Core) isStaff(ctx context.Context, tgID int64) bool {
	if tgID == 0 {
		return false // у абонента без Telegram админских прав быть не может
	}
	staff := false
	_ = c.store.Tx(ctx, func(tx Tx) error {
		_, err := c.admin(tx, tgID)
		staff = err == nil
		return nil
	})
	return staff
}

// Maintenance говорит, идут ли техработы. Бот и кабинет по нему показывают текст о работах.
func (c *Core) Maintenance() bool { return c.cfg.Bool("maintenance.on") }
