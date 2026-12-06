package main

import (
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
