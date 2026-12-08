package core_test

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"testing"

	"github.com/32-Enterprise/worker/core"
)

var hexColor = regexp.MustCompile(`^#[0-9a-f]{6}$`)

// sideProblems проверяет одну сторону палитры: все цвета #rrggbb, текст, подсказка, ссылка и цвета состояний
// читаются на фоне и на поверхности, текст на акценте читается, состояния не сливаются с акцентом.
func sideProblems(s core.PaletteSide) []string {
	var bad []string
	for _, tk := range s.Tokens() {
		if !hexColor.MatchString(tk.Hex) {
			bad = append(bad, tk.Name+" не #rrggbb: "+tk.Hex)
		}
	}
	if len(bad) > 0 {
		return bad
	}
	need := func(name, fg, bg string, min float64) {
		if c := core.Contrast(fg, bg); c < min {
			bad = append(bad, name)
		}
	}
	need("text/bg", s.Text, s.Bg, 7)
	need("text/surface2", s.Text, s.Surface2, 4.5)
	for _, tk := range []core.PaletteToken{{Name: "hint", Hex: s.Hint}, {Name: "link", Hex: s.Link},
		{Name: "danger", Hex: s.Danger}, {Name: "ok", Hex: s.OK}, {Name: "warn", Hex: s.Warn}} {
		need(tk.Name+"/bg", tk.Hex, s.Bg, 4.5)
		need(tk.Name+"/surface", tk.Hex, s.Surface, 4.5)
	}
	need("accentText/accent", s.AccentText, s.Accent, 4.5)
	return append(bad, stateProblems(s)...)
}

// Каждый набор в обеих сторонах читается, а кнопка видна на фоне.
func TestPaletteSetsContrast(t *testing.T) {
	names := core.PaletteNames()
	if len(names) != 7 || names[0] != "forest" || names[len(names)-1] != "custom" {
		t.Fatalf("наборы %v", names)
	}
	for _, name := range names {
		if name == core.PaletteCustom {
			continue
		}
		p, ok := core.PaletteSet(name)
		if !ok || p.Name != name {
			t.Fatalf("%s: набора нет", name)
		}
		for side, s := range map[string]core.PaletteSide{"светлая": p.Light, "тёмная": p.Dark} {
			if bad := sideProblems(s); len(bad) > 0 {
				t.Errorf("%s, %s: %v", name, side, bad)
			}
			if c := core.Contrast(s.Accent, s.Bg); c < 3 {
				t.Errorf("%s, %s: кнопка на фоне %.2f", name, side, c)
			}
		}
	}
	if _, ok := core.PaletteSet("custom"); ok {
		t.Error("custom не готовый набор")
	}
	forest, _ := core.PaletteSet("forest")
	if forest.Light.Accent != "#1f6f5c" || forest.Dark.Accent != "#5fd1a7" {
		t.Errorf("forest это нынешний зелёный кабинета: %s %s", forest.Light.Accent, forest.Dark.Accent)
	}
}

// Свой цвет: светлая сторона рисует кнопки им (или им же чуть темнее ради белого текста), обе стороны читаются.
// Нечитаемый акцент отклоняется.
func TestPaletteCustom(t *testing.T) {
	cases := []struct {
		name     string
		accent   string
		readable bool
		text     string // текст на акценте в светлой стороне
	}{
		{name: "оранжевый из спеки", accent: "#c2410c", readable: true, text: "#ffffff"},
		{name: "большие буквы", accent: "#C2410C", readable: true, text: "#ffffff"},
		{name: "жёлтый, тёмный текст", accent: "#f5c518", readable: true, text: "#111111"},
		{name: "белый", accent: "#ffffff", readable: true, text: "#111111"},
		{name: "чёрный", accent: "#000000", readable: true, text: "#ffffff"},
		{name: "серый посередине", accent: "#777777"},
		{name: "бирюза посередине", accent: "#2a8781"},
		{name: "без решётки", accent: "c2410c"},
		{name: "короткий", accent: "#c24"},
		{name: "не hex", accent: "#c2410g"},
		{name: "пусто", accent: ""},
		{name: "длинный", accent: "#c2410c0"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := core.AccentReadable(tc.accent); got != tc.readable {
				t.Fatalf("читаемость %v, ждали %v", got, tc.readable)
			}
			p, ok := core.CustomPalette(tc.accent)
			if ok != tc.readable {
				t.Fatalf("палитра %v, ждали %v", ok, tc.readable)
			}
			if !ok {
				return
			}
			if p.Name != core.PaletteCustom || accentProblem(tc.accent, p.Light) != "" || p.Light.AccentText != tc.text {
				t.Errorf("светлая сторона %+v", p.Light)
			}
			for side, s := range map[string]core.PaletteSide{"светлая": p.Light, "тёмная": p.Dark} {
				if bad := sideProblems(s); len(bad) > 0 {
					t.Errorf("%s: %v", side, bad)
				}
			}
		})
	}
}

// Palette берёт набор из brand.palette и свой цвет из brand.accent. Сломанное значение в базе (записано мимо проверки)
// не ломает страницу: отдаётся forest.
func TestPaletteFromSettings(t *testing.T) {
	cases := []struct {
		name    string
		palette string
		accent  string
		want    string // имя набора
		light   string // акцент светлой стороны
	}{
		{name: "по умолчанию", want: "forest", light: "#1f6f5c"},
		{name: "океан", palette: "ocean", want: "ocean"},
		{name: "свой", palette: "custom", accent: "#c2410c", want: "custom", light: "#c2410c"},
		{name: "свой по умолчанию", palette: "custom", want: "custom", light: "#1f6f5c"},
		{name: "чужое имя", palette: "neon", want: "forest", light: "#1f6f5c"},
		{name: "свой нечитаемый", palette: "custom", accent: "#777777", want: "forest", light: "#1f6f5c"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t)
			cfg := mapConfig{Config: e.cfg, over: map[string]string{}}
			if tc.palette != "" {
				cfg.over["brand.palette"] = tc.palette
			}
			if tc.accent != "" {
				cfg.over["brand.accent"] = tc.accent
			}
			c := core.New(core.Deps{Store: e.st, Clock: e.clock, Config: cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner})
			p := c.Palette()
			if p.Name != tc.want {
				t.Fatalf("набор %q, ждали %q", p.Name, tc.want)
			}
			if tc.light != "" && p.Light.Accent != tc.light {
				t.Errorf("акцент %q, ждали %q", p.Light.Accent, tc.light)
			}
		})
	}
}

func TestAppName(t *testing.T) {
	e := newEnv(t)
	cfg := mapConfig{Config: e.cfg, over: map[string]string{"app.name": "Север VPN"}}
	c := core.New(core.Deps{Store: e.st, Clock: e.clock, Config: cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner})
	if got := c.AppName(); got != "Север VPN" {
		t.Errorf("название %q", got)
	}
}

// Превью черновика палитры ничего не пишет и выбирает набор той же логикой, что Palette() после записи:
// у готового набора свой цвет не учитывается, нечитаемый свой цвет даёт проблему и пустую палитру.
func TestPalettePreview(t *testing.T) {
	ctx := context.Background()
	e := newEnv(t)
	for _, tc := range []struct {
		name, palette, accent, want string
		problem                     bool
	}{
		{name: "набор, свой цвет не учитывается", palette: "ocean", accent: "#777777", want: "ocean"},
		{name: "свой", palette: "custom", accent: "#c2410c", want: "custom"},
		{name: "свой нечитаемый", palette: "custom", accent: "#777777", problem: true},
		{name: "чужое имя", palette: "neon", problem: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := e.st.Fingerprint()
			p, problems, err := e.c.PalettePreview(ctx, core.AsActor(owner), tc.palette, tc.accent)
			if err != nil {
				t.Fatal(err)
			}
			if tc.problem != (len(problems) > 0) || p.Name != tc.want {
				t.Fatalf("набор %q, проблемы %+v", p.Name, problems)
			}
			if e.st.Fingerprint() != before {
				t.Fatal("превью что-то записало")
			}
		})
	}
}

// mapConfig подменяет отдельные настройки мимо проверок реестра: так в базе мог остаться старый или битый цвет.
type mapConfig struct {
	core.Config
	over map[string]string
}

func (m mapConfig) String(key string) string {
	if v, ok := m.over[key]; ok {
		return v
	}
	return m.Config.String(key)
}

// Запись brand.palette и brand.accent проверяется: чужой набор, не #rrggbb и нечитаемый цвет отклоняются
// с подсказкой и ничего не меняют.
func TestPaletteSettingChecks(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name  string
		key   string
		value string
		fail  bool
	}{
		{name: "набор", key: "brand.palette", value: "amber"},
		{name: "свой набор", key: "brand.palette", value: "custom"},
		{name: "чужой набор", key: "brand.palette", value: "neon", fail: true},
		{name: "цвет", key: "brand.accent", value: "#c2410c"},
		{name: "цвет большими", key: "brand.accent", value: "#C2410C"},
		{name: "нечитаемый цвет", key: "brand.accent", value: "#777777", fail: true},
		{name: "не цвет", key: "brand.accent", value: "red", fail: true},
		{name: "пустой цвет", key: "brand.accent", value: "", fail: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv(t)
			c := core.New(core.Deps{Store: e.st, Clock: e.clock, Config: e.cfg, Panel: e.panel, Notifier: e.notes, OwnerID: owner})
			before, old := e.st.Fingerprint(), e.cfg.String(tc.key)
			_, err := c.SetSetting(ctx, core.AsActor(owner), tc.key, tc.value)
			if !tc.fail {
				if err != nil {
					t.Fatal(err)
				}
				if got := e.cfg.String(tc.key); got != tc.value {
					t.Errorf("%s = %q", tc.key, got)
				}
				return
			}
			var d interface{ Detail() string }
			if !errors.Is(err, core.ErrBadSetting) || !errors.As(err, &d) || d.Detail() == "" {
				t.Fatalf("ждали отказ с подсказкой, получили %v", err)
			}
			if e.st.Fingerprint() != before || e.cfg.String(tc.key) != old {
				t.Error("отказ что-то изменил")
			}
		})
	}
}

// Разбор цвета из настройки: принимается только #rrggbb, и из любого принятого читаемого цвета выходит палитра,
// в которой обе стороны читаются.
func FuzzPaletteAccent(f *testing.F) {
	for _, s := range []string{"#c2410c", "#C2410C", "#777777", "#ffffff", "#000000", "#c24", "c2410c", "#c2410g",
		"", "#+12345", "# 12345", "#1f6f5c\n", "#ｃ2410c"} {
		f.Add(s)
	}
	strict := regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	f.Fuzz(func(t *testing.T, s string) {
		parsed := core.Contrast(s, s) == 1
		if parsed != strict.MatchString(s) {
			t.Fatalf("%q: разобран %v", s, parsed)
		}
		p, ok := core.CustomPalette(s)
		if ok != core.AccentReadable(s) || ok && !parsed {
			t.Fatalf("%q: палитра %v", s, ok)
		}
		if !ok {
			return
		}
		if bad := accentProblem(s, p.Light); bad != "" {
			t.Fatalf("%q: %s", s, bad)
		}
		for _, side := range []core.PaletteSide{p.Light, p.Dark} {
			if bad := sideProblems(side); len(bad) > 0 {
				t.Fatalf("%q: %v", s, bad)
			}
		}
	})
}

// Сетка цветов по всему кубу RGB: каждый принятый акцент даёт читаемую палитру, отклонённых мало, и это узкая
// полоса средней яркости.
func TestPaletteCustomSweep(t *testing.T) {
	const step = 0x11
	rejected := 0
	for r := 0; r <= 0xff; r += step {
		for g := 0; g <= 0xff; g += step {
			for b := 0; b <= 0xff; b += step {
				s := fmt.Sprintf("#%02x%02x%02x", r, g, b)
				p, ok := core.CustomPalette(s)
				if !ok {
					rejected++
					continue
				}
				for _, side := range []core.PaletteSide{p.Light, p.Dark} {
					if bad := sideProblems(side); len(bad) > 0 {
						t.Fatalf("%s: %v", s, bad)
					}
				}
			}
		}
	}
	if rejected == 0 || rejected > 16*16*16/10 {
		t.Errorf("отклонено %d цветов из 4096", rejected)
	}
}
