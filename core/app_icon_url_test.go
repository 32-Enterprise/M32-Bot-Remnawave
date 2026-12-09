package core_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/core/coretest"
)

// Адрес иконки несёт версию: иконка по умолчанию меняет её со сменой палитры, своя с каждой загрузкой. Так
// страницы, манифест и админка не берут старую картинку из кэша браузера и телефона. Версия иконки по умолчанию
// начинается с default-: по ней «Карта» рисует букву названия вместо картинки.
func TestAppIconURL(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	forest := e.c.AppIconURL(ctx)
	if !strings.HasPrefix(forest, "/app/icon.png?v=default-") || forest != "/app/icon.png?v="+core.DefaultIconVersion(e.c.Palette()) {
		t.Fatalf("иконка по умолчанию: %q", forest)
	}
	if err := e.cfg.Set("brand.palette", "ocean"); err != nil {
		t.Fatal(err)
	}
	ocean := e.c.AppIconURL(ctx)
	if ocean == forest {
		t.Fatalf("смена палитры не сменила адрес: %q", ocean)
	}
	if err := e.c.SetAppIcon(ctx, core.AsActor(owner), pngOf(t, 512, 512, false)); err != nil {
		t.Fatal(err)
	}
	first := e.c.AppIconURL(ctx)
	data, at, _ := e.c.AppIcon(ctx)
	if first != "/app/icon.png?v="+core.IconVersion(data, at) || first == ocean || strings.Contains(first, "v=default-") {
		t.Fatalf("своя иконка: %q", first)
	}
	e.clock.Add(time.Minute)
	if err := e.c.SetAppIcon(ctx, core.AsActor(owner), pngOf(t, 256, 256, false)); err != nil {
		t.Fatal(err)
	}
	if again := e.c.AppIconURL(ctx); again == first {
		t.Fatalf("новая иконка с прежним адресом: %q", again)
	}
}

// Сбой базы не ломает страницу: адрес без версии, браузер всё равно сверит иконку по ETag.
func TestAppIconURLStoreFails(t *testing.T) {
	e := newEnv(t)
	c := core.New(core.Deps{Store: iconFails{e.st}, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner})
	if got := c.AppIconURL(context.Background()); got != "/app/icon.png" {
		t.Fatalf("адрес при сбое: %q", got)
	}
}

type iconFails struct{ coretest.Inspect }

func (iconFails) AppIcon(context.Context) ([]byte, time.Time, error) {
	return nil, time.Time{}, errors.New("сбой базы")
}
