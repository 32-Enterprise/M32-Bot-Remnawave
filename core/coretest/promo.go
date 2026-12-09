package coretest

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/32-Enterprise/worker/core"
)

type limitRow struct {
	count int
	until time.Time
}

func (t *tx) UserByRef(code string) (core.User, error) {
	for _, u := range t.st.users {
		if u.RefCode == code && code != "" {
			return u, nil
		}
	}
	return core.User{}, core.ErrNotFound
}

func (t *tx) Promo(code string) (core.Promo, error) {
	for _, p := range t.st.promos {
		if strings.EqualFold(p.Code, code) {
			return p, nil
		}
	}
	return core.Promo{}, core.ErrNotFound
}

func (t *tx) SavePromo(p core.Promo) (int64, error) {
	for _, old := range t.st.promos {
		if old.ID != p.ID && strings.EqualFold(old.Code, p.Code) {
			return 0, core.ErrDuplicate
		}
	}
	if p.ID == 0 {
		p.ID = t.st.id()
	} else if old, ok := t.st.promos[p.ID]; ok {
		p.Uses, p.CreatedAt = old.Uses, old.CreatedAt
	} else {
		return 0, core.ErrNotFound
	}
	t.st.promos[p.ID] = p
	return p.ID, nil
}

func (t *tx) UsePromo(promoID, userID int64, _ time.Time) error {
	key := [2]int64{promoID, userID}
	if t.st.promoUses[key] {
		return core.ErrDuplicate
	}
	p, ok := t.st.promos[promoID]
	if !ok {
		return core.ErrNotFound
	}
	if p.MaxUses > 0 && p.Uses >= p.MaxUses {
		return core.ErrPromoExhausted
	}
	p.Uses++
	t.st.promos[promoID] = p
	t.st.promoUses[key] = true
	return nil
}

func (t *tx) Limit(key string) (int, time.Time, error) {
	r := t.st.limits[key]
	return r.count, r.until, nil
}

func (t *tx) SetLimit(key string, count int, until time.Time) error {
	t.st.limits[key] = limitRow{count, until}
	return nil
}

func (s *Store) RefStats(_ context.Context, userID int64) (core.RefStats, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var st core.RefStats
	buyers := map[int64]bool{}
	for _, u := range s.st.users {
		if u.ReferrerID == userID {
			st.Invited++
			buyers[u.ID] = false
		}
	}
	for _, e := range s.st.ledger {
		if _, ok := buyers[e.UserID]; ok && e.Reason == core.ReasonBuy {
			buyers[e.UserID] = true
		}
		if e.UserID == userID && e.Reason == core.ReasonReferral && e.RefType == "ref_buy" {
			st.Earned += e.Amount
		}
	}
	for _, bought := range buyers {
		if bought {
			st.Bought++
		}
	}
	st.Days = s.refDays()[userID]
	return st, nil
}

// refDays суммирует дни из отметок ref_days «номер приглашённого:дни» по пригласившим, как запрос store.
func (s *Store) refDays() map[int64]int {
	out := map[int64]int{}
	for key := range s.st.notices {
		user, rest, _ := strings.Cut(key, "|")
		kind, ref, _ := strings.Cut(rest, "|")
		id, err := strconv.ParseInt(user, 10, 64)
		if err != nil || kind != "ref_days" {
			continue
		}
		_, days, _ := strings.Cut(ref, ":")
		n, _ := strconv.Atoi(days)
		out[id] += n
	}
	return out
}

// RefLeaders считает, как запрос store: пришло по users.referrer_id, купили по строкам buy приглашённых, деньги
// по строкам referral за покупки и подарки, дни по отметкам ref_days «номер приглашённого:дни».
func (s *Store) RefLeaders(_ context.Context, limit int) ([]core.RefLeader, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows := map[int64]*core.RefLeader{}
	buyers := map[int64]map[int64]bool{}
	for _, u := range s.st.users {
		if u.ReferrerID == 0 {
			continue
		}
		r, ok := s.st.users[u.ReferrerID]
		if !ok {
			continue
		}
		if rows[r.ID] == nil {
			rows[r.ID] = &core.RefLeader{UserID: r.ID, TgID: r.TgID, Username: r.Username, Email: r.Email}
			buyers[r.ID] = map[int64]bool{}
		}
		rows[r.ID].Invited++
	}
	for _, e := range s.st.ledger {
		if f, ok := s.st.users[e.UserID]; ok && e.Reason == core.ReasonBuy && rows[f.ReferrerID] != nil {
			buyers[f.ReferrerID][f.ID] = true
		}
		if r := rows[e.UserID]; r != nil && e.Reason == core.ReasonReferral && (e.RefType == core.RefRefBuy || e.RefType == core.RefRefGift) {
			r.Earned += e.Amount
		}
	}
	for id, n := range s.refDays() {
		if r := rows[id]; r != nil {
			r.Days = n
		}
	}
	var out []core.RefLeader
	for id, r := range rows {
		r.Bought = len(buyers[id])
		out = append(out, *r)
	}
	slices.SortFunc(out, func(a, b core.RefLeader) int {
		if a.Invited != b.Invited {
			return b.Invited - a.Invited
		}
		return int(a.UserID - b.UserID)
	})
	return out[:min(limit, len(out))], nil
}
