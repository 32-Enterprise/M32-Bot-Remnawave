package core_test

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/jpeg"
	"strconv"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

// fakePhotos это загрузка фото в Telegram: отдаёт новый file_id или ошибку err.
type fakePhotos struct {
	n   int
	err error
}

func (f *fakePhotos) UploadPhoto(_ context.Context, data []byte, mime string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	f.n++
	return mime + ":" + strconv.Itoa(f.n) + ":" + strconv.Itoa(len(data)), nil
}

func jpegOf(t *testing.T, w, h int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, image.NewGray(image.Rect(0, 0, w, h)), nil); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func photoEnv(t *testing.T, up core.PhotoUploader) (*env, *core.Core) {
	e := newEnv(t)
	return e, core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes,
		OwnerID: owner, Photos: up})
}

func TestScreenPhoto(t *testing.T) {
	ctx := context.Background()
	up := &fakePhotos{}
	e, c := photoEnv(t, up)
	if _, err := c.ScreenPhotoFor(ctx, "balance"); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("фото нет: %v", err)
	}
	if err := c.SetScreenPhoto(ctx, core.AsActor(owner), "default", pngOf(t, 640, 320, false)); err != nil {
		t.Fatal(err)
	}
	if err := c.SetScreenPhoto(ctx, core.AsActor(owner), "sub", jpegOf(t, 800, 400)); err != nil {
		t.Fatal(err)
	}
	if log := e.st.Audit(); log[len(log)-1].Action != "design.photo_set" || log[len(log)-1].Target != "screen:sub" {
		t.Fatalf("журнал: %+v", log[len(log)-1])
	}
	p, err := c.ScreenPhotoFor(ctx, "sub")
	if err != nil || p.Screen != "sub" || p.Mime != "image/jpeg" || !strings.HasPrefix(p.FileID, "image/jpeg:") {
		t.Fatalf("своё фото: %+v %v", p, err)
	}
	// Общий баннер: у экрана баланса своего фото нет.
	if p, err = c.ScreenPhotoFor(ctx, "balance"); err != nil || p.Screen != "default" || p.Mime != "image/png" {
		t.Fatalf("баннер: %+v %v", p, err)
	}
	// Сменили токен: file_id не принят, фото загружено заново, новый id сохранён.
	old := p.FileID
	fresh, err := c.RefreshScreenPhoto(ctx, "default", old)
	if err != nil || fresh == old {
		t.Fatalf("перезагрузка: %q %v", fresh, err)
	}
	if p, _ = c.ScreenPhotoFor(ctx, "balance"); p.FileID != fresh {
		t.Fatalf("новый file_id не сохранён: %q", p.FileID)
	}
	if err := c.ResetScreenPhoto(ctx, core.AsActor(owner), "sub"); err != nil {
		t.Fatal(err)
	}
	if p, _ = c.ScreenPhotoFor(ctx, "sub"); p.Screen != "default" {
		t.Fatalf("после удаления фото экрана нужен баннер: %+v", p)
	}
	list, err := c.ScreenPhotos(ctx, core.AsActor(owner))
	if err != nil || len(list) != 1 || list[0].Screen != "default" || list[0].Data != nil {
		t.Fatalf("список: %+v %v", list, err)
	}
}

func TestScreenPhotoChecks(t *testing.T) {
	ctx := context.Background()
	zip := append([]byte("PK\x03\x04"), make([]byte, 100)...)
	for _, c := range []struct {
		name, screen string
		data         []byte
		want         error
	}{
		{"ZIP под видом PNG", "sub", zip, core.ErrInvalid},
		{"пусто", "sub", nil, core.ErrInvalid},
		{"нет такого экрана", "nope", jpegOf(t, 100, 100), core.ErrInvalid},
		{"тяжелее 5 МБ", "sub", append(jpegOf(t, 100, 100), make([]byte, 5<<20)...), core.ErrTooLong},
		{"слишком узкое", "sub", pngOf(t, 2100, 100, false), core.ErrInvalid},
		{"обрезанный JPEG", "sub", jpegOf(t, 300, 300)[:100], core.ErrInvalid},
		{"JPEG подходит", "menu", jpegOf(t, 1280, 640), nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			e, cr := photoEnv(t, &fakePhotos{})
			err := cr.SetScreenPhoto(ctx, core.AsActor(owner), c.screen, c.data)
			if !errors.Is(err, c.want) {
				t.Fatalf("ждали %v, вышло %v", c.want, err)
			}
			if list, _ := e.st.ScreenPhotos(ctx); (len(list) == 1) != (c.want == nil) {
				t.Fatalf("фото в базе: %+v", list)
			}
		})
	}
}

// Telegram отказал: фото не сохранено, админ видит причину, прежнее фото на месте.
func TestScreenPhotoRejected(t *testing.T) {
	ctx := context.Background()
	up := &fakePhotos{}
	e, c := photoEnv(t, up)
	if err := c.SetScreenPhoto(ctx, core.AsActor(owner), "menu", jpegOf(t, 400, 200)); err != nil {
		t.Fatal(err)
	}
	before, _ := c.ScreenPhotoFor(ctx, "menu")
	up.err = core.WithDetail(core.ErrInvalid, "Telegram не принял фото: PHOTO_INVALID_DIMENSIONS")
	err := c.SetScreenPhoto(ctx, core.AsActor(owner), "menu", jpegOf(t, 500, 200))
	if !errors.Is(err, core.ErrInvalid) || !strings.Contains(err.Error(), "PHOTO_INVALID_DIMENSIONS") {
		t.Fatalf("причина не видна: %v", err)
	}
	up.err = errors.New("dial tcp: нет сети")
	if err := c.SetScreenPhoto(ctx, core.AsActor(owner), "menu", jpegOf(t, 500, 200)); !errors.Is(err, core.ErrInvalid) || strings.Contains(err.Error(), "dial") {
		t.Fatalf("сырая ошибка сети наружу: %v", err)
	}
	if after, _ := c.ScreenPhotoFor(ctx, "menu"); after.FileID != before.FileID {
		t.Fatalf("прежнее фото пропало: %+v", after)
	}
	if n := len(e.st.Audit()); e.st.Audit()[n-1].Action != "design.photo_set" {
		t.Fatalf("отказ Telegram не должен писать журнал: %+v", e.st.Audit()[n-1])
	}
	// Без загрузчика (бот не подключён) фото не принимается.
	_, bare := photoEnv(t, nil)
	if err := bare.SetScreenPhoto(ctx, core.AsActor(owner), "menu", jpegOf(t, 400, 200)); !errors.Is(err, core.ErrInvalid) {
		t.Fatalf("без бота: %v", err)
	}
	var _ coretest.Inspect = e.st
}
