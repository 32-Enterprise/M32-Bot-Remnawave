package core_test

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"math/rand/v2"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// pngOf рисует PNG w на h. noisy делает его тяжёлым: случайные точки плохо сжимаются.
func pngOf(t *testing.T, w, h int, noisy bool) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	r := rand.New(rand.NewPCG(1, 2))
	for y := range h {
		for x := range w {
			c := color.RGBA{R: 31, G: 111, B: 92, A: 255}
			if noisy {
				c = color.RGBA{R: uint8(r.IntN(256)), G: uint8(r.IntN(256)), B: uint8(r.IntN(256)), A: 255}
			}
			img.Set(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestAppIcon(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	if _, _, err := e.c.AppIcon(ctx); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("иконки нет, а ответ %v", err)
	}
	good := pngOf(t, 512, 512, false)
	if err := e.c.SetAppIcon(ctx, core.AsActor(owner), good); err != nil {
		t.Fatal(err)
	}
	got, at, err := e.c.AppIcon(ctx)
	if err != nil || !bytes.Equal(got, good) || !at.Equal(e.clock.Now()) {
		t.Fatalf("прочитали %d байт, %v, %v", len(got), at, err)
	}
	if log := e.st.Audit(); log[len(log)-1].Action != "app.icon_set" {
		t.Fatalf("журнал: %+v", log[len(log)-1])
	}
	if err := e.c.ResetAppIcon(ctx, core.AsActor(owner)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := e.c.AppIcon(ctx); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("после сброса: %v", err)
	}
}

func TestAppIconChecks(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	for name, c := range map[string]struct {
		data []byte
		want error
	}{
		"не картинка":           {[]byte("GIF89a not a png"), core.ErrInvalid},
		"пусто":                 {nil, core.ErrInvalid},
		"не квадрат":            {pngOf(t, 512, 256, false), core.ErrInvalid},
		"мала":                  {pngOf(t, 128, 128, false), core.ErrInvalid},
		"велика":                {pngOf(t, 2048, 2048, false), core.ErrInvalid},
		"тяжелее 64 КБ":         {pngOf(t, 256, 256, true), core.ErrTooLong},
		"обрезанный файл":       {pngOf(t, 512, 512, false)[:200], core.ErrInvalid},
		"192 на 192 подходит":   {pngOf(t, 192, 192, false), nil},
		"1024 на 1024 подходит": {pngOf(t, 1024, 1024, false), nil},
	} {
		t.Run(name, func(t *testing.T) {
			err := e.c.SetAppIcon(ctx, core.AsActor(owner), c.data)
			if c.want == nil && err != nil || c.want != nil && !errors.Is(err, c.want) {
				t.Fatalf("ждали %v, получили %v", c.want, err)
			}
		})
	}
	// Только владелец: помощник и чужой ничего не меняют.
	if err := e.c.SetAppIcon(ctx, core.AsActor(777), pngOf(t, 512, 512, false)); err == nil {
		t.Fatal("чужой поменял иконку")
	}
	if err := e.c.ResetAppIcon(ctx, core.AsActor(777)); err == nil {
		t.Fatal("чужой сбросил иконку")
	}
}
