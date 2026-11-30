package core

import "context"

// PermOwner это «только владелец» в таблице прав адресов API. Помощнику его выдать нельзя.
const PermOwner Perm = "owner"

// Require проверяет право админа на адрес API: пустое право значит любого админа, PermOwner только владельца.
// Отказ пишется в журнал и уходит владельцу тревогой. Сами функции ядра проверяют право ещё раз:
// эта проверка нужна, чтобы чужой запрос не дошёл даже до разбора тела.
func (c *Core) Require(ctx context.Context, actor Actor, p Perm, action string) (Admin, error) {
	return c.readAs(ctx, actor, p, action)
}
