package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/32-Enterprise/worker/core"
)

// Цвета манифеста взяты из светлой темы страницы (web/src/lib/theme.css): манифест не знает о тёмной.
// Тест сверяет их с файлом темы.
const (
	manifestBg     = "#f3f0ea"
	manifestAccent = "#1f6f5c"
)

// ManifestDeps это то, что нужно манифесту: название из настроек и своя иконка.
type ManifestDeps struct {
	Name func() string
	// Icon отдаёт свою иконку и когда её задали. Нет своей: core.ErrNotFound, тогда идёт иконка по умолчанию.
	Icon func(ctx context.Context) ([]byte, time.Time, error)
}

// Manifest отдаёт манифест кабинета и его иконку, чтобы кабинет ставился на главный экран телефона.
// Подключается на GET /app/manifest.webmanifest, GET /app/icon.png и GET /favicon.ico: браузер сам просит иконку
// в корне и на кабинете, и на админке. Название и иконка читаются при каждом запросе, поэтому правка в админке
// видна сразу.
func Manifest(d ManifestDeps) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cache-Control", "no-cache")
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			h.Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		switch r.URL.Path {
		case "/app/manifest.webmanifest":
			serveManifest(w, r, d)
		case "/app/icon.png", "/favicon.ico": // PNG под именем .ico браузеры принимают
			serveIcon(w, r, d)
		default:
			http.NotFound(w, r)
		}
	})
}

// iconOf отдаёт свою иконку или ту, что по умолчанию, и время для ETag.
func iconOf(ctx context.Context, d ManifestDeps) (png []byte, at time.Time, err error) {
	data, at, err := d.Icon(ctx)
	if errors.Is(err, core.ErrNotFound) {
		return defaultIconPNG(), time.Time{}, nil
	}
	return data, at, err
}

func serveManifest(w http.ResponseWriter, r *http.Request, d ManifestDeps) {
	data, _, err := iconOf(r.Context(), d)
	if err != nil {
		http.Error(w, "icon unavailable", http.StatusInternalServerError)
		return
	}
	side := 512
	if cfg, err := png.DecodeConfig(bytes.NewReader(data)); err == nil {
		side = cfg.Width
	}
	name := strings.TrimSpace(d.Name())
	short := []rune(name)
	if len(short) > 12 {
		short = short[:12]
	}
	body, err := json.Marshal(map[string]any{
		"name": name, "short_name": string(short),
		"start_url": "/app/", "scope": "/app/", "display": "standalone",
		"background_color": manifestBg, "theme_color": manifestBg,
		"icons": []map[string]string{{"src": "/app/icon.png", "sizes": strconv.Itoa(side) + "x" + strconv.Itoa(side),
			"type": "image/png", "purpose": "any"}},
	})
	if err != nil {
		http.Error(w, "manifest unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/manifest+json")
	_, _ = w.Write(body) // ошибка записи значит, что клиент ушёл
}

func serveIcon(w http.ResponseWriter, r *http.Request, d ManifestDeps) {
	data, at, err := iconOf(r.Context(), d)
	if err != nil {
		http.Error(w, "icon unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("ETag", `"`+strconv.FormatInt(at.Unix(), 36)+"-"+strconv.Itoa(len(data))+`"`)
	http.ServeContent(w, r, "icon.png", time.Time{}, bytes.NewReader(data))
}

// defaultIconPNG это иконка по умолчанию, собранная один раз.
var defaultIconPNG = sync.OnceValue(func() []byte {
	var buf bytes.Buffer
	if err := png.Encode(&buf, defaultIcon(512)); err != nil {
		panic(err) // кодирование картинки в память не падает
	}
	return buf.Bytes()
})

// defaultIcon рисует кольцо цвета темы на светлом фоне: без текста и шрифтов, поэтому подходит любому названию.
func defaultIcon(side int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, side, side))
	accent := color.RGBA{R: 0x1f, G: 0x6f, B: 0x5c, A: 0xff}
	paper := color.RGBA{R: 0xf3, G: 0xf0, B: 0xea, A: 0xff}
	c := float64(side) / 2
	outer, inner := c*0.62, c*0.34
	for y := range side {
		for x := range side {
			dx, dy := float64(x)+0.5-c, float64(y)+0.5-c
			d2 := dx*dx + dy*dy
			px := accent
			if d2 <= outer*outer && d2 >= inner*inner {
				px = paper
			}
			img.SetRGBA(x, y, px)
		}
	}
	return img
}
