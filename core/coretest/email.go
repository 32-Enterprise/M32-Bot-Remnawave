package coretest

import (
	"context"
	"maps"
	"time"

	"github.com/bini69-oi/worker/core"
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

func (t *tx) LatestEmailCode(email, purpose string, userID int64) (core.EmailCode, error) {
	var last core.EmailCode
	for _, c := range t.st.mail.codes {
		if c.Email == email && c.Purpose == purpose && c.UserID == userID && c.ID > last.ID {
			last = c
		}
	}
	if last.ID == 0 {
		return last, core.ErrNotFound
	}
	return last, nil
}

func (t *tx) SaveEmailCode(c core.EmailCode) error {
	if _, ok := t.st.mail.codes[c.ID]; !ok {
		return core.ErrNotFound
	}
	t.st.mail.codes[c.ID] = c
	return nil
}

func (t *tx) CloseEmailCodes(email, purpose string, userID int64, at time.Time) error {
	for id, c := range t.st.mail.codes {
		if c.Email == email && c.Purpose == purpose && c.UserID == userID && c.UsedAt.IsZero() {
			c.UsedAt = at
			t.st.mail.codes[id] = c
		}
	}
	return nil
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
