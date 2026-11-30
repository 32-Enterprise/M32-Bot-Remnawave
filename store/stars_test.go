package store

import (
	"errors"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

func TestStarSubs(t *testing.T) {
	s, uid := newCoreStore(t)
	tx(t, s, func(tx core.Tx) error {
		if _, err := tx.StarSub(uid, 5); !errors.Is(err, core.ErrNotFound) {
			t.Errorf("нет подписки: %v", err)
		}
		for _, sub := range []core.StarSub{
			{UserID: uid, TariffID: 5, ChargeID: "first", CreatedAt: tNow},
			{UserID: uid, TariffID: 7, ChargeID: "other", CreatedAt: tNow},
		} {
			if err := tx.SaveStarSub(sub); err != nil {
				return err
			}
		}
		live, err := tx.LiveStarSubs(uid)
		if err != nil || len(live) != 2 || live[0].ChargeID != "first" || !live[0].CreatedAt.Equal(tNow) {
			t.Errorf("живые: %+v %v", live, err)
		}
		// Отмена заменяет строку той же пары, отменённая в живые не попадает.
		cur, err := tx.StarSub(uid, 5)
		if err != nil {
			return err
		}
		cur.CanceledAt = tNow
		if err := tx.SaveStarSub(cur); err != nil {
			return err
		}
		if live, err = tx.LiveStarSubs(uid); err != nil || len(live) != 1 || live[0].TariffID != 7 {
			t.Errorf("после отмены: %+v %v", live, err)
		}
		if got, err := tx.StarSub(uid, 5); err != nil || !got.CanceledAt.Equal(tNow) || got.ChargeID != "first" {
			t.Errorf("отменённая: %+v %v", got, err)
		}
		if err := tx.SaveStarSub(core.StarSub{UserID: 999999, TariffID: 1, ChargeID: "x", CreatedAt: tNow}); err == nil {
			t.Error("подписка чужого абонента записалась")
		}
		return nil
	})
}
