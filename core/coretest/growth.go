package coretest

import (
	"bytes"
	"context"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// growState это подарки, кампании и то, что к ним привязано.
type growState struct {
	gifts     map[int64]core.Gift
	campaigns map[int64]core.Campaign
	pins      map[int64]int64  // абонент -> кампания
	hits      map[[2]int64]int // кампания, день -> запуски
	shorts    []shortRow       // отметки недостачи при покупке
}

type shortRow struct {
	user int64
	at   time.Time
	key  string // ключ отметки в notices
}

func (g growState) clone() growState {
	return growState{gifts: maps.Clone(g.gifts), campaigns: maps.Clone(g.campaigns), pins: maps.Clone(g.pins),
		hits: maps.Clone(g.hits), shorts: slices.Clone(g.shorts)}
}

func (t *tx) CreateGift(g core.Gift) (int64, error) {
	for _, o := range t.st.grow.gifts {
		if bytes.Equal(o.CodeHash, g.CodeHash) {
			return 0, core.ErrDuplicate
		}
	}
	if t.st.grow.gifts == nil {
		t.st.grow.gifts = map[int64]core.Gift{}
	}
	g.ID = t.st.id()
	t.st.grow.gifts[g.ID] = g
	return g.ID, nil
}

func (t *tx) GiftByHash(hash []byte) (core.Gift, error) {
	for _, g := range t.st.grow.gifts {
		if bytes.Equal(g.CodeHash, hash) {
			return g, nil
		}
	}
	return core.Gift{}, core.ErrNotFound
}

func (t *tx) GiftByID(id int64) (core.Gift, error) {
	g, ok := t.st.grow.gifts[id]
	if !ok {
		return g, core.ErrNotFound
	}
	return g, nil
}

func (t *tx) OpenGifts(buyerID int64) ([]core.Gift, error) {
	var out []core.Gift
	for _, g := range t.st.grow.gifts {
		if g.BuyerID == buyerID && g.ClaimedBy == 0 && g.RefundedAt.IsZero() {
			out = append(out, g)
		}
	}
	slices.SortFunc(out, func(a, b core.Gift) int { return int(b.ID - a.ID) })
	return out, nil
}

func (t *tx) ExtraDevicesEnded(until time.Time) ([]core.Subscription, error) {
	var out []core.Subscription
	for _, s := range t.st.subs {
		if s.Status == core.SubActive && s.ExtraDevices > 0 && !s.ExtraDevicesUntil.IsZero() && !s.ExtraDevicesUntil.After(until) {
			out = append(out, s)
		}
	}
	slices.SortFunc(out, func(a, b core.Subscription) int { return int(a.ID - b.ID) })
	return out, nil
}

func (t *tx) ClaimGiftRow(id, userID int64, at time.Time) (bool, error) {
	g, ok := t.st.grow.gifts[id]
	if !ok || g.ClaimedBy != 0 || !g.RefundedAt.IsZero() {
		return false, nil
	}
	g.ClaimedBy, g.ClaimedAt = userID, at
	t.st.grow.gifts[id] = g
	return true, nil
}

func (t *tx) RefundGiftRow(id int64, at time.Time) (bool, error) {
	g, ok := t.st.grow.gifts[id]
	if !ok || g.ClaimedBy != 0 || !g.RefundedAt.IsZero() {
		return false, nil
	}
	g.RefundedAt = at
	t.st.grow.gifts[id] = g
	return true, nil
}

func (t *tx) DueGifts(before time.Time, limit int) ([]core.Gift, error) {
	var out []core.Gift
	for _, g := range t.st.grow.gifts {
		if g.ClaimedBy == 0 && g.RefundedAt.IsZero() && !g.ExpiresAt.After(before) {
			out = append(out, g)
		}
	}
	slices.SortFunc(out, func(a, b core.Gift) int { return int(a.ID - b.ID) })
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (t *tx) PruneLimits(prefix string, before time.Time) error {
	for k, r := range t.st.limits {
		if strings.HasPrefix(k, prefix) && r.until.Before(before) {
			delete(t.st.limits, k)
		}
	}
	return nil
}

func (t *tx) SaveCampaign(c core.Campaign) (int64, error) {
	if t.st.grow.campaigns == nil {
		t.st.grow.campaigns = map[int64]core.Campaign{}
	}
	if c.ID == 0 {
		if _, err := t.CampaignByCode(c.Code); err == nil {
			return 0, core.ErrDuplicate
		}
		c.ID = t.st.id()
		t.st.grow.campaigns[c.ID] = c
		return c.ID, nil
	}
	old, ok := t.st.grow.campaigns[c.ID]
	if !ok {
		return 0, core.ErrNotFound
	}
	old.Name, old.PartnerPercent, old.Active = c.Name, c.PartnerPercent, c.Active
	t.st.grow.campaigns[c.ID] = old
	return c.ID, nil
}

func (t *tx) CampaignByCode(code string) (core.Campaign, error) {
	for _, c := range t.st.grow.campaigns {
		if strings.EqualFold(c.Code, code) {
			return c, nil
		}
	}
	return core.Campaign{}, core.ErrNotFound
}

func (t *tx) PinCampaign(userID, campaignID int64) error {
	if _, ok := t.st.users[userID]; !ok {
		return core.ErrNotFound
	}
	if _, pinned := t.st.grow.pins[userID]; pinned {
		return nil
	}
	if t.st.grow.pins == nil {
		t.st.grow.pins = map[int64]int64{}
	}
	t.st.grow.pins[userID] = campaignID
	return nil
}

func (t *tx) AddCampaignHit(campaignID, day int64) error {
	if t.st.grow.hits == nil {
		t.st.grow.hits = map[[2]int64]int{}
	}
	t.st.grow.hits[[2]int64{campaignID, day}]++
	return nil
}

// CampaignOf отдаёт кампанию, за которой закреплён абонент (0, если ни за какой). Для проверок в тестах.
func (s *Store) CampaignOf(userID int64) int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.st.grow.pins[userID]
}

func (s *Store) GiftsByBuyer(_ context.Context, buyerID int64, limit int) ([]core.Gift, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []core.Gift
	for _, g := range s.st.grow.gifts {
		if g.BuyerID == buyerID {
			out = append(out, g)
		}
	}
	slices.SortFunc(out, func(a, b core.Gift) int { return int(b.ID - a.ID) })
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (s *Store) Campaigns(_ context.Context) ([]core.Campaign, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := slices.Collect(maps.Values(s.st.grow.campaigns))
	slices.SortFunc(out, func(a, b core.Campaign) int { return int(b.ID - a.ID) })
	return out, nil
}

func (s *Store) UserCampaign(ctx context.Context, userID int64) (core.Campaign, error) {
	return s.CampaignByID(ctx, s.CampaignOf(userID))
}

func (s *Store) CampaignByID(_ context.Context, id int64) (core.Campaign, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.st.grow.campaigns[id]
	if !ok {
		return c, core.ErrNotFound
	}
	return c, nil
}

func (s *Store) CampaignCounts(_ context.Context, q core.CampaignQuery) (core.CampaignCounts, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var d core.CampaignCounts
	in := func(t time.Time) bool { return !t.Before(q.From) && t.Before(q.To) }
	fromDay := (q.From.Unix() + int64(q.OffsetSec)) / 86400
	toDay := (q.To.Unix() + int64(q.OffsetSec) + 86399) / 86400
	for k, n := range s.st.grow.hits {
		if k[0] == q.CampaignID && k[1] >= fromDay && k[1] < toDay {
			d.Hits += n
		}
	}
	mine := func(userID int64) bool { return s.st.grow.pins[userID] == q.CampaignID }
	for id, u := range s.st.users {
		if mine(id) && in(u.CreatedAt) {
			d.New++
		}
	}
	for _, sub := range s.st.subs {
		if u := s.st.users[sub.UserID]; mine(sub.UserID) && u.TrialUsed && in(sub.CreatedAt) {
			d.Trials++
		}
	}
	for _, p := range s.st.pays {
		if !mine(p.UserID) || (p.Status != core.PayPaid && p.Status != core.PayRefunded) {
			continue
		}
		if in(p.PaidAt) {
			d.Payments++
			d.Gross += p.Amount
		}
		if at := cmpTime(p.RefundedAt, p.PaidAt); p.Status == core.PayRefunded && in(at) {
			d.Refunded += p.Amount
		}
	}
	return d, nil
}

func (s *Store) PayFunnel(_ context.Context, from, to, now time.Time) (core.PayFunnel, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var d core.PayFunnel
	in := func(t time.Time) bool { return !t.Before(from) && t.Before(to) }
	for _, p := range s.st.pays {
		if in(p.CreatedAt) {
			d.Created++
			if p.Status == core.PayPaid || p.Status == core.PayRefunded {
				d.Paid++
			}
		}
		if at := cmpTime(p.RefundedAt, p.PaidAt); p.Status == core.PayRefunded && in(at) {
			d.Refunds++
			d.RefundSum += p.Amount
		}
	}
	for _, sh := range s.st.grow.shorts {
		if !in(sh.at) {
			continue
		}
		paid := false
		for _, p := range s.st.pays {
			if p.UserID == sh.user && (p.Status == core.PayPaid || p.Status == core.PayRefunded) &&
				!p.PaidAt.Before(sh.at) && p.PaidAt.Before(sh.at.Add(24*time.Hour)) {
				paid = true
			}
		}
		switch {
		case paid:
		case !sh.at.After(now.Add(-24 * time.Hour)):
			d.Failed++
		default:
			d.Pending++
		}
	}
	return d, nil
}

// pruneShorts удаляет отметки недостач старше before вместе с ключами в notices.
func (t *tx) pruneShorts(before time.Time) {
	keep := t.st.grow.shorts[:0:0]
	for _, sh := range t.st.grow.shorts {
		if sh.at.Before(before) {
			delete(t.st.notices, sh.key)
			continue
		}
		keep = append(keep, sh)
	}
	t.st.grow.shorts = keep
}
