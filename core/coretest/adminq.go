package coretest

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// userRows собирает строки поиска из состояния: абонент и его подписка.
func (st *state) userRows() []core.UserRow {
	var out []core.UserRow
	for _, u := range st.users {
		row := core.UserRow{User: u}
		for _, sub := range st.subs {
			if sub.UserID == u.ID {
				row.HasSub, row.SubStatus, row.Trial, row.ExpiresAt = true, sub.Status, sub.Trial, sub.ExpiresAt
			}
		}
		out = append(out, row)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].User.ID > out[j].User.ID })
	return out
}

func (s *Store) FindUsers(_ context.Context, q core.UserQuery, now time.Time, limit int) ([]core.UserRow, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []core.UserRow
	for _, r := range s.st.userRows() {
		u := r.User
		if len(out) >= limit || (q.After > 0 && u.ID >= q.After) {
			continue
		}
		byID := q.TgID != 0 || q.RefCode != "" || q.Email != ""
		if byID && !((q.TgID != 0 && u.TgID == q.TgID) || (q.RefCode != "" && u.RefCode == q.RefCode) || (q.Email != "" && u.Email == q.Email)) {
			continue
		}
		if q.UsernamePrefix != "" && !strings.HasPrefix(strings.ToLower(u.Username), strings.ToLower(q.UsernamePrefix)) {
			continue
		}
		if r.Matches(q.Filter, now) {
			out = append(out, r)
		}
	}
	return out, nil
}

func (s *Store) AuditLog(_ context.Context, f core.AuditFilter, limit int) ([]core.AuditRow, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []core.AuditRow
	for i := len(s.st.audit) - 1; i >= 0 && len(out) < limit; i-- {
		a, id := s.st.audit[i], int64(i+1)
		switch {
		case f.After > 0 && id >= f.After, f.AdminTg != 0 && a.AdminTg != f.AdminTg,
			f.Action != "" && a.Action != f.Action, f.Target != "" && a.Target != f.Target,
			!f.From.IsZero() && a.At.Before(f.From), !f.To.IsZero() && !a.At.Before(f.To):
			continue
		}
		out = append(out, core.AuditRow{ID: id, AuditEntry: a})
	}
	return out, nil
}

func (s *Store) ConfirmsBy(_ context.Context, byTg int64, since time.Time) ([]core.Confirm, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []core.Confirm
	for _, cf := range s.st.confirms {
		// Как в SQLite: время хранится секундами.
		if cf.By == byTg && cf.CreatedAt.Unix() >= since.Unix() {
			out = append(out, cf)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	return out, nil
}

func (s *Store) UserPayments(_ context.Context, userID int64, limit int) ([]core.Payment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []core.Payment
	for _, p := range s.st.pays {
		if p.UserID == userID {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	return out[:min(len(out), limit)], nil
}

func (s *Store) Payments(_ context.Context, f core.PaymentFilter, limit int) ([]core.PaymentRow, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// Как в SQLite: строки после строки курсора по времени платежа в секундах и id, время курсора без AfterAt
	// берётся у платежа After, а нет такого платежа: строк нет.
	at := f.AfterAt.Unix()
	if f.After > 0 && f.AfterAt.IsZero() {
		p, ok := s.st.pays[f.After]
		if !ok {
			return nil, nil
		}
		at = p.PayTime().Unix()
	}
	var out []core.PaymentRow
	for _, p := range s.payments(f) {
		if len(out) >= limit {
			break
		}
		if t := p.PayTime().Unix(); f.After > 0 && (t > at || t == at && p.ID >= f.After) {
			continue
		}
		u := s.st.users[p.UserID]
		out = append(out, core.PaymentRow{Payment: p, Username: u.Username, TgID: u.TgID})
	}
	return out, nil
}

func (s *Store) PaymentTotal(_ context.Context, f core.PaymentFilter) (core.PayTotal, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var t core.PayTotal
	for _, p := range s.payments(f) {
		t.Count++
		t.Amount += p.Amount
	}
	return t, nil
}

// payments это платежи фильтра без курсора, как в SQLite: даты и порядок по времени платежа в секундах, новые
// первыми, при равном времени больший id первым. Блокировку держит вызывающий.
func (s *Store) payments(f core.PaymentFilter) []core.Payment {
	var out []core.Payment
	for _, p := range s.st.pays {
		at := p.PayTime().Unix()
		switch {
		case f.ID > 0 && p.ID != f.ID, f.Status != "" && p.Status != f.Status, f.Gateway != "" && p.Gateway != f.Gateway,
			!f.From.IsZero() && at < f.From.Unix(), !f.To.IsZero() && at >= f.To.Unix():
			continue
		}
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i].PayTime().Unix(), out[j].PayTime().Unix()
		return a > b || a == b && out[i].ID > out[j].ID
	})
	return out
}

func (s *Store) PromoList(_ context.Context, after int64, limit int) ([]core.Promo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var all []core.Promo
	for _, p := range s.st.promos {
		if after == 0 || p.ID < after {
			all = append(all, p)
		}
	}
	sort.Slice(all, func(i, j int) bool { return all[i].ID > all[j].ID })
	return all[:min(len(all), limit)], nil
}

func (s *Store) PromoByID(_ context.Context, id int64) (core.Promo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.st.promos[id]
	if !ok {
		return p, core.ErrNotFound
	}
	return p, nil
}

func (s *Store) GatewayStats(_ context.Context) (map[string]core.GatewayStat, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[string]core.GatewayStat{}
	for _, p := range s.st.pays {
		st := out[p.Gateway]
		switch p.Status {
		case core.PayPaid:
			if p.PaidAt.After(st.LastPaidAt) {
				st.LastPaidAt = p.PaidAt
			}
		case core.PayPending:
			st.Pending++
		}
		out[p.Gateway] = st
	}
	return out, nil
}

func (s *Store) StatsData(_ context.Context, q core.StatsQuery) (core.StatsData, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	d := core.StatsData{Paid: map[int64]map[string]int64{}, Refunded: map[int64]map[string]int64{}}
	in := func(t time.Time) bool { return !t.Before(q.From) && t.Before(q.To) }
	slot := func(t time.Time) int64 { // смещение части периода, в которую попал момент, как в SQLite
		off := 0
		for _, z := range q.Zones {
			if !t.Before(z.From) {
				off = z.OffsetSec
			}
		}
		return (t.Unix() + int64(off)) / q.SlotSec()
	}
	add := func(m map[int64]map[string]int64, t time.Time, gw string, v int64) {
		if m[slot(t)] == nil {
			m[slot(t)] = map[string]int64{}
		}
		m[slot(t)][gw] += v
	}
	firstPaid := map[int64]time.Time{}
	for _, p := range s.st.pays {
		if p.Status != core.PayPaid && p.Status != core.PayRefunded {
			continue
		}
		if in(p.PaidAt) {
			add(d.Paid, p.PaidAt, p.Gateway, p.Amount)
			d.PaidCount++
		}
		if first, ok := firstPaid[p.UserID]; !ok || p.PaidAt.Before(first) {
			firstPaid[p.UserID] = p.PaidAt
		}
		for _, r := range refundsOf(p) {
			if in(r.at) {
				add(d.Refunded, r.at, p.Gateway, r.back)
			}
		}
	}
	for _, t := range firstPaid {
		if in(t) {
			d.FirstPaid++
		}
	}
	for _, u := range s.st.users {
		if in(u.CreatedAt) && !s.broughtWithSub(u) {
			d.NewUsers++
		}
	}
	for _, sub := range s.st.subs {
		if u := s.st.users[sub.UserID]; tookTrial(u, sub) && in(sub.CreatedAt) {
			d.Trials++
			if s.paidAfter(u.ID, sub.CreatedAt, q.To) {
				d.TrialsPaid++
			}
		}
		if !sub.CreatedAt.After(q.At) && sub.ExpiresAt.After(q.At) && (sub.Status == core.SubActive || !sub.ExpiresAt.After(q.Now)) {
			d.ActiveSubs++
		}
	}
	st := s.stuck(q.StuckBefore)
	d.StuckTasks, d.StuckUsers = st.Tasks, st.Users
	return d, nil
}

// migrated говорит, что подписка перенесена из панели или из другого бота, как migratedSub в SQLite: отметка переноса
// или снимок лимитов панели, он остаётся и после покупки тарифа.
func migrated(sub core.Subscription) bool {
	return sub.Imported || sub.Own.Reset != ""
}

// tookTrial говорит, что в этой подписке абонент взял пробный, как trialSub в SQLite: пробный взят, а подписка
// не перенесена.
func tookTrial(u core.User, sub core.Subscription) bool {
	return u.TrialUsed && !migrated(sub)
}

// broughtWithSub говорит, что абонента завёл перенос без даты регистрации в источнике, как newUser в SQLite: его
// перенесённая подписка заведена не позже него. Время секундами, как в SQLite.
func (s *Store) broughtWithSub(u core.User) bool {
	for _, sub := range s.st.subs {
		if sub.UserID == u.ID && migrated(sub) && sub.CreatedAt.Unix() <= u.CreatedAt.Unix() {
			return true
		}
	}
	return false
}

// paidAfter говорит, есть ли у абонента оплата (и позже возвращённая) позже after и до to. Время секундами,
// как в SQLite: оплата в ту же секунду, что и after, не считается.
func (s *Store) paidAfter(userID int64, after, to time.Time) bool {
	for _, p := range s.st.pays {
		if p.UserID == userID && (p.Status == core.PayPaid || p.Status == core.PayRefunded) &&
			p.PaidAt.Unix() > after.Unix() && p.PaidAt.Unix() < to.Unix() {
			return true
		}
	}
	return false
}

// refund это возврат по платежу: когда и сколько, копейки.
type refund struct {
	at   time.Time
	back int64
}

// refundsOf отдаёт возвраты зачисленного платежа, как refundRows в SQLite. Возврат остатка (сумма платежа без
// частичных возвратов) идёт в день возврата, у старой записи без времени возврата в день оплаты. Частичные возвраты
// (их сумма) идут в день последнего из них, а если оплату зачислили позже, в день оплаты.
func refundsOf(p core.Payment) []refund {
	if p.PaidAt.IsZero() || (p.Status != core.PayPaid && p.Status != core.PayRefunded) {
		return nil
	}
	var out []refund
	if p.Status == core.PayRefunded {
		at := p.RefundedAt
		if at.IsZero() {
			at = p.PaidAt
		}
		out = append(out, refund{at, p.Amount - p.PartRefunded})
	}
	if p.PartRefunded > 0 {
		at := p.PartRefundedAt
		if p.PaidAt.After(at) {
			at = p.PaidAt
		}
		out = append(out, refund{at, p.PartRefunded})
	}
	return out
}

func (t *tx) PromoByID(id int64) (core.Promo, error) {
	p, ok := t.st.promos[id]
	if !ok {
		return p, core.ErrNotFound
	}
	return p, nil
}

func (s *Store) AdminByTg(_ context.Context, tgID int64) (core.Admin, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return (&tx{st: s.st}).Admin(tgID)
}

func (s *Store) AdminSession(_ context.Context, tokenHash []byte) (core.Session, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return (&tx{st: s.st}).Session(tokenHash)
}

// Строки настроек и текстов в памяти: настоящие кэши держат настройки и тексты, здесь то, что записала транзакция.
func (t *tx) SaveSetting(key, value string, _ time.Time) error { t.st.kv["s:"+key] = value; return nil }
func (t *tx) DeleteSetting(key string) error                   { delete(t.st.kv, "s:"+key); return nil }
func (t *tx) SaveText(key, lang, value string, _ time.Time) error {
	t.st.kv["t:"+key+"|"+lang] = value
	return nil
}
func (t *tx) DeleteText(key, lang string) error { delete(t.st.kv, "t:"+key+"|"+lang); return nil }

// StoredSetting отдаёт строку настройки, записанную транзакцией ядра, для проверок в тестах.
func (s *Store) StoredSetting(key string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.st.kv["s:"+key]
	return v, ok
}

// StoredText отдаёт правку текста, записанную транзакцией ядра, для проверок в тестах.
func (s *Store) StoredText(key, lang string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.st.kv["t:"+key+"|"+lang]
	return v, ok
}
