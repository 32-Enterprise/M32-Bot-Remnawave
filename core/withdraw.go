package core

import (
	"context"
	"time"
)

// RefEarnTypes это виды движений денег, которые считаются заработанными на друзьях: бонусы за покупки и подарки
// приглашённых. Бонус, который абонент сам получил как приглашённый, сюда не входит. По этому правилу считают
// и «Друзья» абонента, и «Кто сколько привёл» в админке, и вывод денег.
var RefEarnTypes = []RefType{RefRefBuy, RefRefGift}

// WithdrawStatus это состояние заявки на вывод денег за друзей.
type WithdrawStatus string

const (
	WithdrawOpen     WithdrawStatus = "open"     // ждёт решения, сумма заморожена
	WithdrawPaid     WithdrawStatus = "paid"     // владелец выплатил вне бота, деньги ушли навсегда
	WithdrawRejected WithdrawStatus = "rejected" // отказано с причиной, деньги вернулись на баланс
	WithdrawCanceled WithdrawStatus = "canceled" // абонент отменил сам, деньги вернулись на баланс
)

// Withdrawal это заявка абонента на вывод денег, заработанных на друзьях. Реквизиты это личные данные:
// в журнал действий и логи они не попадают, в списках админки видны только маской.
type Withdrawal struct {
	ID        int64
	UserID    int64
	Amount    int64 // копейки
	Details   string
	Status    WithdrawStatus
	Reason    string // причина отказа
	AdminTg   int64  // кто решил; 0 у открытой и отменённой абонентом
	CreatedAt time.Time
	DecidedAt time.Time // нулевое время у открытой
}

// RefMoney это деньги абонента за друзей: баланс, сколько заработано на друзьях, сколько выплачено, сколько
// заморожено в открытой заявке и сколько можно вывести.
type RefMoney struct {
	Balance   int64
	Earned    int64
	Paid      int64
	Pending   int64
	Available int64
}

// withAvailable считает, сколько можно вывести: заработанное без выплаченного и замороженного, но не больше
// баланса и не меньше нуля. Деньги заявки уже списаны с баланса, второй раз их вычитать не надо.
func (m RefMoney) withAvailable() RefMoney {
	m.Available = max(0, min(m.Balance, m.Earned-m.Paid-m.Pending))
	return m
}

// WithdrawStore это чтение денег за друзей и заявок на вывод вне транзакции.
type WithdrawStore interface {
	// RefMoney отдаёт баланс абонента, заработанное на друзьях (строки истории видов RefEarnTypes), выплаченное
	// и замороженное в открытой заявке. Сколько можно вывести, считает ядро. Нет абонента: ErrNotFound.
	RefMoney(ctx context.Context, userID int64) (RefMoney, error)
	// UserWithdrawals отдаёт до limit заявок абонента, новые первыми.
	UserWithdrawals(ctx context.Context, userID int64, limit int) ([]Withdrawal, error)
	// Withdrawals отдаёт до limit заявок с абонентами по фильтру, новые первыми. Реквизиты целиком: маску ставит ядро.
	Withdrawals(ctx context.Context, f WithdrawFilter, limit int) ([]WithdrawRow, error)
	// OpenWithdrawals считает открытые заявки: сколько, на какую сумму и когда создана самая старая.
	OpenWithdrawals(ctx context.Context) (PendingPays, error)
}

// WithdrawTx это записи заявок на вывод внутри транзакции.
type WithdrawTx interface {
	// RefMoney то же, что WithdrawStore.RefMoney, внутри транзакции.
	RefMoney(userID int64) (RefMoney, error)
	// CreateWithdrawal записывает открытую заявку и отдаёт её номер. Вторая открытая у абонента: ErrDuplicate.
	CreateWithdrawal(w Withdrawal) (int64, error)
	// Withdrawal отдаёт заявку. Нет такой: ErrNotFound.
	Withdrawal(id int64) (Withdrawal, error)
	// OpenWithdrawal отдаёт открытую заявку абонента. Нет открытой: ErrNotFound.
	OpenWithdrawal(userID int64) (Withdrawal, error)
	// CloseWithdrawal закрывает открытую заявку w.ID: ставит Status, Reason, AdminTg и DecidedAt из w.
	// false значит, что заявка уже не открыта.
	CloseWithdrawal(w Withdrawal) (bool, error)
}

// RefMoney отдаёт деньги абонента за друзей и сколько из них можно вывести.
func (c *Core) RefMoney(ctx context.Context, userID int64) (RefMoney, error) {
	if err := c.Need(FeatureReferrals); err != nil {
		return RefMoney{}, err
	}
	m, err := c.store.RefMoney(ctx, userID)
	return m.withAvailable(), err
}
