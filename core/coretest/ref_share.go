package coretest

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/32-Enterprise/worker/core"
)

func (t *tx) PaidPayments(userID int64) ([]core.Payment, error) {
	var out []core.Payment
	for _, p := range t.st.pays {
		if p.UserID == userID && p.Status == core.PayPaid {
			out = append(out, p)
		}
	}
	// Как ORDER BY paid_at, id: время оплаты в базе целыми секундами.
	slices.SortFunc(out, func(a, b core.Payment) int {
		return cmp.Or(cmp.Compare(a.PaidAt.Unix(), b.PaidAt.Unix()), cmp.Compare(a.ID, b.ID))
	})
	return out, nil
}

// AddRefShare держит ограничения таблицы ref_bonus_pays: доля больше нуля, строка бонуса и платёж есть, пара
// (строка, платёж) одна.
func (t *tx) AddRefShare(s core.RefShare) error {
	if s.Bonus <= 0 {
		return core.ErrInvalid
	}
	if _, ok := t.st.pays[s.PaymentID]; !ok || t.st.ledgerRow(s.LedgerID).ID == 0 {
		return core.ErrNotFound
	}
	for _, x := range t.st.shares {
		if x.LedgerID == s.LedgerID && x.PaymentID == s.PaymentID {
			return core.ErrDuplicate
		}
	}
	t.st.shares = append(t.st.shares, s)
	return nil
}

func (t *tx) RefShares(paymentID int64) ([]core.RefShareOf, error) {
	var out []core.RefShareOf
	for _, s := range t.st.shares {
		if s.PaymentID == paymentID {
			out = append(out, core.RefShareOf{RefShare: s, UserID: t.st.ledgerRow(s.LedgerID).UserID})
		}
	}
	slices.SortFunc(out, func(a, b core.RefShareOf) int { return cmp.Compare(a.LedgerID, b.LedgerID) })
	return out, nil
}

func (t *tx) RefBonusUnsplit(buyerID int64) (bool, error) {
	for _, e := range t.st.ledger {
		mine := e.RefType == core.RefRefBuy && t.st.ledgerRow(e.RefID).UserID == buyerID ||
			e.RefType == core.RefRefGift && t.st.grow.gifts[e.RefID].BuyerID == buyerID
		if mine && !slices.ContainsFunc(t.st.shares, func(s core.RefShare) bool { return s.LedgerID == e.ID }) {
			return true, nil
		}
	}
	return false, nil
}

// ForgetRefShares стирает доли бонусов за друзей по платежам: база как после обновления с версии без них.
func (s *Store) ForgetRefShares() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.st.shares = nil
}

func (st *state) ledgerRow(id int64) core.LedgerEntry {
	for _, e := range st.ledger {
		if e.ID == id {
			return e
		}
	}
	return core.LedgerEntry{}
}

// refBackOfRow это снятое с бонуса строки id: доли за платежи, которые потом вернули.
func (st *state) refBackOfRow(id int64) int64 {
	var sum int64
	for _, s := range st.shares {
		if s.LedgerID == id && st.pays[s.PaymentID].Status == core.PayRefunded {
			sum += s.Bonus
		}
	}
	return sum
}

// refEarnedBy это заработанное на друзьях абонентом, как refEarnedOf в store: бонусы по правилу core.RefEarnTypes
// без долей за возвращённые платежи друзей.
func (st *state) refEarnedBy(userID int64) int64 {
	var sum int64
	for _, e := range st.ledger {
		if e.UserID == userID && refEarned(e) {
			sum += e.Amount - st.refBackOfRow(e.ID)
		}
	}
	return sum
}

func (t *tx) AmountByRef(kind core.RefType, refID int64) (int64, error) {
	var sum int64
	for _, e := range t.st.ledger {
		if e.RefType == kind && e.RefID == refID {
			sum += e.Amount
		}
	}
	return sum, nil
}

func (t *tx) DropNotice(userID int64, kind, ref string) (bool, error) {
	key := fmt.Sprintf("%d|%s|%s", userID, kind, ref)
	had := t.st.notices[key]
	delete(t.st.notices, key)
	return had, nil
}

func (t *tx) DropRefDays(referrerID, buyerID int64) (int, error) {
	prefix := fmt.Sprintf("%d|ref_days|%d:", referrerID, buyerID)
	var days int
	for key := range t.st.notices {
		if rest, ok := strings.CutPrefix(key, prefix); ok {
			n, _ := strconv.Atoi(rest)
			days += n
			delete(t.st.notices, key)
		}
	}
	return days, nil
}
