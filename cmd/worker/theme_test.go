package main

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/web"
)

// Палитра уходит в страницу под теми же именами переменных, что в web/src/lib/theme.css: все 12 цветов
// обеих сторон, по порядку токенов ядра.
func TestPaletteTheme(t *testing.T) {
	css, err := os.ReadFile("../../web/src/lib/theme.css")
	if err != nil {
		t.Fatal(err)
	}
	p, _ := core.PaletteSet("ocean")
	th := paletteTheme(p)
	for _, side := range []struct {
		vars []web.Var
		want core.PaletteSide
	}{{th.Light, p.Light}, {th.Dark, p.Dark}} {
		tokens := side.want.Tokens()
		if len(side.vars) != len(tokens) || len(tokens) != 12 {
			t.Fatalf("переменных %d, токенов %d", len(side.vars), len(tokens))
		}
		for i, v := range side.vars {
			if v.Hex != tokens[i].Hex {
				t.Errorf("--%s = %s, ждали %s (%s)", v.Name, v.Hex, tokens[i].Hex, tokens[i].Name)
			}
			if !strings.Contains(string(css), "--"+v.Name+":") {
				t.Errorf("переменной --%s нет в theme.css", v.Name)
			}
		}
	}
}

// Страница кабинета получает из настроек полный экран и вид Mini App, из ядра свой дизайн, название и иконку.
func TestPageThemeSettings(t *testing.T) {
	cfg := mapConfig{"app.fullscreen": "false", "app.style": "aura"}
	th := pageTheme(fakeTheme{}, cfg, "https://bot.example.com")
	if th.Fullscreen || th.Style != "aura" || th.Design != (web.DesignSource{}) || th.Origin != "https://bot.example.com" ||
		th.Name != "Север" || th.Icon != "/app/icon.png?v=1" {
		t.Errorf("полный экран %v, вид %q, дизайн %+v", th.Fullscreen, th.Style, th.Design)
	}
	d := core.DesignChoice{Source: "url", URL: "https://design.example.org/"}
	if th := pageTheme(fakeTheme{d: d, ok: true}, cfg, ""); th.Design != (web.DesignSource{Source: "url", URL: d.URL}) {
		t.Errorf("свой дизайн %+v", th.Design)
	}
	// Адрес хостинга идёт в превью админки и без вида «Свой».
	cfg["app.design_url"] = "https://design.example.org/x/"
	if th := pageTheme(fakeTheme{}, cfg, ""); th.Hosting != "https://design.example.org/x/" || th.Design != (web.DesignSource{}) {
		t.Errorf("хостинг для превью %q, дизайн %+v", th.Hosting, th.Design)
	}
}

// fakeTheme это ядро для страницы: палитра по умолчанию и заданный свой дизайн.
type fakeTheme struct {
	d  core.DesignChoice
	ok bool
}

func (f fakeTheme) AppIconURL(context.Context) string { return "/app/icon.png?v=1" }

// AppName отдаёт название только на языке по умолчанию: страница не знает языка абонента.
func (f fakeTheme) AppName(lang string) string {
	if lang != "" {
		return "не тот язык"
	}
	return "Север"
}

func (f fakeTheme) Palette() core.Palette                   { return core.Palette{} }
func (f fakeTheme) ActiveDesign() (core.DesignChoice, bool) { return f.d, f.ok }

// mapConfig это настройки строками для теста.
type mapConfig map[string]string

func (m mapConfig) Bool(key string) bool     { return m[key] == "true" }
func (m mapConfig) Int(key string) int64     { return 0 }
func (m mapConfig) String(key string) string { return m[key] }
