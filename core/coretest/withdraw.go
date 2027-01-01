package coretest

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// refEarned говорит, что строка истории заработана на друзьях: правило ядра core.RefEarnTypes, как запрос store.
func refEarned(e core.LedgerEntry) bool { return slices.Contains(core.RefEarnTypes, e.RefType) }

func (s *Store) RefMoney(_ context.Context, userID int64, heldAfter time.Time) (core.RefMoney, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return (&tx{st: s.st}).RefMoney(userID, heldAfter)
}

func (s *Store) UserWithdrawals(_ context.Context, userID int64, limit int) ([]core.Withdrawal, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []core.Withdrawal
	for _, w := range s.st.wd {
		if w.UserID == userID {
			out = append(out, w)
		}
	}
	slices.SortFunc(out, func(a, b core.Withdrawal) int { return int(b.ID - a.ID) })
	return out[:min(limit, len(out))], nil
}

func (t *tx) RefMoney(userID int64, heldAfter time.Time) (core.RefMoney, error) {
	u, ok := t.st.users[userID]
	if !ok {
		return core.RefMoney{}, core.ErrNotFound
	}
	m := core.RefMoney{Balance: u.Balance, Earned: t.st.refEarnedBy(userID)}
	for _, e := range t.st.ledger {
		// Граница по целым секундам, как created_at в базе.
		if e.UserID != userID || !refEarned(e) || e.CreatedAt.Unix() <= heldAfter.Unix() {
			continue
		}
		if net := e.Amount - t.st.refBackOfRow(e.ID); net > 0 {
			m.Held += net
			m.Holds = append(m.Holds, core.RefHold{Amount: net, At: time.Unix(e.CreatedAt.Unix(), 0).UTC()})
		}
	}
	// Ранние первыми, как ORDER BY at, id в базе: история и так идёт по номерам строк.
	slices.SortStableFunc(m.Holds, func(a, b core.RefHold) int { return a.At.Compare(b.At) })
	for _, w := range t.st.wd {
		switch {
		case w.UserID != userID:
		case w.Status == core.WithdrawPaid:
			m.Paid += w.Amount
		case w.Status == core.WithdrawOpen:
			m.Pending += w.Amount
		}
	}
	return m, nil
}

// CreateWithdrawal держит одну открытую заявку на абонента, как уникальный индекс withdrawals_open. Сумма должна
// быть больше нуля, абонент должен быть: как ограничения таблицы.
func (t *tx) CreateWithdrawal(w core.Withdrawal) (int64, error) {
	if _, ok := t.st.users[w.UserID]; !ok {
		return 0, core.ErrNotFound
	}
	if w.Amount <= 0 {
		return 0, core.ErrInvalid
	}
	if _, err := t.OpenWithdrawal(w.UserID); err == nil {
		return 0, core.ErrDuplicate
	}
	if t.st.wd == nil {
		t.st.wd = map[int64]core.Withdrawal{}
	}
	w.ID, w.Status, w.Reason, w.AdminTg, w.TakenAt, w.DecidedAt = t.st.id(), core.WithdrawOpen, "", 0, time.Time{}, time.Time{}
	w.CreatedAt = w.CreatedAt.Truncate(time.Second).UTC() // в базе время в секундах
	t.st.wd[w.ID] = w
	return w.ID, nil
}

func (t *tx) Withdrawal(id int64) (core.Withdrawal, error) {
	w, ok := t.st.wd[id]
	if !ok {
		return w, core.ErrNotFound
	}
	return w, nil
}

func (t *tx) OpenWithdrawal(userID int64) (core.Withdrawal, error) {
	for _, w := range t.st.wd {
		if w.UserID == userID && w.Status == core.WithdrawOpen {
			return w, nil
		}
	}
	return core.Withdrawal{}, core.ErrNotFound
}

func (t *tx) TakeWithdrawal(id int64, at time.Time) (bool, error) {
	w, ok := t.st.wd[id]
	if !ok || w.Status != core.WithdrawOpen || !w.TakenAt.IsZero() {
		return false, nil
	}
	w.TakenAt = at.Truncate(time.Second).UTC() // в базе время в секундах
	t.st.wd[id] = w
	return true, nil
}

func (t *tx) CloseWithdrawal(c core.Withdrawal) (bool, error) {
	w, ok := t.st.wd[c.ID]
	if !ok || w.Status != core.WithdrawOpen {
		return false, nil
	}
	switch c.Status {
	case core.WithdrawPaid, core.WithdrawRejected, core.WithdrawCanceled:
	default:
		return false, core.ErrInvalid // как CHECK статуса в таблице
	}
	w.Status, w.Reason, w.AdminTg, w.DecidedAt = c.Status, c.Reason, c.AdminTg, c.DecidedAt.Truncate(time.Second).UTC()
	t.st.wd[w.ID] = w
	return true, nil
}

// Withdrawals ищет, как запрос store: номер заявки или Telegram ID, начало имени без учёта регистра.
func (s *Store) Withdrawals(_ context.Context, f core.WithdrawFilter, limit int) ([]core.WithdrawRow, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []core.WithdrawRow
	for _, w := range s.st.wd {
		u := s.st.users[w.UserID]
		switch {
		case f.After > 0 && w.ID >= f.After, f.ID > 0 && w.ID != f.ID, f.Status != "" && w.Status != f.Status,
			f.Number > 0 && w.ID != f.Number && u.TgID != f.Number,
			f.UsernamePrefix != "" && !strings.HasPrefix(strings.ToLower(u.Username), strings.ToLower(f.UsernamePrefix)):
			continue
		}
		out = append(out, core.WithdrawRow{Withdrawal: w, TgID: u.TgID, Username: u.Username, Email: u.Email})
	}
	slices.SortFunc(out, func(a, b core.WithdrawRow) int { return int(b.Withdrawal.ID - a.Withdrawal.ID) })
	return out[:min(limit, len(out))], nil
}

func (s *Store) OpenWithdrawals(_ context.Context) (core.PendingPays, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out core.PendingPays
	for _, w := range s.st.wd {
		if w.Status != core.WithdrawOpen {
			continue
		}
		out.Count++
		out.Amount += w.Amount
		if out.Oldest.IsZero() || w.CreatedAt.Before(out.Oldest) {
			out.Oldest = w.CreatedAt
		}
	}
	return out, nil
}
