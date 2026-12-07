package core_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

// hueGap это расстояние между тонами двух цветов по кругу, в градусах.
func hueGap(a, b string) float64 {
	ha, _, _ := core.HSL(a)
	hb, _, _ := core.HSL(b)
	d := math.Mod(math.Abs(ha-hb), 360)
	return min(d, 360-d)
}

// stateProblems проверяет, что «внимание» и «успех» не сливаются с акцентом: по тону дальше 30 градусов.
func stateProblems(s core.PaletteSide) []string {
	var bad []string
	for _, tk := range []core.PaletteToken{{Name: "ok", Hex: s.OK}, {Name: "warn", Hex: s.Warn}} {
		if g := hueGap(tk.Hex, s.Accent); g < 30 {
			bad = append(bad, fmt.Sprintf("%s %s у акцента %s: %.1f°", tk.Name, tk.Hex, s.Accent, g))
		}
	}
	return bad
}

// Цвета состояний не сливаются с брендом ни в одном наборе, ни у своего цвета, в обеих сторонах. Контраст
// состояний к фону и поверхности при этом не ниже 4.5 (sideProblems).
func TestPaletteStatesApart(t *testing.T) {
	palettes := map[string]core.Palette{}
	for _, name := range core.PaletteNames() {
		if p, ok := core.PaletteSet(name); ok {
			palettes[name] = p
		}
	}
	for _, accent := range []string{"#2b7a4b", "#94560c", "#3b82f6", "#8f5c12", "#6fd391", "#c2410c", "#e0a85a", "#00ff00"} {
		p, ok := core.CustomPalette(accent)
		if !ok {
			t.Fatalf("%s: палитры нет", accent)
		}
		palettes[accent] = p
	}
	if len(palettes) != 6+8 {
		t.Fatalf("палитр %d", len(palettes))
	}
	for name, p := range palettes {
		for side, s := range map[string]core.PaletteSide{"светлая": p.Light, "тёмная": p.Dark} {
			if bad := sideProblems(s); len(bad) > 0 {
				t.Errorf("%s, %s: %v", name, side, bad)
			}
		}
	}
	// «Внимание», отодвинутое от своего цвета, не уходит в цвет ошибки.
	for _, s := range []core.PaletteSide{palettes["#e0a85a"].Light, palettes["#e0a85a"].Dark} {
		if g := hueGap(s.Warn, s.Danger); g < 30 {
			t.Errorf("warn %s у danger %s: %.1f°", s.Warn, s.Danger, g)
		}
	}
	// У готовых наборов сдвинуты только сливавшиеся цвета: остальные состояния общие.
	forest, _ := core.PaletteSet("forest")
	amber, _ := core.PaletteSet("amber")
	ocean, _ := core.PaletteSet("ocean")
	if forest.Light.Warn != ocean.Light.Warn || amber.Light.OK != ocean.Light.OK || forest.Dark.Danger != ocean.Dark.Danger {
		t.Error("состояния, которые не сливались, поменялись")
	}
}
