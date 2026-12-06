package bot

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/jpeg"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/tg"
)

func jpegBytes(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, image.NewGray(image.Rect(0, 0, 640, 320)), nil); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// Фото уходит владельцу без звука, его сообщение удаляется, экран показывается с фото первым блоком; экран
// без своего фото берёт баннер; неизвестный Telegram file_id загружается заново и сохраняется.
func TestScreenPhotos(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	e.start(t)
	pic := jpegBytes(t)
	if err := e.c.SetScreenPhoto(ctx, e.c.ConsoleActor(), "menu", pic); err != nil {
		t.Fatal(err)
	}
	up := e.api.take()
	if len(up) != 2 || up[0].method != "photo" || up[0].chat != owner || up[1].method != "delete" || up[1].msg != up[0].msg {
		t.Fatalf("загрузка: %s", render(up))
	}
	menuID := "photo" + itoa(int64(up[0].msg))
	e.press(t, userTg, 5, "m")
	if got := render(e.api.take()); !strings.Contains(got, "rich\n[фото "+menuID+"]\n\n## Главное меню") {
		t.Fatalf("меню без своего фото первым блоком: %s", got)
	}
	e.press(t, userTg, 5, "bal")
	if got := render(e.api.take()); strings.Contains(got, "[фото") {
		t.Fatalf("баннера нет, а фото есть: %s", got)
	}
	if err := e.c.SetScreenPhoto(ctx, e.c.ConsoleActor(), "default", pic); err != nil {
		t.Fatal(err)
	}
	banner := "photo" + itoa(int64(e.api.take()[0].msg))
	e.press(t, userTg, 5, "bal")
	if got := render(e.api.take()); !strings.Contains(got, "[фото "+banner+"]") {
		t.Fatalf("экран баланса без баннера: %s", got)
	}
	// Сменили токен: Telegram не знает прежний file_id меню.
	e.api.badFiles = map[string]bool{menuID: true}
	e.press(t, userTg, 5, "m")
	calls := e.api.take()
	if len(calls) < 3 || calls[0].method != "photo" || calls[1].method != "delete" {
		t.Fatalf("фото не загружено заново: %s", render(calls))
	}
	fresh := "photo" + itoa(int64(calls[0].msg))
	if got := render(calls); !strings.Contains(got, "[фото "+fresh+"]") {
		t.Fatalf("меню не с новым фото: %s", got)
	}
	if p, _ := e.c.ScreenPhotoFor(ctx, "menu"); p.FileID != fresh {
		t.Fatalf("новый file_id не сохранён: %q", p.FileID)
	}
	// Загрузить заново не вышло: экран всё равно показан, без фото.
	e.api.badFiles[fresh] = true
	e.api.photoErr = &tg.Error{Code: 400, Description: "Bad Request: PHOTO_INVALID"}
	e.press(t, userTg, 5, "m")
	if got := render(e.api.take()); !strings.Contains(got, "## Главное меню") || strings.Contains(got, "[фото") {
		t.Fatalf("экран без фото не показан: %s", got)
	}
}

// Telegram отказал при сохранении: админ видит причину, фото не сохранено.
func TestScreenPhotoRejected(t *testing.T) {
	e := newEnv(t)
	e.api.photoErr = &tg.Error{Code: 400, Description: "Bad Request: PHOTO_INVALID_DIMENSIONS"}
	err := e.c.SetScreenPhoto(context.Background(), e.c.ConsoleActor(), "menu", jpegBytes(t))
	if !errors.Is(err, core.ErrInvalid) || !strings.Contains(err.Error(), "PHOTO_INVALID_DIMENSIONS") {
		t.Fatalf("причина не видна: %v", err)
	}
	if _, err := e.c.ScreenPhotoFor(context.Background(), "menu"); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("фото сохранено после отказа: %v", err)
	}
}
