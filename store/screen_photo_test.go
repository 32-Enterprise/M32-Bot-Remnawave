package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Фото экрана пишется и заменяется целиком, список отдаёт размер без самого файла, file_id меняется только
// с ожидаемого: новое фото, загруженное за это время, не затирается.
func TestScreenPhotos(t *testing.T) {
	ctx := context.Background()
	s, _ := newCoreStore(t)
	if _, err := s.ScreenPhoto(ctx, "menu"); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("фото нет: %v", err)
	}
	tx(t, s, func(tx core.Tx) error {
		if err := tx.SaveScreenPhoto(core.ScreenPhoto{Screen: "menu", Data: []byte("jpeg1"), Mime: "image/jpeg", FileID: "f1", UpdatedAt: tNow}); err != nil {
			return err
		}
		return tx.SaveScreenPhoto(core.ScreenPhoto{Screen: "default", Data: []byte("png"), Mime: "image/png", FileID: "f2", UpdatedAt: tNow})
	})
	tx(t, s, func(tx core.Tx) error {
		return tx.SaveScreenPhoto(core.ScreenPhoto{Screen: "menu", Data: []byte("jpeg22"), Mime: "image/jpeg", FileID: "f3", UpdatedAt: tNow.Add(time.Minute)})
	})
	list, err := s.ScreenPhotos(ctx)
	if err != nil || len(list) != 2 || list[0].Screen != "default" || list[1].Screen != "menu" {
		t.Fatalf("список: %+v %v", list, err)
	}
	if m := list[1]; m.Data != nil || m.Size != 6 || m.FileID != "f3" || m.Mime != "image/jpeg" || !m.UpdatedAt.Equal(tNow.Add(time.Minute)) {
		t.Fatalf("строка списка: %+v", m)
	}
	got, err := s.ScreenPhoto(ctx, "menu")
	if err != nil || string(got.Data) != "jpeg22" || got.Size != 6 || got.FileID != "f3" {
		t.Fatalf("фото: %+v %v", got, err)
	}
	tx(t, s, func(tx core.Tx) error { return tx.SetScreenPhotoFileID("menu", "f1", "старый") })
	if got, _ = s.ScreenPhoto(ctx, "menu"); got.FileID != "f3" {
		t.Fatalf("file_id затёрт по старому: %q", got.FileID)
	}
	tx(t, s, func(tx core.Tx) error { return tx.SetScreenPhotoFileID("menu", "f3", "f4") })
	if got, _ = s.ScreenPhoto(ctx, "menu"); got.FileID != "f4" {
		t.Fatalf("file_id не обновлён: %q", got.FileID)
	}
	tx(t, s, func(tx core.Tx) error { return tx.DeleteScreenPhoto("menu") })
	if list, _ = s.ScreenPhotos(ctx); len(list) != 1 || list[0].Screen != "default" {
		t.Fatalf("после удаления: %+v", list)
	}
}
