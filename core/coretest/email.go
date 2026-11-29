package coretest

import (
	"context"
	"maps"
	"sort"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// emailState это коды из писем.
type emailState struct {
	codes map[int64]core.EmailCode
}

func (e emailState) clone() emailState { return emailState{codes: maps.Clone(e.codes)} }

func (t *tx) CreateEmailCode(c core.EmailCode) (int64, error) {
	if t.st.mail.codes == nil {
		t.st.mail.codes = map[int64]core.EmailCode{}
	}
	c.ID = t.st.id()
	t.st.mail.codes[c.ID] = c
	return c.ID, nil
}

func (t *tx) LiveEmailCodes(email, purpose string, userID int64, now time.Time) ([]core.EmailCode, error) {
	var out []core.EmailCode
	for _, c := range t.st.mail.codes {
		if c.Email == email && c.Purpose == purpose && c.UserID == userID && c.Live(now) {
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (t *tx) SaveEmailCode(c core.EmailCode) error {
	if _, ok := t.st.mail.codes[c.ID]; !ok {
		return core.ErrNotFound
	}
	t.st.mail.codes[c.ID] = c
	return nil
}

func (t *tx) SeenIP(userID int64, ip string) (bool, error) {
	if ip == "" {
		return false, nil
	}
	for _, s := range t.st.cab.sessions {
		if s.UserID == userID && s.IP == ip {
			return true, nil
		}
	}
	return false, nil
}

func (s *Store) EmailCode(_ context.Context, id int64) (core.EmailCode, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.st.mail.codes[id]
	if !ok {
		return c, core.ErrNotFound
	}
	return c, nil
}

// linkState это ссылки привязки Telegram, журнал связываний и согласия на автоплатёж.
type linkState struct {
	tgLinks map[int64]core.TgLink
	log     []core.AccountLink
	consent map[int64]bool
}

func (l linkState) clone() linkState {
	return linkState{tgLinks: maps.Clone(l.tgLinks), log: append([]core.AccountLink(nil), l.log...), consent: maps.Clone(l.consent)}
}

// AccountLinks отдаёт журнал связываний: тесты проверяют, что связывание записано.
func (s *Store) AccountLinks() []core.AccountLink {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]core.AccountLink(nil), s.st.link.log...)
}

func (t *tx) SetUserEmail(userID int64, email string, verifiedAt time.Time) error {
	u, ok := t.st.users[userID]
	if !ok {
		return core.ErrNotFound
	}
	if other, err := t.UserByEmail(email); err == nil && other.ID != userID {
		return core.ErrDuplicate
	}
	u.Email, u.EmailVerifiedAt = email, verifiedAt
	t.st.users[userID] = u
	return nil
}

func (t *tx) SetUserTg(userID, tgID int64, username string) error {
	u, ok := t.st.users[userID]
	if !ok {
		return core.ErrNotFound
	}
	if other, err := t.UserByTg(tgID); err == nil && other.ID != userID {
		return core.ErrDuplicate
	}
	u.TgID, u.Username, u.UnreachableAt, u.ScreenMsgID = tgID, username, time.Time{}, 0
	t.st.users[userID] = u
	return nil
}

func (t *tx) UserFootprint(userID int64) (core.Footprint, error) {
	u, ok := t.st.users[userID]
	if !ok {
		return core.Footprint{}, core.ErrNotFound
	}
	f := core.Footprint{Balance: u.Balance}
	for _, e := range t.st.ledger {
		if e.UserID == userID {
			f.Ledger++
		}
	}
	for _, s := range t.st.subs {
		if s.UserID == userID {
			f.Subs++
		}
	}
	for _, p := range t.st.pays {
		if p.UserID == userID {
			f.Payments++
		}
	}
	for _, g := range t.st.grow.gifts {
		if g.BuyerID == userID || g.ClaimedBy == userID {
			f.Gifts++
		}
	}
	for _, o := range t.st.users {
		if o.ReferrerID == userID {
			f.Invited++
		}
	}
	return f, nil
}

func (t *tx) AbsorbUser(into, from int64) error {
	src, ok := t.st.users[from]
	if !ok {
		return core.ErrNotFound
	}
	dst, ok := t.st.users[into]
	if !ok {
		return core.ErrNotFound
	}
	for id, u := range t.st.users {
		if u.ReferrerID == from && id != into {
			u.ReferrerID = into
			t.st.users[id] = u
		}
	}
	if dst.ReferrerID == 0 && src.ReferrerID != 0 && src.ReferrerID != into {
		dst.ReferrerID = src.ReferrerID
	}
	dst.TrialUsed = dst.TrialUsed || src.TrialUsed
	t.st.users[into] = dst
	for k := range t.st.promoUses {
		if k[1] == from {
			t.st.promoUses[[2]int64{k[0], into}] = true
			delete(t.st.promoUses, k)
		}
	}
	for k, r := range t.st.support {
		if r.user == from {
			r.user = into
			t.st.support[k] = r
		}
	}
	for i, l := range t.st.link.log {
		if l.UserID == from {
			t.st.link.log[i].UserID = into
		}
	}
	for k, s := range t.st.cab.sessions {
		if s.UserID == from {
			delete(t.st.cab.sessions, k)
		}
	}
	delete(t.st.carts, from)
	for id, c := range t.st.mail.codes {
		if c.UserID == from {
			delete(t.st.mail.codes, id)
		}
	}
	for id, l := range t.st.link.tgLinks {
		if l.UserID == from {
			delete(t.st.link.tgLinks, id)
		}
	}
	delete(t.st.users, from)
	return nil
}

func (t *tx) AddAccountLink(l core.AccountLink) error {
	t.st.link.log = append(t.st.link.log, l)
	return nil
}

func (t *tx) CreateTgLink(l core.TgLink) (int64, error) {
	if t.st.link.tgLinks == nil {
		t.st.link.tgLinks = map[int64]core.TgLink{}
	}
	l.ID = t.st.id()
	t.st.link.tgLinks[l.ID] = l
	return l.ID, nil
}

func (t *tx) TgLink(id int64) (core.TgLink, error) {
	l, ok := t.st.link.tgLinks[id]
	if !ok {
		return l, core.ErrNotFound
	}
	return l, nil
}

func (t *tx) TgLinkByNonce(hash []byte) (core.TgLink, error) {
	for _, l := range t.st.link.tgLinks {
		if string(l.NonceHash) == string(hash) {
			return l, nil
		}
	}
	return core.TgLink{}, core.ErrNotFound
}

func (t *tx) SaveTgLink(l core.TgLink) error {
	if _, ok := t.st.link.tgLinks[l.ID]; !ok {
		return core.ErrNotFound
	}
	t.st.link.tgLinks[l.ID] = l
	return nil
}

// GrantAutopayConsent отмечает у абонента согласие на автоплатёж без настоящих записей автоплатежа.
func (s *Store) GrantAutopayConsent(userID int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.st.link.consent == nil {
		s.st.link.consent = map[int64]bool{}
	}
	s.st.link.consent[userID] = true
}

func (t *tx) HasAutopayConsent(userID int64) (bool, error) {
	if t.st.link.consent[userID] {
		return true, nil
	}
	for _, c := range t.st.rec.consents {
		if c.UserID == userID {
			return true, nil
		}
	}
	for _, o := range t.st.rec.offers {
		if o.UserID == userID {
			return true, nil
		}
	}
	return false, nil
}

func (t *tx) CloseTgLinks(userID int64, at time.Time) error {
	for id, l := range t.st.link.tgLinks {
		if l.UserID == userID && l.UsedAt.IsZero() {
			l.UsedAt = at
			t.st.link.tgLinks[id] = l
		}
	}
	return nil
}

func (t *tx) LastAccountLink(userID int64, kind string) (core.AccountLink, error) {
	for i := len(t.st.link.log) - 1; i >= 0; i-- {
		if l := t.st.link.log[i]; l.UserID == userID && l.Kind == kind {
			return l, nil
		}
	}
	return core.AccountLink{}, core.ErrNotFound
}

func (t *tx) ClearUserTg(userID int64) error {
	u, ok := t.st.users[userID]
	if !ok {
		return core.ErrNotFound
	}
	u.TgID, u.Username, u.UnreachableAt, u.ScreenMsgID = 0, "", time.Time{}, 0
	t.st.users[userID] = u
	return nil
}
