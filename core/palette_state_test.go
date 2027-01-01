package core_test

import (
	"fmt"
	"math"
	"strings"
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

// accentProblem проверяет акцент стороны своей палитры: он либо ровно свой цвет, либо сдвинут ради белого текста,
// и тогда это тот же тон насыщенного цвета, светлота сдвинута не больше чем на 0,15, текст белый. Пусто: годится.
func accentProblem(input string, s core.PaletteSide) string {
	if s.Accent == strings.ToLower(input) {
		return ""
	}
	h0, s0, l0 := core.HSL(input)
	h1, _, l1 := core.HSL(s.Accent)
	gap := math.Mod(math.Abs(h0-h1), 360)
	switch {
	case s.AccentText != "#ffffff":
		return "акцент сдвинут, а текст не белый: " + s.Accent
	case s0 < 0.5:
		return "сдвинут ненасыщенный акцент: " + s.Accent
	case min(gap, 360-gap) > 2:
		return "другой тон: " + s.Accent
	case math.Abs(l1-l0) > 0.15+0.005:
		return fmt.Sprintf("светлота сдвинута на %.3f: %s", l1-l0, s.Accent)
	}
	return ""
}

// Белый текст на насыщенном своём цвете: если сдвиг светлоты не больше 0,15 даёт белому контраст 4.5, акцент
// сдвигается и текст белый. Иначе текст с наибольшим контрастом, акцент ровно свой цвет.
func TestPaletteWhiteText(t *testing.T) {
	cases := []struct {
		name, accent string
		text         string // текст на акценте в светлой стороне
		same         bool   // светлая сторона рисует кнопки ровно своим цветом
		darkWhite    bool   // в тёмной стороне тоже белый текст
	}{
		{name: "синий бренд", accent: "#3b82f6", text: "#ffffff", darkWhite: true},
		{name: "светлый бренд", accent: "#f5d90a", text: "#111111", same: true},
		{name: "зелёный ярче некуда", accent: "#00ff00", text: "#111111", same: true},
		{name: "белый текст и так читается", accent: "#c2410c", text: "#ffffff", same: true},
		{name: "серо-синий, не насыщенный", accent: "#7d8a99", text: "#111111", same: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p, ok := core.CustomPalette(tc.accent)
			if !ok {
				t.Fatal("палитры нет")
			}
			if p.Accent != tc.accent {
				t.Errorf("свой цвет палитры %q", p.Accent)
			}
			if p.Light.AccentText != tc.text || (p.Light.Accent == tc.accent) != tc.same {
				t.Errorf("светлая: акцент %s, текст %s", p.Light.Accent, p.Light.AccentText)
			}
			if (p.Dark.AccentText == "#ffffff") != tc.darkWhite {
				t.Errorf("тёмная: акцент %s, текст %s", p.Dark.Accent, p.Dark.AccentText)
			}
			if c := core.Contrast(p.Dark.Accent, p.Dark.Bg); c < 3 {
				t.Errorf("тёмная: кнопка на фоне %.2f", c)
			}
			for side, s := range map[string]core.PaletteSide{"светлая": p.Light, "тёмная": p.Dark} {
				if bad := sideProblems(s); len(bad) > 0 {
					t.Errorf("%s: %v", side, bad)
				}
			}
			if bad := accentProblem(tc.accent, p.Light); bad != "" {
				t.Error(bad)
			}
		})
	}
}

// Поверхности одни у всех наборов и у своего цвета: фон, поверхности, текст, подсказка и линия совпадают с forest
// в каждой стороне, набор меняет только акцент.
func TestPaletteCalmSurfaces(t *testing.T) {
	base, _ := core.PaletteSet("forest")
	surf := func(s core.PaletteSide) [6]string {
		return [6]string{s.Bg, s.Surface, s.Surface2, s.Text, s.Hint, s.Line}
	}
	var all []core.Palette
	for _, name := range core.PaletteNames() {
		if p, ok := core.PaletteSet(name); ok {
			all = append(all, p)
		}
	}
	for _, acc := range []string{"#3b82f6", "#2b7a4b", "#d97706", "#111111"} {
		p, ok := core.CustomPalette(acc)
		if !ok {
			t.Fatalf("свой цвет %s не собрался", acc)
		}
		all = append(all, p)
	}
	for _, p := range all {
		// Подсказку свой цвет может чуть сдвинуть ради контраста 4.5: её проверяет TestPaletteCustomSweep.
		l, d := surf(p.Light), surf(p.Dark)
		bl, bd := surf(base.Light), surf(base.Dark)
		l[4], d[4], bl[4], bd[4] = "", "", "", ""
		if l != bl || d != bd {
			t.Errorf("%s %s: поверхности %v / %v, ждали %v / %v", p.Name, p.Accent, l, d, bl, bd)
		}
	}
}
