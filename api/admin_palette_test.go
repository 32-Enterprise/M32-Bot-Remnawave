package api

import (
	"encoding/json"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// Экран «Палитра»: готовые наборы с цветами из ядра, выбранный набор и превью черновика. Нечитаемый свой цвет
// превью не даёт, а отвечает проблемой с пояснением ядра; ничего не записывается.
func TestAdminPalette(t *testing.T) {
	e := newAdminEnv(t)
	rec := e.get(e.owner, "/api/admin/palette")
	golden(t, "admin_palette", rec.Body.Bytes())
	var got AdminPalette
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if got.Name != "forest" || got.Current.Name != "forest" || len(got.Sets) != len(core.PaletteNames())-1 {
		t.Fatalf("выбран %q, наборов %d", got.Name, len(got.Sets))
	}

	cases := []struct {
		name, body, accent string
		problem            string // ключ проблемы, пусто: превью есть
	}{
		{name: "набор", body: `{"palette":"ocean"}`, accent: "#1f5fa8"},
		{name: "свой цвет", body: `{"palette":"custom","accent":"#c2410c"}`, accent: "#c2410c"},
		{name: "нечитаемый цвет", body: `{"palette":"custom","accent":"#777777"}`, problem: "brand.accent"},
		{name: "не цвет", body: `{"palette":"custom","accent":"красный"}`, problem: "brand.accent"},
		{name: "чужой набор", body: `{"palette":"neon"}`, problem: "brand.palette"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := e.post(e.owner, "/api/admin/palette/preview", c.body)
			var p AdminPalettePreview
			if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil || rec.Code != 200 {
				t.Fatalf("%d %s", rec.Code, rec.Body)
			}
			if c.problem != "" {
				if p.Palette != nil || len(p.Problems) != 1 || p.Problems[0].Key != c.problem || p.Problems[0].Text == "" {
					t.Fatalf("ждали проблему %s: %s", c.problem, rec.Body)
				}
				return
			}
			if p.Palette == nil || len(p.Problems) != 0 || p.Palette.Light.Accent != c.accent {
				t.Fatalf("превью: %s", rec.Body)
			}
		})
	}
	rec = e.post(e.owner, "/api/admin/palette/preview", `{"palette":"custom","accent":"#c2410c"}`)
	golden(t, "admin_palette_preview", rec.Body.Bytes())
	rec = e.post(e.owner, "/api/admin/palette/preview", `{"palette":"custom","accent":"#777777"}`)
	golden(t, "admin_palette_preview_problems", rec.Body.Bytes())
	if e.cfg.String("brand.palette") != "forest" {
		t.Fatal("превью записало настройку")
	}
}

// У своего цвета поле экрана «Палитра» показывает цвет, как его задал владелец, даже если кнопки ради белого текста
// чуть темнее.
func TestAdminPaletteOwnAccent(t *testing.T) {
	e := newAdminEnv(t)
	for k, v := range map[string]string{"brand.palette": "custom", "brand.accent": "#3B82F6"} {
		if err := e.cfg.Set(k, v); err != nil {
			t.Fatal(err)
		}
	}
	var got AdminPalette
	if err := json.Unmarshal(e.get(e.owner, "/api/admin/palette").Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Name != "custom" || got.Accent != "#3b82f6" || got.Current.Light.Accent == "#3b82f6" {
		t.Errorf("свой цвет %q, кнопки %q", got.Accent, got.Current.Light.Accent)
	}
}
