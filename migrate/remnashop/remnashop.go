// Package remnashop читает бэкап бота remnashop (db_backup_*.sql, pg_dump plain) в набор для переезда.
package remnashop

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/migrate/field"
	"github.com/32-Enterprise/worker/migrate/pgdump"
)

var tables = []string{"users", "subscriptions", "promocodes", "promocode_activations", "referrals", "transactions"}

// ErrNoUsers: в дампе нет ни одного абонента, скорее всего это дамп другого бота.
var ErrNoUsers = errors.New("в дампе нет абонентов: таблица users пуста или не найдена, это точно бэкап remnashop?")

// Read читает дамп remnashop. Плохие строки пропускаются с предупреждением, ошибка только у самого дампа.
func Read(r io.Reader, lim pgdump.Limits) (core.MigBundle, error) {
	bl := &builder{b: core.MigBundle{Source: core.MigRemnashop}, current: map[int64]int64{}, paid: map[int64]bool{},
		promos: map[int64]int{}}
	rd := pgdump.NewReader(r, lim, tables...)
	for {
		row, err := rd.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return core.MigBundle{}, err
		}
		vals := map[string]any{}
		for _, c := range row.Columns() {
			if v, ok := row.Get(c); ok {
				vals[c] = v
			}
		}
		bl.add(row.Table, vals)
	}
	return bl.finish()
}

// builder собирает набор из таблиц в любом порядке, связи разрешает finish.
type builder struct {
	b       core.MigBundle
	current map[int64]int64 // абонент → его текущая подписка
	paid    map[int64]bool  // абоненты с оплатой
	promos  map[int64]int   // id промокода → номер в b.Promos
	acts    []act
	refs    []ref
	points  int // абонентов с баллами
}

type act struct{ ref, promo, user int64 }

type ref struct{ ref, referrer, referred int64 }

func (bl *builder) add(table string, vals map[string]any) {
	r := field.NewRec(table, vals, &bl.b.Warnings)
	var ok bool
	if r.Ref, ok = r.ID("id"); !ok {
		return
	}
	switch table {
	case "users":
		bl.user(r)
	case "subscriptions":
		bl.sub(r)
	case "promocodes":
		bl.promo(r)
	case "promocode_activations":
		if p, u, ok := pair(r, "promocode_id", "user_id"); ok {
			bl.acts = append(bl.acts, act{r.Ref, p, u})
		}
	case "referrals":
		if lvl := r.Str("level", 16); lvl != "" && lvl != "FIRST" {
			r.Warn("level: связь не первого уровня не переносится")
			return
		}
		if a, b, ok := pair(r, "referrer_id", "referred_id"); ok {
			bl.refs = append(bl.refs, ref{r.Ref, a, b})
		}
	case "transactions":
		if r.Str("status", 32) == "COMPLETED" && !r.Bool("is_test", false) {
			if u, ok := r.ID("user_id"); ok {
				bl.paid[u] = true
			}
		}
	}
}

func pair(r *field.Rec, a, b string) (int64, int64, bool) {
	x, ok := r.ID(a)
	if !ok {
		return 0, 0, false
	}
	y, ok := r.ID(b)
	return x, y, ok
}

func (bl *builder) user(r *field.Rec) {
	u := core.MigUser{Ref: r.Ref, Email: r.Str("email", 255), EmailVerified: r.Bool("is_email_verified", false),
		Username: strings.TrimPrefix(r.Str("username", 255), "@"), Lang: field.Lang(r.Str("language", 16)),
		Banned: r.Bool("is_blocked", false), TrialUsed: !r.Bool("is_trial_available", true), NoBalance: true}
	name, cut := field.Cut(r.Str("name", 1024), 128)
	if cut {
		r.Warn("name: имя длиннее 128 символов, обрезано")
	}
	u.Name = name
	if r.Has("telegram_id") {
		if n, err := r.Int("telegram_id"); err != nil || n <= 0 {
			r.Warn("telegram_id: не положительное целое, абонент без Telegram")
		} else {
			u.TgID = n
		}
	}
	var err error
	if u.CreatedAt, err = r.Time("created_at"); err != nil {
		r.Warn("%v: дата регистрации не перенесена", err)
	}
	if pts, err := r.Int("points"); err != nil || pts != 0 {
		bl.points++
	}
	if r.Has("current_subscription_id") {
		if id, ok := r.ID("current_subscription_id"); ok {
			bl.current[u.Ref] = id
		}
	}
	bl.b.Users = append(bl.b.Users, u)
}

// finish разрешает связи: текущая подписка, оплата, рефералы, использования промокодов.
func (bl *builder) finish() (core.MigBundle, error) {
	if len(bl.b.Users) == 0 {
		return core.MigBundle{}, ErrNoUsers
	}
	users := map[int64]*core.MigUser{}
	for i := range bl.b.Users {
		u := &bl.b.Users[i]
		users[u.Ref] = u
		u.Paid = bl.paid[u.Ref]
	}
	for i := range bl.b.Subs {
		s := &bl.b.Subs[i]
		s.Current = bl.current[s.UserRef] == s.Ref
		if u := users[s.UserRef]; u != nil && s.Trial {
			u.TrialUsed = true
		}
	}
	for _, x := range bl.refs {
		warn := ""
		switch u := users[x.referred]; {
		case u == nil:
			warn = "приглашённого нет в дампе, связь не перенесена"
		case x.referrer == x.referred:
			warn = "абонент пригласил сам себя, связь не перенесена"
		default:
			u.ReferrerRef = x.referrer
		}
		if warn != "" {
			bl.warn("referrals", x.ref, warn)
		}
	}
	for _, a := range bl.acts {
		i, ok := bl.promos[a.promo]
		if !ok {
			bl.warn("promocode_activations", a.ref, "промокода нет в дампе, использование пропущено")
			continue
		}
		bl.b.Promos[i].Uses++
		bl.b.PromoUses = append(bl.b.PromoUses, core.MigPromoUse{Code: bl.b.Promos[i].Code, UserRef: a.user})
	}
	if bl.points > 0 {
		bl.warn("users", 0, fmt.Sprintf("баллы remnashop не переносятся: их цена в рублях неизвестна; баллы были у %d абонентов", bl.points))
	}
	field.Sort(&bl.b)
	return bl.b, nil
}

func (bl *builder) warn(table string, ref int64, reason string) {
	bl.b.Warnings = append(bl.b.Warnings, core.MigWarning{Table: table, Ref: ref, Reason: reason})
}
