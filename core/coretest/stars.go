package coretest

import (
	"slices"

	"github.com/32-Enterprise/worker/core"
)

func (t *tx) StarSub(userID, tariffID int64) (core.StarSub, error) {
	s, ok := t.st.rec.stars[[2]int64{userID, tariffID}]
	if !ok {
		return s, core.ErrNotFound
	}
	return s, nil
}

func (t *tx) SaveStarSub(s core.StarSub) error {
	if _, ok := t.st.users[s.UserID]; !ok {
		return core.ErrNotFound
	}
	if t.st.rec.stars == nil {
		t.st.rec.stars = map[[2]int64]core.StarSub{}
	}
	t.st.rec.stars[[2]int64{s.UserID, s.TariffID}] = s
	return nil
}

func (t *tx) LiveStarSubs(userID int64) ([]core.StarSub, error) {
	var out []core.StarSub
	for _, s := range t.st.rec.stars {
		if s.UserID == userID && s.CanceledAt.IsZero() {
			out = append(out, s)
		}
	}
	slices.SortFunc(out, func(a, b core.StarSub) int { return int(a.TariffID - b.TariffID) })
	return out, nil
}
