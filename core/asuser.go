package core

import (
	"context"
	"time"
)

// userAct говорит, что проверяет asUser перед действием абонента.
type userAct struct {
	// kind это вид ключа повтора (как у seen и claim). Не пусто: денежное действие, ключ повтора обязателен.
	kind string
	// legal: нужно согласие с офертой и политикой (покупки, пополнение, пробный, промокод).
	legal bool
	// active: забаненному отказ ErrBanned. Проверка идёт после ключа: повтор уже сделанного отдаёт итог, а не отказ.
	active bool
}

// userFn это само действие абонента в транзакции asUser. done false значит, что действие не сделано (денег
// не хватило, выбор запомнен) и ключ повтора не тратится: повтор с ним после пополнения купит.
type userFn func(tx Tx, u User, now time.Time) (done bool, err error)

// asUser это единственный вход действия абонента: абонент есть, техработы его пускают (админов пускают всегда),
// по act согласие с офертой, бан и ключ повтора, всё в одной транзакции с действием. Денежное действие без ключа
// не идёт: ErrInvalid до транзакции. Ключ проверяется до действия (уже сделано: errReplayed) и пишется после него
// в той же транзакции. fn nil: только проверка входа, своей транзакцией, для сценария, который дальше идёт
// к панели или кассе.
func (c *Core) asUser(ctx context.Context, userID int64, act userAct, key string, fn userFn) error {
	// Ключ у действия без денег и вид действия переменной ловит сторож устройства (arch_user_test.go).
	if act.kind != "" {
		if err := CheckRequestKey(key); err != nil {
			return err
		}
	}
	run := c.tx
	if fn == nil {
		run = c.store.Tx // одни чтения: воркеру будить нечего
	}
	return run(ctx, func(tx Tx) error {
		now := c.clock.Now()
		u, err := tx.User(userID)
		if err != nil {
			return err
		}
		if err := c.maintenanceFor(tx, u); err != nil {
			return err
		}
		if act.legal && c.LegalNeeded(u) {
			return ErrLegalRequired
		}
		if act.kind != "" {
			if err := seen(tx, userID, act.kind, key); err != nil {
				return err
			}
		}
		if act.active && !u.BannedAt.IsZero() {
			return ErrBanned
		}
		if fn == nil {
			return nil
		}
		done, err := fn(tx, u, now)
		if err != nil || !done || act.kind == "" {
			return err
		}
		return claim(tx, userID, act.kind, key, now)
	})
}
