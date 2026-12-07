package coretest

import (
	"context"
	"encoding/json"
	"sort"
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

func (s *Store) WaitingRequests(_ context.Context, now time.Time) ([]core.Confirm, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []core.Confirm
	for _, cf := range s.st.confirms {
		// Как в SQLite: время хранится секундами.
		if cf.By > 0 && cf.Answer == "" && cf.ExpiresAt.Unix() > now.Unix() {
			out = append(out, cf)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (s *Store) ChatBound(_ context.Context) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.st.chat != nil && s.st.chat.ChatID != 0, nil
}

func (s *Store) Stuck(_ context.Context, before time.Time) (core.Stuck, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.stuck(before), nil
}

// stuck считает зависшие задачи и их абонентов. Блокировку держит вызывающий.
func (s *Store) stuck(before time.Time) core.Stuck {
	var st core.Stuck
	users := map[int64]bool{}
	for _, r := range s.st.tasks {
		if r.done || r.Kind == core.KindNotifyAdmin || r.Kind == core.KindNotifyOwner || !r.CreatedAt.Before(before) {
			continue
		}
		st.Tasks++
		if uid := s.taskUser(r.Task); uid != 0 && !users[uid] {
			users[uid] = true
			st.Users = append(st.Users, uid)
		}
	}
	// Как в SQLite: двадцать абонентов с меньшими номерами.
	sort.Slice(st.Users, func(i, j int) bool { return st.Users[i] < st.Users[j] })
	if len(st.Users) > 20 {
		st.Users = st.Users[:20]
	}
	return st
}

// taskUser находит абонента задачи очереди, как SQLite: у синхронизации и действия с панелью по подписке,
// у уведомления, письма, подтверждения и отмены автоплатежа звёздами по полю user_id (у подтверждения его нет).
func (s *Store) taskUser(t core.Task) int64 {
	switch t.Kind {
	case core.KindPanelSync, core.KindPanelOp:
		var p struct {
			SubID int64 `json:"sub_id"`
		}
		if json.Unmarshal(t.Payload, &p) == nil {
			return s.st.subs[p.SubID].UserID
		}
	case core.KindNotifyUser, core.KindNotifyConfirm, core.KindMail, core.KindStarsCancel:
		var p struct {
			UserID int64 `json:"user_id"`
		}
		if json.Unmarshal(t.Payload, &p) == nil {
			return p.UserID
		}
	}
	return 0
}
