package core

import (
	"context"
	"errors"
	"slices"
	"time"
)

// Perm это право помощника. Ключи касс, токены и список админов в права не входят: это только владелец.
type Perm string

const (
	PermUsers     Perm = "users"     // смотреть и искать абонентов
	PermGrant     Perm = "grant"     // выдавать дни и деньги
	PermPromo     Perm = "promo"     // промокоды
	PermTariffs   Perm = "tariffs"   // тарифы
	PermBroadcast Perm = "broadcast" // рассылки
	PermStats     Perm = "stats"     // статистика
	PermSupport   Perm = "support"   // отвечать в поддержке
	PermBan       Perm = "ban"       // банить и разбанивать абонентов
)

// HelperPerms это все права, которые владелец может дать помощнику.
var HelperPerms = []Perm{PermUsers, PermGrant, PermBan, PermPromo, PermTariffs, PermBroadcast, PermStats, PermSupport}

// Admin это владелец или помощник. Владелец определяется только по OWNER_TG_ID из окружения.
type Admin struct {
	TgID       int64
	PassHash   string `json:"-"` // хэш пароля не уходит ни в админку, ни в выгрузку
	Perms      []Perm
	Owner      bool
	CreatedAt  time.Time
	DisabledAt time.Time
}

// AuditEntry это строка журнала действий админов.
type AuditEntry struct {
	AdminTg int64
	Action  string
	Target  string
	Details map[string]string
	IP      string
	At      time.Time
}

type ipKey struct{}

// WithIP кладёт IP запроса в контекст, чтобы журнал действий знал, откуда пришло действие.
func WithIP(ctx context.Context, ip string) context.Context {
	return context.WithValue(ctx, ipKey{}, ip)
}

func ipOf(ctx context.Context) string {
	ip, _ := ctx.Value(ipKey{}).(string)
	return ip
}

// isOwner говорит, владелец ли это. Владелец задаётся только в окружении, сменить его изнутри нельзя.
func (c *Core) isOwner(tgID int64) bool { return c.owner > 0 && tgID == c.owner }

// admin берёт админа. Владелец всегда админ со всеми правами, даже без строки в таблице.
func (c *Core) admin(tx Tx, tgID int64) (Admin, error) {
	a, err := tx.Admin(tgID)
	return c.resolveAdmin(a, err, tgID)
}

// resolveAdmin решает по строке таблицы (или её отсутствию), админ ли это и с какими правами.
// Сбой базы это не отказ: он уходит наверх, чтобы не стать ни тревогой «нет прав», ни «не админ».
func (c *Core) resolveAdmin(a Admin, err error, tgID int64) (Admin, error) {
	if err != nil && !errors.Is(err, ErrNotFound) {
		return Admin{}, err
	}
	if c.isOwner(tgID) {
		a.TgID, a.Owner, a.Perms = tgID, true, HelperPerms
		return a, nil
	}
	// Помощник без единого права не админ. Так же отпадает строка прежнего владельца
	// после смены OWNER_TG_ID: у неё нет прав, и войти по старому паролю нельзя.
	if err != nil || !a.DisabledAt.IsZero() || len(a.Perms) == 0 {
		return Admin{}, ErrForbidden
	}
	return a, nil
}

// permits решает по строке админа, есть ли у него право p: пустое право значит любого админа, остальные права
// помощнику по списку (ErrForbidden). PermOwner решают can и readAs по окружению ещё до чтения строки,
// а в списке прав помощника его не бывает.
func permits(a Admin, p Perm) error {
	if a.Owner || p == "" || slices.Contains(a.Perms, p) {
		return nil
	}
	return ErrForbidden
}

// refusedErr говорит, что ошибка это отказ по праву, а не сбой.
func refusedErr(err error) bool { return errors.Is(err, ErrForbidden) || errors.Is(err, ErrOwnerOnly) }

// can проверяет право админа внутри транзакции. Отказ в журнал пишут asAdmin и readAs, а не can:
// запись внутри транзакции, которая вернула отказ, откатилась бы вместе с ней.
func (c *Core) can(tx Tx, tgID int64, p Perm) (Admin, error) {
	if p == PermOwner && !c.isOwner(tgID) {
		return Admin{}, ErrOwnerOnly // владелец задан окружением: строку таблицы читать незачем
	}
	a, err := c.admin(tx, tgID)
	if err != nil {
		return a, err
	}
	return a, permits(a, p)
}

// refusal это отказ по праву, который решает само действие, когда видит объект: промокоду на деньги нужно
// ещё право grant, чужую сессию закрывает только владелец. asAdmin откатывает транзакцию, пишет отказ
// с этим действием в журнал и отдаёт err.
type refusal struct {
	action string
	err    error
}

func (r *refusal) Error() string { return r.err.Error() }

func refuse(action string, err error) error { return &refusal{action: action, err: err} }

// Права проверяют только два входа: asAdmin для записи и readAs для чтения. Оба берут права по актуальным
// данным на каждый вызов и пишут отказ в журнал с тревогой владельцу (deny).

// asAdmin выполняет действие админа: право проверяется, действие делается и пишется в журнал
// в одной транзакции. Отказ пишется отдельной транзакцией и уходит владельцу тревогой.
// fn отдаёт, над чем действие (target) и подробности для журнала.
func (c *Core) asAdmin(ctx context.Context, actor Actor, p Perm, action string,
	fn func(tx Tx, a Admin, now time.Time) (string, map[string]string, error)) error {
	if !actor.valid() {
		return ErrForbidden
	}
	if actor.key != 0 {
		c.deny(ctx, actor, action) // ключ чтения ничего не меняет
		return ErrForbidden
	}
	actorTg := actor.tg
	denied := ""
	err := c.tx(ctx, func(tx Tx) error {
		denied = ""
		now := c.clock.Now()
		a, err := c.can(tx, actorTg, p)
		if err != nil {
			if refusedErr(err) {
				denied = action
			}
			return err
		}
		target, details, err := fn(tx, a, now)
		if err != nil {
			return err
		}
		return c.audit(ctx, tx, actorTg, action, target, details, now)
	})
	var r *refusal
	if errors.As(err, &r) {
		denied, err = r.action, r.err
	}
	if denied != "" {
		c.deny(ctx, actor, denied)
	}
	return err
}

// readAs проверяет право админа перед чтением или перед работой, которую нельзя делать в транзакции записи
// (разбор файла, запрос в Telegram). Проверка это чтение: транзакция записи на каждый запрос не нужна.
// Отказ пишется в журнал и уходит владельцу тревогой. Запись после readAs всё равно идёт через asAdmin.
func (c *Core) readAs(ctx context.Context, actor Actor, p Perm, action string) (Admin, error) {
	if !actor.valid() {
		return Admin{}, ErrForbidden
	}
	if actor.key != 0 {
		return c.readAsKey(ctx, actor, p, action)
	}
	actorTg := actor.tg
	var a Admin
	var err error
	if p == PermOwner && !c.isOwner(actorTg) {
		err = ErrOwnerOnly // владелец задан окружением: строку таблицы читать незачем
	} else {
		var row Admin
		row, err = c.store.AdminByTg(ctx, actorTg)
		if a, err = c.resolveAdmin(row, err, actorTg); err == nil {
			err = permits(a, p)
		}
	}
	if refusedErr(err) {
		c.deny(ctx, actor, action)
	}
	return a, err
}

// deny пишет отказ в журнал и шлёт владельцу тревогу. Отказ ключу чтения пишется от имени владельца с номером
// ключа в target, и в тревоге стоит ключ, а не владелец.
func (c *Core) deny(ctx context.Context, actor Actor, action string) {
	now := c.clock.Now()
	who, target := itoa(actor.tg), ""
	if actor.key != 0 {
		who = readKeyTarget(actor.key)
		target = who
	}
	_ = c.tx(ctx, func(tx Tx) error {
		if err := c.audit(ctx, tx, actor.tg, "denied:"+action, target, nil, now); err != nil {
			return err
		}
		// Журнал пишет каждую попытку, а тревога по паре «админ и действие» уходит раз в час: поток запросов не завалит владельца.
		first, err := tx.AddNotice(0, "denied", who+"|"+action+"|"+now.Truncate(time.Hour).Format(time.RFC3339), now)
		if err != nil || !first {
			return err
		}
		return c.alert(tx, "admin.denied", map[string]string{"admin": who, "action": action}, now)
	})
}

// audit пишет действие админа в журнал. Зовётся в той же транзакции, что и само действие.
func (c *Core) audit(ctx context.Context, tx Tx, adminTg int64, action, target string, details map[string]string, now time.Time) error {
	return tx.AddAudit(AuditEntry{AdminTg: adminTg, Action: action, Target: target, Details: details, IP: ipOf(ctx), At: now})
}

// alert шлёт тревогу безопасности: в тему «Безопасность» и владельцу в личку. Выключить её нельзя,
// поэтому ни одной настройки для неё нет.
func (c *Core) alert(tx Tx, key string, vars map[string]string, now time.Time) error {
	n := AdminTask{Topic: TopicSecurity, Key: key, Vars: vars}
	if err := enqueueAdmin(tx, n, now); err != nil {
		return err
	}
	return enqueueOwner(tx, n, now)
}

// Admins отдаёт список помощников. Видит его только владелец.
func (c *Core) Admins(ctx context.Context, actor Actor) ([]Admin, error) {
	if _, err := c.readAs(ctx, actor, PermOwner, "admins.list"); err != nil {
		return nil, err
	}
	return c.store.Admins(ctx)
}

// allows говорит без записи в журнал, есть ли у админа право p. Им выбирают ответ, а не пускают к действию:
// пускают только asAdmin и readAs.
func (c *Core) allows(ctx context.Context, actor Actor, p Perm) bool {
	if actor.key != 0 {
		return false
	}
	ok := false
	_ = c.store.Tx(ctx, func(tx Tx) error {
		_, err := c.can(tx, actor.tg, p)
		ok = err == nil
		return nil
	})
	return ok
}
