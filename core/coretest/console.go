package coretest

import (
	"context"
	"time"

	"github.com/32-Enterprise/worker/core"
)

func (s *Store) PendingPays(_ context.Context, before time.Time) (core.PendingPays, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out core.PendingPays
	for _, p := range s.st.pays {
		// Как в SQLite: время хранится секундами.
		if p.Status != core.PayPending || p.CreatedAt.Unix() > before.Unix() {
			continue
		}
		out.Count++
		out.Amount += p.Amount
		if out.Oldest.IsZero() || p.CreatedAt.Before(out.Oldest) {
			out.Oldest = p.CreatedAt
		}
	}
	return out, nil
}

func (s *Store) ActiveSubs(_ context.Context, at time.Time) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, sub := range s.st.subs {
		if sub.Status == core.SubActive && sub.CreatedAt.Unix() <= at.Unix() && sub.ExpiresAt.Unix() > at.Unix() {
			n++
		}
	}
	return n, nil
}

func (s *Store) BroadcastRunning(_ context.Context) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, err := (&tx{st: s.st}).RunningBroadcast()
	return err == nil, nil
}
