package core

import "strings"

// CustomPalette собирает палитру из своего акцента. Светлая сторона рисует кнопки ровно этим цветом, фоны и линии
// слегка подкрашены его оттенком. Тёмная сторона берёт тот же оттенок светлее. Текст на акценте белый или почти
// чёрный по контрасту, ссылка, подсказка и цвета состояний сдвигаются по светлоте до контраста 4.5 к фону и
// поверхности. Нечитаемый или неразобранный акцент (AccentReadable) не даёт палитры.
func CustomPalette(accent string) (Palette, bool) {
	acc, ok := parseHex(accent)
	if !ok || !AccentReadable(accent) {
		return Palette{}, false
	}
	return Palette{Name: PaletteCustom, Light: customLight(acc), Dark: customDark(acc)}, true
}

// tint это насыщенность подкраски фонов: заметный оттенок акцента, но не цветной фон.
func tint(h hsl) float64 { return min(h.s, 0.3) / 2 }

func customLight(acc rgb) PaletteSide {
	h := acc.hsl()
	t := tint(h)
	tone := func(l float64) rgb { return hsl{h.h, t, l}.rgb() }
	bg, surface, surface2 := tone(0.955), tone(0.99), tone(0.91)
	text := readableOn(hsl{h.h, min(h.s, 0.2), 0.12}.rgb(), 7, true, bg)
	text = readableOn(text, MinContrast, true, surface2)
	return finish(acc, stateLight, true, bg, surface, surface2, tone(0.85), text, tone(0.42))
}

func customDark(acc rgb) PaletteSide {
	h := acc.hsl()
	t := tint(h)
	tone := func(l float64) rgb { return hsl{h.h, t, l}.rgb() }
	bg, surface, surface2 := tone(0.075), tone(0.11), tone(0.155)
	text := readableOn(hsl{h.h, min(h.s, 0.2), 0.91}.rgb(), 7, false, bg)
	text = readableOn(text, MinContrast, false, surface2)
	// Кнопка в тёмной стороне светлее, чтобы была видна на тёмном фоне, и светлеет дальше, пока текст на ней
	// не станет читаемым.
	light := h
	light.l = max(h.l, 0.62)
	a := readableOn(light.rgb(), 3, false, bg)
	ah := a.hsl()
	for range 101 {
		if _, k := textOn(a); k >= MinContrast {
			break
		}
		ah.l = clamp01(ah.l + 0.01)
		a = ah.rgb()
	}
	return finish(a, stateDark, false, bg, surface, surface2, tone(0.19), text, tone(0.62))
}

// finish доводит сторону: текст на акценте, ссылка из акцента, подсказка и цвета состояний с контрастом
// 4.5 к фону и поверхности. states это цвета состояний наборов через пробел. darker значит светлую сторону:
// читаемые цвета там темнеют.
func finish(acc rgb, states string, darker bool, bg, surface, surface2, line, text, hint rgb) PaletteSide {
	on := func(c rgb) string { return readableOn(c, MinContrast, darker, bg, surface).hex() }
	var st [3]string
	for i, s := range strings.Fields(states) {
		c, _ := parseHex(s)
		st[i] = on(c)
	}
	accText, _ := textOn(acc)
	return PaletteSide{Bg: bg.hex(), Surface: surface.hex(), Surface2: surface2.hex(), Text: text.hex(),
		Hint: on(hint), Line: line.hex(), Accent: acc.hex(), AccentText: accText.hex(), Link: on(acc),
		Danger: st[0], OK: st[1], Warn: st[2]}
}
