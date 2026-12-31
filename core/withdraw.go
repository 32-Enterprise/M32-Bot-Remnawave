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
	WithdrawOpen     WithdrawStatus = "open"     // ждёт решения, сумма заморожена; взятую в выплату абонент не отменяет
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
	TakenAt   time.Time // когда владелец взял открытую заявку в выплату; нулевое время, если не брал
	DecidedAt time.Time // нулевое время у открытой
}

// RefMoney это деньги абонента за друзей: баланс, сколько заработано на друзьях, сколько выплачено, сколько
// заморожено в открытой заявке и сколько можно вывести. Бонус за покупку друга становится доступным к выводу
// через ref.withdraw_hold_days после начисления: до этого он в Held и показывается абоненту как Later, «станет
// доступно позже», с ближайшей датой LaterAt. Тратить его на подписку можно сразу, но удержанное остаётся
// на балансе: покупка сначала уменьшает то, что уже можно вывести.
type RefMoney struct {
	Balance int64
	Earned  int64 // бонусы за друзей без снятого за возвращённые платежи друзей
	Paid    int64
	Pending int64
	Held    int64     // из заработанного начислено позже границы удержания
	Holds   []RefHold // удержанные бонусы по одному, ранние первыми: каждый освобождается в свой день

	Available int64
	Later     int64     // станет доступно к выводу, когда пройдёт удержание
	LaterAt   time.Time // когда при нынешнем балансе станет доступна первая часть Later; нулевое время, если Later нет
}

// RefHold это удержанный бонус за друга: сколько от него осталось без снятых долей и когда он начислен.
type RefHold struct {
	Amount int64
	At     time.Time
}

// withAvailable считает, сколько можно вывести: заработанное без выплаченного, замороженного и удержанного, но
// не больше баланса без удержанного и не меньше нуля. Удержанное вычитается и из баланса: иначе абонент потратил
// бы старый бонус, вывел свежий на удержании, и возврату платежа друга нечего было бы снять. Деньги заявки уже
// списаны с баланса, второй раз их вычитать не надо. Later это сколько добавится к Available, когда удержание
// пройдёт, при нынешнем балансе: не больше удержанного. LaterAt это день, когда Available вырастет впервые: пока
// удержанного больше баланса, освобождение раннего бонуса ничего не открывает, и дата идёт дальше по бонусам.
func (m RefMoney) withAvailable(hold time.Duration) RefMoney {
	free := m.Earned - m.Paid - m.Pending
	avail := func(held int64) int64 { return max(0, min(m.Balance-held, free-held)) }
	m.Available = avail(m.Held)
	m.Later = max(0, min(m.Balance, free)-m.Available)
	if m.Later == 0 {
		return m
	}
	held := m.Held
	for _, h := range m.Holds {
		held -= h.Amount
		if avail(held) > m.Available {
			m.LaterAt = h.At.Add(hold)
			break
		}
	}
	return m
}

// WithdrawStore это чтение денег за друзей и заявок на вывод вне транзакции.
type WithdrawStore interface {
	// RefMoney отдаёт баланс абонента, заработанное на друзьях (строки истории видов RefEarnTypes без долей
	// возвращённых платежей друзей, RefShare), выплаченное и замороженное в открытой заявке. Held это заработанное
	// строками позже heldAfter (без снятых долей), Holds те же строки по одной, ранние первыми, время в секундах.
	// Сколько можно вывести, считает ядро. Нет абонента: ErrNotFound.
	RefMoney(ctx context.Context, userID int64, heldAfter time.Time) (RefMoney, error)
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
	RefMoney(userID int64, heldAfter time.Time) (RefMoney, error)
	// CreateWithdrawal записывает открытую заявку и отдаёт её номер. Вторая открытая у абонента: ErrDuplicate.
	CreateWithdrawal(w Withdrawal) (int64, error)
	// Withdrawal отдаёт заявку. Нет такой: ErrNotFound.
	Withdrawal(id int64) (Withdrawal, error)
	// OpenWithdrawal отдаёт открытую заявку абонента. Нет открытой: ErrNotFound.
	OpenWithdrawal(userID int64) (Withdrawal, error)
	// TakeWithdrawal отмечает открытую заявку id взятой в выплату в момент at. false значит, что заявка уже
	// не открыта или уже взята.
	TakeWithdrawal(id int64, at time.Time) (bool, error)
	// CloseWithdrawal закрывает открытую заявку w.ID: ставит Status, Reason, AdminTg и DecidedAt из w.
	// false значит, что заявка уже не открыта.
	CloseWithdrawal(w Withdrawal) (bool, error)
}

// RefMoney отдаёт деньги абонента за друзей и сколько из них можно вывести.
func (c *Core) RefMoney(ctx context.Context, userID int64) (RefMoney, error) {
	if err := c.Need(FeatureReferrals); err != nil {
		return RefMoney{}, err
	}
	return c.refMoney(ctx, userID)
}

// MaxWithdrawHold это предел удержания бонуса перед выводом, дней.
const MaxWithdrawHold = 90

// withdrawHold это сколько бонус за покупку друга ждёт, прежде чем его можно вывести (ref.withdraw_hold_days).
func (c *Core) withdrawHold() time.Duration {
	return time.Duration(min(max(c.cfg.Int("ref.withdraw_hold_days"), 0), MaxWithdrawHold)) * 24 * time.Hour
}

// refMoney читает деньги за друзей вне транзакции и считает, сколько можно вывести сейчас.
func (c *Core) refMoney(ctx context.Context, userID int64) (RefMoney, error) {
	hold := c.withdrawHold()
	m, err := c.store.RefMoney(ctx, userID, c.clock.Now().Add(-hold))
	return m.withAvailable(hold), err
}

// refMoneyTx то же внутри транзакции на момент now.
func (c *Core) refMoneyTx(tx Tx, userID int64, now time.Time) (RefMoney, error) {
	hold := c.withdrawHold()
	m, err := tx.RefMoney(userID, now.Add(-hold))
	return m.withAvailable(hold), err
}
