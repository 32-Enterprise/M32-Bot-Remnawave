package field

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Rec это строка таблицы бэкапа: колонка → значение, нет колонки или NULL значит nil. Предупреждения по строке
// уходят в общий список с таблицей и исходным id.
type Rec struct {
	Table string
	Ref   int64
	Vals  map[string]any
	warns *[]core.MigWarning
}

func NewRec(table string, vals map[string]any, warns *[]core.MigWarning) *Rec {
	return &Rec{Table: table, Vals: vals, warns: warns}
}

// Warn записывает предупреждение по строке.
func (r *Rec) Warn(format string, args ...any) {
	*r.warns = append(*r.warns, core.MigWarning{Table: r.Table, Ref: r.Ref, Reason: fmt.Sprintf(format, args...)})
}

// ID читает обязательный положительный id. Нет или не число: предупреждение, ok ложно.
func (r *Rec) ID(col string) (int64, bool) {
	n, ok, err := Int(r.Vals[col])
	if err != nil || !ok || n <= 0 {
		r.Warn("%s: нет id или не положительное целое, строка пропущена", col)
		return 0, false
	}
	return n, true
}

// Int читает целое, NULL даёт 0. Ошибку решает тот, кто читает: деньги и лимиты с ошибкой пропускают строку.
func (r *Rec) Int(col string) (int64, error) {
	n, _, err := Int(r.Vals[col])
	if err != nil {
		return 0, fmt.Errorf("%s: %w", col, err)
	}
	return n, nil
}

// PanelID читает номер пользователя панели Remnawave 3.x, NULL даёт 0. Не целое или меньше нуля: предупреждение и 0.
func (r *Rec) PanelID(col string) int64 {
	n, err := r.Int(col)
	if err != nil || n < 0 {
		r.Warn("%s: не номер пользователя панели, связь с панелью не перенесена", col)
		return 0
	}
	return n
}

// Bool читает булево, NULL даёт def. Не булево: предупреждение и def.
func (r *Rec) Bool(col string, def bool) bool {
	b, ok, err := Bool(r.Vals[col])
	if err != nil {
		r.Warn("%s: не булево, взято %v", col, def)
	}
	if !ok {
		return def
	}
	return b
}

// Str читает текст без пробелов по краям, NULL даёт пустую строку. Длиннее max: предупреждение и пусто.
func (r *Rec) Str(col string, max int) string {
	s, _ := Str(r.Vals[col])
	s = strings.TrimSpace(s)
	if _, cut := Cut(s, max); cut {
		r.Warn("%s: длиннее %d символов, не перенесено", col, max)
		return ""
	}
	return s
}

// Time читает дату, NULL даёт нулевое время.
func (r *Rec) Time(col string) (time.Time, error) {
	t, _, err := Time(r.Vals[col])
	if err != nil {
		return time.Time{}, fmt.Errorf("%s: %w", col, err)
	}
	return t, nil
}

// Has говорит, что значение есть и не NULL.
func (r *Rec) Has(col string) bool { return r.Vals[col] != nil }

// Sort упорядочивает набор по исходным id, чтобы итог не зависел от формата бэкапа и порядка таблиц в нём.
func Sort(b *core.MigBundle) {
	slices.SortStableFunc(b.Users, func(x, y core.MigUser) int { return cmp.Compare(x.Ref, y.Ref) })
	slices.SortStableFunc(b.Subs, func(x, y core.MigSub) int { return cmp.Compare(x.Ref, y.Ref) })
	slices.SortStableFunc(b.Promos, func(x, y core.MigPromo) int { return cmp.Compare(x.Ref, y.Ref) })
	slices.SortStableFunc(b.PromoUses, func(x, y core.MigPromoUse) int {
		return cmp.Or(cmp.Compare(x.Code, y.Code), cmp.Compare(x.UserRef, y.UserRef))
	})
	slices.SortStableFunc(b.Warnings, func(x, y core.MigWarning) int {
		return cmp.Or(cmp.Compare(x.Table, y.Table), cmp.Compare(x.Ref, y.Ref), cmp.Compare(x.Reason, y.Reason))
	})
}
