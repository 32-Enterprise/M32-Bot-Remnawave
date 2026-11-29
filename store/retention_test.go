package store

import (
	"context"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Поля мягкого доступа подписки пишутся и читаются как есть, пустые остаются нулевым временем.
func TestSubGraceRoundTrip(t *testing.T) {
	s, uid := newCoreStore(t)
	sub := core.Subscription{UserID: uid, Status: core.SubActive, ExpiresAt: tNow, CreatedAt: tNow, UpdatedAt: tNow}
	tx(t, s, func(tx core.Tx) error {
		var err error
		sub.ID, err = tx.SaveSub(sub)
		return err
	})
	got, err := s.SubByUser(context.Background(), uid)
	if err != nil || !got.GraceUntil.IsZero() || !got.GraceEndedAt.IsZero() {
		t.Fatalf("новая подписка: %+v %v", got, err)
	}
	sub.GraceUntil, sub.GraceEndedAt = tNow.Add(72*time.Hour), tNow.Add(-time.Hour)
	tx(t, s, func(tx core.Tx) error { _, err := tx.SaveSub(sub); return err })
	got, err = s.SubByUser(context.Background(), uid)
	if err != nil || !got.GraceUntil.Equal(sub.GraceUntil) || !got.GraceEndedAt.Equal(sub.GraceEndedAt) {
		t.Fatalf("после записи: %+v %v", got, err)
	}
}

func TestDeviceNames(t *testing.T) {
	ctx := context.Background()
	s, uid := newCoreStore(t)
	tx(t, s, func(tx core.Tx) error {
		if err := tx.SetDeviceName(uid, "h1", "Телефон мамы", tNow); err != nil {
			return err
		}
		if err := tx.SetDeviceName(uid, "h2", "Планшет", tNow); err != nil {
			return err
		}
		return tx.SetDeviceName(uid, "h1", "Телефон", tNow.Add(time.Minute)) // переименование
	})
	got, err := s.DeviceNames(ctx, uid)
	if err != nil || len(got) != 2 || got["h1"] != "Телефон" || got["h2"] != "Планшет" {
		t.Fatalf("имена: %v %v", got, err)
	}
	tx(t, s, func(tx core.Tx) error { return tx.DeleteDeviceNames(uid, "h1") })
	if got, _ = s.DeviceNames(ctx, uid); len(got) != 1 || got["h2"] == "" {
		t.Fatalf("после удаления одного: %v", got)
	}
	tx(t, s, func(tx core.Tx) error { return tx.DeleteDeviceNames(uid, "") })
	if got, _ = s.DeviceNames(ctx, uid); len(got) != 0 {
		t.Fatalf("после удаления всех: %v", got)
	}
	if got, err := s.DeviceNames(ctx, uid+100); err != nil || len(got) != 0 {
		t.Fatalf("чужой абонент: %v %v", got, err)
	}
}

func TestSubGraceSquadsRoundTrip(t *testing.T) {
	s, uid := newCoreStore(t)
	sub := core.Subscription{UserID: uid, Status: core.SubActive, ExpiresAt: tNow, CreatedAt: tNow, UpdatedAt: tNow}
	tx(t, s, func(tx core.Tx) error { var err error; sub.ID, err = tx.SaveSub(sub); return err })
	got, _ := s.SubByUser(context.Background(), uid)
	if got.GraceSquadsKept || len(got.GraceSquads) != 0 {
		t.Fatalf("новая подписка: %+v", got)
	}
	sub.GraceSquads, sub.GraceSquadsKept = []string{"a", "b"}, true
	tx(t, s, func(tx core.Tx) error { _, err := tx.SaveSub(sub); return err })
	got, _ = s.SubByUser(context.Background(), uid)
	if !got.GraceSquadsKept || len(got.GraceSquads) != 2 || got.GraceSquads[1] != "b" {
		t.Fatalf("после записи: %+v", got)
	}
}
