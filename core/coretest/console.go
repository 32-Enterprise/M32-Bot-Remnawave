package coretest

import (
	"context"
	"encoding/json"
	"sort"
	"strings"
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

func (s *Store) AnyPaid(_ context.Context) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range s.st.pays {
		if (p.Status == core.PayPaid || p.Status == core.PayRefunded) && !p.PaidAt.IsZero() {
			return true, nil
		}
	}
	return false, nil
}

func (s *Store) Stuck(_ context.Context, before time.Time) (core.Stuck, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.stuck(before), nil
}

func (s *Store) SearchUsers(_ context.Context, q core.UserSearch, limit int) ([]core.UserRow, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []core.UserRow
	for _, r := range s.st.userRows() {
		u := r.User
		if q.ID > 0 && u.ID != q.ID && u.TgID != q.ID || q.ID == 0 && !strings.HasPrefix(asciiLower(u.Username), asciiLower(q.NickPrefix)) {
			continue
		}
		out = append(out, r)
	}
	// Как в SQLite: точное совпадение ника первым, дальше новые первыми (userRows уже по убыванию номера).
	sort.SliceStable(out, func(i, j int) bool {
		return asciiLower(out[i].User.Username) == asciiLower(q.NickPrefix) && asciiLower(out[j].User.Username) != asciiLower(q.NickPrefix)
	})
	return out[:min(len(out), limit)], nil
}

func (s *Store) SearchPromos(_ context.Context, prefix string, limit int) ([]core.Promo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []core.Promo
	for _, p := range s.st.promos {
		if strings.HasPrefix(asciiLower(p.Code), asciiLower(prefix)) {
			out = append(out, p)
		}
	}
	exact := func(p core.Promo) bool { return asciiLower(p.Code) == asciiLower(prefix) }
	sort.Slice(out, func(i, j int) bool {
		if exact(out[i]) != exact(out[j]) {
			return exact(out[i])
		}
		return out[i].ID > out[j].ID
	})
	return out[:min(len(out), limit)], nil
}

// asciiLower переводит в нижний регистр только латиницу: так без учёта регистра сравнивают LIKE и NOCASE в SQLite.
func asciiLower(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' {
			return r + 'a' - 'A'
		}
		return r
	}, s)
}

// stuck считает зависшие задачи и их абонентов, всего и по видам. Блокировку держит вызывающий.
func (s *Store) stuck(before time.Time) core.Stuck {
	var st core.Stuck
	users := map[int64]bool{}
	kinds := map[string]*core.StuckKind{}
	kindUsers := map[string]map[int64]bool{}
	for _, r := range s.st.tasks {
		if r.done || r.Kind == core.KindNotifyAdmin || r.Kind == core.KindNotifyOwner || !r.CreatedAt.Before(before) {
			continue
		}
		st.Tasks++
		k := kinds[r.Kind]
		if k == nil {
			k = &core.StuckKind{Kind: r.Kind}
			kinds[r.Kind], kindUsers[r.Kind] = k, map[int64]bool{}
		}
		k.Tasks++
		uid := s.taskUser(r.Task)
		if uid == 0 {
			continue
		}
		if !users[uid] {
			users[uid] = true
			st.Users = append(st.Users, uid)
		}
		if !kindUsers[r.Kind][uid] {
			kindUsers[r.Kind][uid] = true
			k.Users = append(k.Users, uid)
		}
	}
	// Как в SQLite: виды по имени, у каждого и у всех вместе двадцать абонентов с меньшими номерами.
	st.Users = firstUsers(st.Users)
	for _, k := range kinds {
		k.Users = firstUsers(k.Users)
		st.Kinds = append(st.Kinds, *k)
	}
	sort.Slice(st.Kinds, func(i, j int) bool { return st.Kinds[i].Kind < st.Kinds[j].Kind })
	return st
}

// firstUsers это двадцать абонентов с меньшими номерами по возрастанию.
func firstUsers(ids []int64) []int64 {
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids[:min(len(ids), 20)]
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
