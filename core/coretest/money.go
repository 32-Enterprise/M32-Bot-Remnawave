package coretest

import (
	"context"
	"fmt"
	"sync/atomic"

	"github.com/32-Enterprise/worker/core"
)

// keys нумерует ключи повтора тестов.
var keys atomic.Int64

// Key это новый ключ повтора: у каждого вызова свой, как у нового нажатия кнопки.
func Key() string { return fmt.Sprintf("coretest-key-%012d", keys.Add(1)) }

// Buy покупает тариф с баланса так, как покупают бот и кабинет: по цене из Quote и новому ключу повтора.
// Денег не хватило: ошибка NeedMoney (errors.Is даёт core.ErrNotEnoughMoney), выбор запомнен до пополнения.
func Buy(ctx context.Context, c *core.Core, userID, tariffID int64, days int) (core.Subscription, error) {
	q, err := c.Quote(ctx, userID, tariffID, days)
	if err != nil {
		return core.Subscription{}, err
	}
	out, err := c.BuyOrRemember(ctx, userID, tariffID, days, q.Price, Key())
	if err != nil {
		return core.Subscription{}, err
	}
	if s := out.Short; s != nil {
		return core.Subscription{}, &core.NeedMoney{Missing: s.Missing, Price: s.Price, Balance: s.Balance}
	}
	return out.Sub, nil
}

// Adjust правит баланс от имени владельца с сервера по новому ключу повтора.
func Adjust(ctx context.Context, c *core.Core, userID, amount int64, comment string) (core.LedgerEntry, error) {
	e, _, err := c.AdminAdjustOnce(ctx, c.ConsoleActor(), userID, amount, comment, Key())
	return e, err
}
