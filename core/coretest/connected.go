package coretest

import (
	"context"
	"maps"
	"slices"
	"time"

	"github.com/32-Enterprise/worker/core"
)

func (s *Store) ConnectedCandidates(_ context.Context, since, now time.Time, limit int) ([]core.ConnectedCandidate, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []core.ConnectedCandidate
	for _, id := range slices.Backward(slices.Sorted(maps.Keys(s.st.users))) {
		u := s.st.users[id]
		if _, ok := s.st.connected[id]; ok {
			continue
		}
		for _, sub := range s.st.subs {
			live := sub.Status == core.SubActive && sub.ExpiresAt.Unix() > now.Unix()
			if sub.UserID == id && sub.PanelUUID != "" && (live || u.CreatedAt.Unix() >= since.Unix()) {
				out = append(out, core.ConnectedCandidate{UserID: id, Ref: sub.PanelUUID})
				break
			}
		}
		if len(out) == limit {
			break
		}
	}
	return out, nil
}

func (t *tx) SetConnected(userID int64, at time.Time) error {
	if _, ok := t.st.users[userID]; !ok {
		return core.ErrNotFound
	}
	if t.st.connected == nil {
		t.st.connected = map[int64]time.Time{}
	}
	if _, ok := t.st.connected[userID]; !ok {
		t.st.connected[userID] = at.Truncate(time.Second)
	}
	return nil
}

// Connected отдаёт запомненное первое подключение абонента: нулевое время, если его нет. Для тестов.
func (s *Store) Connected(userID int64) time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.st.connected[userID]
}
