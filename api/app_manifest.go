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
	"unicode"

	"github.com/32-Enterprise/worker/core"
)

// Цвета набора forest из светлой темы страницы (web/src/lib/theme.css): ими манифест и иконка по умолчанию
// обходятся без палитры. Тест сверяет их с файлом темы.
const (
	manifestBg     = "#f3f0ea"
	manifestAccent = "#1f6f5c"
)

// ManifestDeps это то, что нужно манифесту: название из настроек, своя иконка и палитра бренда.
type ManifestDeps struct {
	Name func() string
	// Icon отдаёт свою иконку и когда её задали. Нет своей: core.ErrNotFound, тогда идёт иконка по умолчанию.
	Icon func(ctx context.Context) ([]byte, time.Time, error)
	// Palette отдаёт палитру бренда: иконку по умолчанию рисуют акцент и фон её светлой стороны. Без неё
	// иконка в цветах набора forest, как манифест.
	Palette func() core.Palette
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

// iconOf отдаёт свою иконку или ту, что по умолчанию, и её ETag. У своей он из времени загрузки и размера,
// у иконки по умолчанию из её цветов: смена палитры даёт новую иконку и новый ETag.
func iconOf(ctx context.Context, d ManifestDeps) (png []byte, etag string, err error) {
	data, at, err := d.Icon(ctx)
	if errors.Is(err, core.ErrNotFound) {
		accent, paper := manifestAccent, manifestBg
		if d.Palette != nil {
			p := d.Palette()
			accent, paper = p.Light.Accent, p.Light.Bg
		}
		key := strings.TrimPrefix(accent, "#") + "-" + strings.TrimPrefix(paper, "#")
		return defaultIconPNG(key, accent, paper), `"default-` + key + `"`, nil
	}
	if err != nil {
		return nil, "", err
	}
	return data, `"` + strconv.FormatInt(at.Unix(), 36) + "-" + strconv.Itoa(len(data)) + `"`, nil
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
	// Фон светлой стороны палитры, как у страницы кабинета: манифест не знает о тёмной.
	bg := manifestBg
	if d.Palette != nil {
		bg = d.Palette().Light.Bg
	}
	body, err := json.Marshal(map[string]any{
		"name": name, "short_name": shortName(name),
		"start_url": "/app/", "scope": "/app/", "display": "standalone",
		"background_color": bg, "theme_color": bg,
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

// maxShortName это предел подписи под иконкой на экране телефона: длиннее телефон обрезает сам многоточием.
const maxShortName = 12

// shortName это подпись под иконкой: название до 12 знаков, длинное режется по границе слова, одно слово длиннее
// предела режется по знакам.
func shortName(name string) string {
	r := []rune(name)
	if len(r) <= maxShortName {
		return name
	}
	// Пробел сразу за пределом значит, что слово кончилось ровно на нём.
	for i := maxShortName; i > 0; i-- {
		if unicode.IsSpace(r[i]) {
			if s := strings.TrimSpace(string(r[:i])); s != "" {
				return s
			}
		}
	}
	return string(r[:maxShortName])
}

func serveIcon(w http.ResponseWriter, r *http.Request, d ManifestDeps) {
	data, etag, err := iconOf(r.Context(), d)
	if err != nil {
		http.Error(w, "icon unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("ETag", etag)
	http.ServeContent(w, r, "icon.png", time.Time{}, bytes.NewReader(data))
}

// Иконка по умолчанию для последних цветов: палитра меняется редко, собирать PNG на каждый запрос незачем.
var lastIcon struct {
	sync.Mutex
	key string
	png []byte
}

// defaultIconPNG отдаёт иконку по умолчанию в цветах accent и paper (#rrggbb), key это их отпечаток.
func defaultIconPNG(key, accent, paper string) []byte {
	lastIcon.Lock()
	defer lastIcon.Unlock()
	if lastIcon.key != key || lastIcon.png == nil {
		var buf bytes.Buffer
		if err := png.Encode(&buf, defaultIcon(512, accent, paper)); err != nil {
			panic(err) // кодирование картинки в память не падает
		}
		lastIcon.key, lastIcon.png = key, buf.Bytes()
	}
	return lastIcon.png
}

// defaultIcon рисует кольцо цвета фона на квадрате акцента (#rrggbb): без текста и шрифтов, поэтому подходит
// любому названию. Негодный цвет заменяется цветом набора forest.
func defaultIcon(side int, accentHex, paperHex string) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, side, side))
	accent := hexRGBA(accentHex, manifestAccent)
	paper := hexRGBA(paperHex, manifestBg)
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

// hexRGBA разбирает цвет #rrggbb, негодный заменяет запасным (тоже #rrggbb).
func hexRGBA(hex, fallback string) color.RGBA {
	v, err := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 32)
	if len(hex) != 7 || hex[0] != '#' || err != nil {
		v, _ = strconv.ParseUint(fallback[1:], 16, 32)
	}
	return color.RGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 0xff}
}
