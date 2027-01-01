package core

import (
	"context"
	"time"
)

// ConsoleStore это чтение для меню, блока «Нужно внимание» и поиска админки: числа и короткие выборки с пределом.
type ConsoleStore interface {
	// PendingPays считает платежи в ожидании ответа кассы, созданные не позже before.
	PendingPays(ctx context.Context, before time.Time) (PendingPays, error)
	// ActiveSubs считает подписки, живые на момент at: статус active, созданы не позже at, кончаются после at.
	ActiveSubs(ctx context.Context, at time.Time) (int, error)
	// BroadcastRunning говорит, идёт ли сейчас рассылка.
	BroadcastRunning(ctx context.Context) (bool, error)
	// WaitingRequests отдаёт заявки на опасные действия (у заявки есть автор), которые на момент now ещё ждут
	// ответа владельца, старые первыми. Подтверждения входа сюда не попадают.
	WaitingRequests(ctx context.Context, now time.Time) ([]Confirm, error)
	// ChatBound говорит, привязана ли группа уведомлений.
	ChatBound(ctx context.Context) (bool, error)
	// AnyPaid говорит, была ли у бота хоть одна оплаченная покупка: платёж оплачен, в том числе потом возвращён.
	AnyPaid(ctx context.Context) (bool, error)
	// Stuck считает невыполненные задачи очереди старше before (кроме уведомлений админам) и их абонентов, всего
	// и по видам задач.
	Stuck(ctx context.Context, before time.Time) (Stuck, error)
	// SearchUsers ищет абонентов по ID или Telegram ID, иначе по началу ника без учёта регистра: точное совпадение
	// ника первым, дальше новые первыми. Отдаёт не больше limit строк.
	SearchUsers(ctx context.Context, q UserSearch, limit int) ([]UserRow, error)
	// SearchPromos ищет промокоды по началу кода без учёта регистра: точное совпадение первым, дальше новые первыми.
	SearchPromos(ctx context.Context, prefix string, limit int) ([]Promo, error)
}

// UserSearch это поиск абонентов в общем поиске админки. ID ненулевой: ищется абонент с таким ID или Telegram ID,
// ник не смотрится.
type UserSearch struct {
	ID         int64
	NickPrefix string // начало ника без @
}

// Stuck это зависшие задачи очереди: сколько и у каких абонентов, не больше 20 абонентов с меньшими номерами,
// и то же по каждому виду задач.
type Stuck struct {
	Tasks int
	Users []int64
	Kinds []StuckKind // по видам задач в порядке имени вида
}

// StuckKind это зависшие задачи одного вида (Kind*): сколько и у каких абонентов, не больше 20 с меньшими номерами.
type StuckKind struct {
	Kind  string
	Tasks int
	Users []int64
}

// PendingPays это платежи в ожидании ответа кассы: сколько, на какую сумму и когда создан самый старый.
type PendingPays struct {
	Count  int
	Amount int64     // копейки
	Oldest time.Time // нулевое время, если ждущих нет
}

// GatewaysOn это кассы в меню: сколько включено из всех подключённых.
type GatewaysOn struct {
	On, All int
}

// MenuState это живое состояние пунктов меню админки. nil значит, что у админа нет права на экран пункта
// и ядро это число не считало.
type MenuState struct {
	PendingPays *int        // Деньги: платежи в ожидании ответа кассы, право stats
	Gateways    *GatewaysOn // Кассы: включено из всех, только владелец
	ActiveSubs  *int        // Абоненты: живые подписки, пробные тоже, право users
	Broadcast   *bool       // Рассылки: идёт рассылка, право broadcast
	MiniApp     *bool       // Mini App: бот в режиме Mini App, только владелец
	Maintenance *bool       // Техработы: включены, только владелец
	// OpenWithdrawals это Выводы: открытые заявки на вывод денег за друзей, право grant.
	OpenWithdrawals *int
	// SetupLeft это сколько шагов первой настройки осталось, только владельцу и пока она показывается.
	SetupLeft *int
}

// MenuState отдаёт состояние пунктов меню одним вызовом. Любой вошедший админ: каждое число считается, только если
// у админа есть право на экран пункта. Журнал не пишется: это чтение, которое админка повторяет при переходах.
func (c *Core) MenuState(ctx context.Context, actor Actor) (MenuState, error) {
	var m MenuState
	a, err := c.readAs(ctx, actor, "", "menu.state")
	if err != nil {
		return m, err
	}
	now := c.clock.Now()
	if allowed(a, PermStats) {
		p, err := c.store.PendingPays(ctx, now)
		if err != nil {
			return m, err
		}
		m.PendingPays = &p.Count
	}
	if allowed(a, PermGrant) {
		w, err := c.store.OpenWithdrawals(ctx)
		if err != nil {
			return m, err
		}
		m.OpenWithdrawals = &w.Count
	}
	if allowed(a, PermUsers) {
		n, err := c.store.ActiveSubs(ctx, now)
		if err != nil {
			return m, err
		}
		m.ActiveSubs = &n
	}
	if allowed(a, PermBroadcast) {
		on, err := c.store.BroadcastRunning(ctx)
		if err != nil {
			return m, err
		}
		m.Broadcast = &on
	}
	if a.Owner {
		gw := GatewaysOn{All: len(c.gateways)}
		for _, g := range c.gateways {
			if c.cfg.Bool(g.Name() + ".enabled") {
				gw.On++
			}
		}
		app, maint := c.AppMode(), c.cfg.Bool("maintenance.on")
		m.Gateways, m.MiniApp, m.Maintenance = &gw, &app, &maint
		left, err := c.setupLeft(ctx)
		if err != nil {
			return m, err
		}
		if left > 0 {
			m.SetupLeft = &left
		}
	}
	return m, nil
}

// allowed говорит, есть ли у админа право p: так ядро решает, какие части ответа ему считать.
func allowed(a Admin, p Perm) bool { return permits(a, p) == nil }
