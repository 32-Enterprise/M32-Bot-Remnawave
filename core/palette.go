package core

import (
	"context"
	"slices"
	"strings"

	"github.com/32-Enterprise/worker/settings"
)

// Палитра бренда: готовые наборы и свой акцент (brand.palette, brand.accent). Кабинет, Mini App и админка берут
// из неё все цвета, в светлой и тёмной стороне.

// PaletteCustom это набор из своего акцента brand.accent.
const PaletteCustom = "custom"

// PaletteSide это одна сторона палитры, светлая или тёмная: 12 цветов #rrggbb.
type PaletteSide struct {
	Bg, Surface, Surface2, Text, Hint, Line, Accent, AccentText, Link, Danger, OK, Warn string
}

// Palette это набор и обе его стороны. Accent есть только у набора custom: свой цвет brand.accent маленькими
// буквами, из которого собрана палитра. Кнопки рисуются акцентом стороны, он может быть чуть темнее своего цвета.
type Palette struct {
	Name        string
	Accent      string
	Light, Dark PaletteSide
}

// PaletteToken это один цвет стороны с именем токена.
type PaletteToken struct{ Name, Hex string }

// Tokens отдаёт цвета стороны по порядку: bg, surface, surface2, text, hint, line, accent, accentText, link,
// danger, ok, warn.
func (s PaletteSide) Tokens() []PaletteToken {
	return []PaletteToken{{"bg", s.Bg}, {"surface", s.Surface}, {"surface2", s.Surface2}, {"text", s.Text},
		{"hint", s.Hint}, {"line", s.Line}, {"accent", s.Accent}, {"accentText", s.AccentText}, {"link", s.Link},
		{"danger", s.Danger}, {"ok", s.OK}, {"warn", s.Warn}}
}

// side собирает сторону из 12 цветов через пробел в порядке Tokens.
func side(colors string) PaletteSide {
	c := strings.Fields(colors)
	return PaletteSide{Bg: c[0], Surface: c[1], Surface2: c[2], Text: c[3], Hint: c[4], Line: c[5], Accent: c[6],
		AccentText: c[7], Link: c[8], Danger: c[9], OK: c[10], Warn: c[11]}
}

// Цвета состояний (ошибка, успех, внимание) общие у наборов: они значат одно и то же при любом акценте.
// Набор, у которого «успех» или «внимание» ближе 30 градусов по тону к акценту, берёт своё значение этого цвета.
const (
	stateLight = " #b3382c #2b7a4b #8f5c12"
	stateDark  = " #ff8a7a #6fd391 #e0a85a"
)

// Поверхности палитры одни на все наборы и свой цвет, отдельно для светлой и тёмной стороны: тёплый нейтральный
// фон, белые (в тёмной почти чёрные) поверхности, тонкие линии. Цвет бренда живёт только в акценте, тексте на нём
// и ссылках, фон им не красится. Порядок как в Tokens: bg, surface, surface2, text, hint, line.
const (
	calmLight = "#f6f5f1 #ffffff #efede7 #1a1a17 #63615a #e5e2da "
	calmDark  = "#0e0f11 #16171a #1d1f23 #ecebe7 #a3a29c #2a2c31 "
)

// paletteSets это готовые наборы, подобранные вручную: акцент, текст на нём, ссылка и при нужде свои состояния.
// Контраст каждого и расстояние состояний от акцента проверяют TestPaletteSetsContrast и TestPaletteStatesApart.
// forest это прежний зелёный кабинета, «успех» у него зеленее акцента; у amber «внимание» жёлтое, а не янтарное.
var paletteSets = []Palette{
	{Name: "forest",
		Light: side(calmLight + "#1f6f5c #ffffff #1f6f5c #b3382c #2a792d #8f5c12"),
		Dark:  side(calmDark + "#5fd1a7 #0b1f17 #5fd1a7 #ff8a7a #7ad373 #e0a85a")},
	{Name: "petrol",
		Light: side(calmLight + "#1d5c6e #ffffff #1d5c6e" + stateLight),
		Dark:  side(calmDark + "#6cc4d6 #0a1c21 #6cc4d6" + stateDark)},
	{Name: "sage",
		Light: side(calmLight + "#4d6b47 #ffffff #4a6744" + stateLight),
		Dark:  side(calmDark + "#a9c79f #142010 #a9c79f" + stateDark)},
	{Name: "amber",
		Light: side(calmLight + "#94560c #ffffff #8a500b #b3382c #2b7a4b #616f06"),
		Dark:  side(calmDark + "#f0b452 #1f1404 #f0b452 #ff8a7a #6fd391 #bed65c")},
	{Name: "graphite",
		Light: side(calmLight + "#3a4049 #ffffff #37506b" + stateLight),
		Dark:  side(calmDark + "#c9ced6 #16181b #b4c3d6" + stateDark)},
	{Name: "ocean",
		Light: side(calmLight + "#1f5fa8 #ffffff #1d5aa0" + stateLight),
		Dark:  side(calmDark + "#7fb3ef #0b1a2c #7fb3ef" + stateDark)},
}

// PaletteNames отдаёт имена наборов по порядку, custom последним.
func PaletteNames() []string {
	out := make([]string, 0, len(paletteSets)+1)
	for _, p := range paletteSets {
		out = append(out, p.Name)
	}
	return append(out, PaletteCustom)
}

// PaletteSet отдаёт готовый набор по имени. custom не готовый набор: его собирает CustomPalette.
func PaletteSet(name string) (Palette, bool) {
	i := slices.IndexFunc(paletteSets, func(p Palette) bool { return p.Name == name })
	if i < 0 {
		return Palette{}, false
	}
	return paletteSets[i], true
}

// AccentReadable говорит, годится ли цвет в акцент: это #rrggbb, и белый или почти чёрный текст на нём даёт
// контраст не ниже 4.5.
func AccentReadable(accent string) bool {
	c, ok := parseHex(accent)
	if !ok {
		return false
	}
	_, k := textOn(c)
	return k >= MinContrast
}

// Palette отдаёт палитру по настройкам brand.palette и brand.accent. Значение, которое проверка записи не
// пропустила бы (осталось от старой версии или вписано в базу руками), не ломает страницу: отдаётся forest.
func (c *Core) Palette() Palette {
	return paletteOf(c.cfg.String("brand.palette"), c.cfg.String("brand.accent"))
}

// paletteOf выбирает палитру по значениям brand.palette и brand.accent: свой цвет только у набора custom,
// негодное значение даёт forest. Одна логика для страниц и для превью черновика в админке.
func paletteOf(name, accent string) Palette {
	if name == PaletteCustom {
		if p, ok := CustomPalette(accent); ok {
			return p
		}
	}
	if p, ok := PaletteSet(name); ok {
		return p
	}
	return paletteSets[0]
}

// PalettePreview проверяет черновик палитры теми же проверками, что запись brand.palette и brand.accent, и отдаёт
// палитру, какой её отдаст Palette() после записи. Проблемы есть: палитра пустая. Ничего не пишет. Только владелец.
func (c *Core) PalettePreview(ctx context.Context, actor Actor, name, accent string) (Palette, []SettingProblem, error) {
	values := map[string]string{"brand.palette": name}
	if name == PaletteCustom {
		values["brand.accent"] = accent
	}
	problems, err := c.CheckSettings(ctx, actor, values)
	if err != nil || len(problems) > 0 {
		return Palette{}, problems, err
	}
	return paletteOf(name, accent), nil, nil
}

func init() {
	settings.SetCheck("brand.palette", func(v string) *settings.Hint {
		if v == PaletteCustom {
			return nil
		}
		if _, ok := PaletteSet(v); !ok {
			return settings.Bad("одно из: forest, petrol, sage, amber, graphite, ocean, custom")
		}
		return nil
	})
	settings.SetCheck("brand.accent", func(v string) *settings.Hint {
		if _, ok := parseHex(v); !ok {
			return settings.Bad("цвет в виде #rrggbb, например #1f6f5c")
		}
		if !AccentReadable(v) {
			return settings.Bad("на этом цвете не читается ни белый, ни тёмный текст: возьмите цвет темнее или светлее")
		}
		return nil
	})
}
