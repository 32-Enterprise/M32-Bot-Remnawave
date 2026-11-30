package bedolaga

import (
	"errors"
	"strings"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/migrate/field"
)

// Таблицы Bedolaga, которые нужны переезду.
var tables = []string{"users", "subscriptions", "promocodes", "promocode_uses"}

// ErrNoUsers: в бэкапе нет ни одного абонента, скорее всего это бэкап другого бота.
var ErrNoUsers = errors.New("в бэкапе нет абонентов: таблица users пуста или не найдена, это точно бэкап Bedolaga?")

// builder собирает набор из строк таблиц в любом порядке: pg_dump пишет таблицы по алфавиту, поэтому подписки
// и использования промокодов приходят раньше абонентов и промокодов. Связи разрешаются в finish. Один код
// на все три формата Bedolaga: читатель отдаёт строку как колонка → значение.
type builder struct {
	b       core.MigBundle
	oldUUID map[int64]string // users.remnawave_uuid: устарело, запас для подписки без своего UUID
	promos  map[int64]string // id промокода → код
	uses    []use
}

type use struct{ ref, promo, user int64 }

func newBuilder() *builder {
	return &builder{b: core.MigBundle{Source: core.MigBedolaga}, oldUUID: map[int64]string{}, promos: map[int64]string{}}
}

// add разбирает строку таблицы. Плохая строка не останавливает чтение: она пропускается с предупреждением.
func (bl *builder) add(table string, vals map[string]any) {
	r := field.NewRec(table, vals, &bl.b.Warnings)
	switch table {
	case "users":
		bl.user(r)
	case "subscriptions":
		bl.sub(r)
	case "promocodes":
		bl.promo(r)
	case "promocode_uses":
		bl.use(r)
	}
}

func (bl *builder) user(r *field.Rec) {
	var ok bool
	if r.Ref, ok = r.ID("id"); !ok {
		return
	}
	u := core.MigUser{Ref: r.Ref, Email: r.Str("email", 255), EmailVerified: r.Bool("email_verified", false),
		Username: strings.TrimPrefix(r.Str("username", 255), "@"), Lang: field.Lang(r.Str("language", 16)),
		Paid: r.Bool("has_had_paid_subscription", false) || r.Bool("has_made_first_topup", false)}
	bal, err := r.Int("balance_kopeks")
	if err != nil {
		r.Warn("%v: баланс не целое число копеек, абонент пропущен", err)
		return
	}
	u.Balance = bal
	u.TgID = tgID(r)
	name, cut := field.Cut(strings.TrimSpace(r.Str("first_name", 255)+" "+r.Str("last_name", 255)), 128)
	if cut {
		r.Warn("first_name, last_name: имя длиннее 128 символов, обрезано")
	}
	u.Name = name
	switch st := strings.ToLower(r.Str("status", 32)); st {
	case "blocked":
		u.Banned = true
	case "deleted":
		u.Deleted = true
	case "", "active":
	default:
		r.Warn("status: неизвестный статус абонента, считается активным")
	}
	if u.CreatedAt, err = r.Time("created_at"); err != nil {
		r.Warn("%v: дата регистрации не перенесена", err)
	}
	if u.ReferrerRef, err = r.Int("referred_by_id"); err != nil || u.ReferrerRef < 0 {
		r.Warn("referred_by_id: не id абонента, пригласивший не перенесён")
		u.ReferrerRef = 0
	}
	if s := r.Str("remnawave_uuid", 64); s != "" {
		if id, ok := field.UUID(s); ok {
			bl.oldUUID[u.Ref] = id
		}
	}
	bl.b.Users = append(bl.b.Users, u)
}

// tgID читает Telegram ID. Нет его у входа по почте; не положительное число считается отсутствующим.
func tgID(r *field.Rec) int64 {
	if !r.Has("telegram_id") {
		return 0
	}
	n, err := r.Int("telegram_id")
	if err != nil || n <= 0 {
		r.Warn("telegram_id: не положительное целое, абонент без Telegram")
		return 0
	}
	return n
}

func (bl *builder) use(r *field.Rec) {
	var ok bool
	if r.Ref, ok = r.ID("id"); !ok {
		return
	}
	promo, ok := r.ID("promocode_id")
	if !ok {
		return
	}
	user, ok := r.ID("user_id")
	if !ok {
		return
	}
	bl.uses = append(bl.uses, use{r.Ref, promo, user})
}

// finish разрешает связи и упорядочивает набор по исходным id, чтобы итог не зависел от формата бэкапа.
func (bl *builder) finish() (core.MigBundle, error) {
	if len(bl.b.Users) == 0 {
		return core.MigBundle{}, ErrNoUsers
	}
	trial := map[int64]bool{}
	for i := range bl.b.Subs {
		s := &bl.b.Subs[i]
		trial[s.UserRef] = trial[s.UserRef] || s.Trial
		if s.PanelUUID == "" {
			s.PanelUUID = bl.oldUUID[s.UserRef]
		}
	}
	for i := range bl.b.Users {
		bl.b.Users[i].TrialUsed = trial[bl.b.Users[i].Ref]
	}
	for _, u := range bl.uses {
		code, ok := bl.promos[u.promo]
		if !ok {
			bl.b.Warnings = append(bl.b.Warnings, core.MigWarning{Table: "promocode_uses", Ref: u.ref,
				Reason: "промокода нет в бэкапе, использование пропущено"})
			continue
		}
		bl.b.PromoUses = append(bl.b.PromoUses, core.MigPromoUse{Code: code, UserRef: u.user})
	}
	field.Sort(&bl.b)
	return bl.b, nil
}
