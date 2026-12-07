package api

import (
	"bytes"
	"context"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/32-Enterprise/worker/core"
)

type manifestEnv struct {
	name string
	icon []byte
	at   time.Time
	h    http.Handler
}

func newManifestEnv() *manifestEnv {
	m := &manifestEnv{name: "Мой VPN"}
	m.h = Manifest(ManifestDeps{
		Name: func() string { return m.name },
		Icon: func(context.Context) ([]byte, time.Time, error) {
			if m.icon == nil {
				return nil, time.Time{}, core.ErrNotFound
			}
			return m.icon, m.at, nil
		},
	})
	return m
}

func (m *manifestEnv) get(path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	m.h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
	return rec
}

type manifestBody struct {
	Name            string `json:"name"`
	ShortName       string `json:"short_name"`
	StartURL        string `json:"start_url"`
	Scope           string `json:"scope"`
	Display         string `json:"display"`
	BackgroundColor string `json:"background_color"`
	ThemeColor      string `json:"theme_color"`
	Icons           []struct {
		Src     string `json:"src"`
		Sizes   string `json:"sizes"`
		Type    string `json:"type"`
		Purpose string `json:"purpose"`
	} `json:"icons"`
}

func TestManifestFromSettings(t *testing.T) {
	m := newManifestEnv()
	rec := m.get("/app/manifest.webmanifest")
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "application/manifest+json" ||
		rec.Header().Get("Cache-Control") != "no-cache" || rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("%d %v", rec.Code, rec.Header())
	}
	var mf manifestBody
	decode(t, rec, &mf)
	if mf.Name != "Мой VPN" || mf.ShortName != "Мой VPN" || mf.StartURL != "/app/" || mf.Scope != "/app/" || mf.Display != "standalone" {
		t.Fatalf("манифест: %+v", mf)
	}
	if len(mf.Icons) == 0 || mf.Icons[0].Src != "/app/icon.png" || mf.Icons[0].Sizes != "512x512" || mf.Icons[0].Type != "image/png" {
		t.Fatalf("иконки по умолчанию: %+v", mf.Icons)
	}

	// Название берётся из настроек при каждом запросе, длинное режется в short_name, чужие знаки остаются данными JSON.
	m.name = `Очень длинное название <b>кабинета</b> "VPN"`
	decode(t, m.get("/app/manifest.webmanifest"), &mf)
	if mf.Name != m.name || len([]rune(mf.ShortName)) != 12 {
		t.Fatalf("название: %+v", mf)
	}
	if body := m.get("/app/manifest.webmanifest").Body.String(); strings.Contains(body, "<b>") {
		t.Fatalf("угловые скобки не экранированы в JSON: %s", body)
	}
}

func TestManifestIcon(t *testing.T) {
	m := newManifestEnv()
	// Иконка по умолчанию: настоящий PNG 512 на 512.
	rec := m.get("/app/icon.png")
	cfg, err := png.DecodeConfig(bytes.NewReader(rec.Body.Bytes()))
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "image/png" || err != nil || cfg.Width != 512 || cfg.Height != 512 {
		t.Fatalf("иконка по умолчанию: %d %v %+v %v", rec.Code, rec.Header(), cfg, err)
	}
	if rec.Header().Get("Cache-Control") != "no-cache" {
		t.Fatalf("иконка должна проверяться заново: %v", rec.Header())
	}

	// Своя иконка отдаётся как есть, её размер попадает в манифест.
	var buf bytes.Buffer
	if err := png.Encode(&buf, defaultIcon(256)); err != nil {
		t.Fatal(err)
	}
	m.icon, m.at = buf.Bytes(), time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	if got := m.get("/app/icon.png").Body.Bytes(); !bytes.Equal(got, m.icon) {
		t.Fatal("своя иконка не отдана")
	}
	// Браузер просит /favicon.ico сам, на кабинете и на админке: ему та же иконка.
	if rec := m.get("/favicon.ico"); rec.Code != 200 || rec.Header().Get("Content-Type") != "image/png" || !bytes.Equal(rec.Body.Bytes(), m.icon) {
		t.Fatalf("favicon: %d %v", rec.Code, rec.Header())
	}
	var mf manifestBody
	decode(t, m.get("/app/manifest.webmanifest"), &mf)
	if mf.Icons[0].Sizes != "256x256" {
		t.Fatalf("размер своей иконки в манифесте: %+v", mf.Icons)
	}
	// Повторный запрос с тем же ETag не качает файл заново.
	rec = m.get("/app/icon.png")
	req := httptest.NewRequest("GET", "/app/icon.png", nil)
	req.Header.Set("If-None-Match", rec.Header().Get("ETag"))
	again := httptest.NewRecorder()
	m.h.ServeHTTP(again, req)
	if rec.Header().Get("ETag") == "" || again.Code != 304 {
		t.Fatalf("ETag: %q, повтор %d", rec.Header().Get("ETag"), again.Code)
	}
}

func TestManifestOnlyGetAndKnownPaths(t *testing.T) {
	m := newManifestEnv()
	for _, c := range [][2]string{{"POST", "/app/icon.png"}, {"PUT", "/app/manifest.webmanifest"}} {
		rec := httptest.NewRecorder()
		m.h.ServeHTTP(rec, httptest.NewRequest(c[0], c[1], strings.NewReader("x")))
		if rec.Code != 405 {
			t.Errorf("%s %s: %d", c[0], c[1], rec.Code)
		}
	}
	if rec := m.get("/app/other"); rec.Code != 404 {
		t.Errorf("чужой адрес: %d", rec.Code)
	}
}

// Цвета манифеста совпадают со светлой темой страницы: правка темы без правки манифеста ловится здесь.
func TestManifestColorsMatchTheme(t *testing.T) {
	css, err := os.ReadFile("../web/src/lib/theme.css")
	if err != nil {
		t.Fatal(err)
	}
	light := regexp.MustCompile(`(?s):root \{(.*?)\}`).FindSubmatch(css)
	if light == nil || !bytes.Contains(light[1], []byte("--bg: "+manifestBg+";")) || !bytes.Contains(light[1], []byte("--accent: "+manifestAccent+";")) {
		t.Fatalf("светлая тема не совпала с %s и %s", manifestBg, manifestAccent)
	}
	var mf manifestBody
	decode(t, newManifestEnv().get("/app/manifest.webmanifest"), &mf)
	if mf.ThemeColor != manifestBg || mf.BackgroundColor != manifestBg {
		t.Fatalf("цвета манифеста: %+v", mf)
	}
}
