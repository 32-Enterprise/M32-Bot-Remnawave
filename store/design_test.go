package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Архив дизайна пишется в базу один раз по sha: повтор строку не меняет. Список отдаёт архивы без файлов,
// новые первыми, архив по sha отдаётся целиком.
func TestDesigns(t *testing.T) {
	ctx := context.Background()
	s, _ := newCoreStore(t)
	a := core.Design{SHA: "aa", Data: []byte("zip-a"), Size: 5, Files: 2, Unpacked: 40, ByTg: 1, CreatedAt: tNow}
	b := core.Design{SHA: "bb", Data: []byte("zip-bb"), Size: 6, Files: 3, Unpacked: 50, ByTg: 2, CreatedAt: tNow.Add(time.Minute)}
	if _, err := s.DesignData(ctx, "aa"); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("архива нет: %v", err)
	}
	tx(t, s, func(tx core.Tx) error {
		if ok, err := tx.HasDesign("aa"); ok || err != nil {
			t.Fatalf("есть до записи: %v %v", ok, err)
		}
		if err := tx.SaveDesign(a); err != nil {
			return err
		}
		return tx.SaveDesign(b)
	})
	again := a
	again.Data, again.CreatedAt = []byte("другой"), tNow.Add(time.Hour)
	tx(t, s, func(tx core.Tx) error { return tx.SaveDesign(again) })
	tx(t, s, func(tx core.Tx) error {
		if ok, err := tx.HasDesign("aa"); !ok || err != nil {
			t.Fatalf("нет после записи: %v %v", ok, err)
		}
		return nil
	})
	list, err := s.Designs(ctx)
	if err != nil || len(list) != 2 || list[0].SHA != "bb" || list[1].SHA != "aa" {
		t.Fatalf("список: %+v %v", list, err)
	}
	if got := list[1]; got.Data != nil || got.Size != 5 || got.Files != 2 || got.Unpacked != 40 || got.ByTg != 1 || !got.CreatedAt.Equal(tNow) {
		t.Fatalf("строка списка: %+v", got)
	}
	if data, err := s.DesignData(ctx, "aa"); err != nil || string(data) != "zip-a" {
		t.Fatalf("архив: %q %v", data, err)
	}
}
