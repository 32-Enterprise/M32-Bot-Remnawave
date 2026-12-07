package core

import (
	"math"
	"strings"
)

// CustomPalette собирает палитру из своего акцента. Светлая сторона рисует кнопки ровно этим цветом, фоны и линии
// слегка подкрашены его оттенком. Тёмная сторона берёт тот же оттенок светлее. Текст на акценте белый или почти
// чёрный по контрасту, ссылка, подсказка и цвета состояний сдвигаются по светлоте до контраста 4.5 к фону и
// поверхности, «успех» и «внимание» ещё и по тону: от акцента не ближе 30 градусов. Нечитаемый или неразобранный
// акцент (AccentReadable) не даёт палитры.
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
// читаемые цвета там темнеют. «Успех» и «внимание» отходят от акцента по тону (apart).
func finish(acc rgb, states string, darker bool, bg, surface, surface2, line, text, hint rgb) PaletteSide {
	on := func(c rgb) string { return readableOn(c, MinContrast, darker, bg, surface).hex() }
	var st [3]string
	for i, s := range strings.Fields(states) {
		c, _ := parseHex(s)
		if i == 0 {
			st[i] = on(c)
			continue
		}
		danger, _ := parseHex(st[0])
		st[i] = apart(c, acc, danger, darker, bg, surface).hex()
	}
	accText, _ := textOn(acc)
	return PaletteSide{Bg: bg.hex(), Surface: surface.hex(), Surface2: surface2.hex(), Text: text.hex(),
		Hint: on(hint), Line: line.hex(), Accent: acc.hex(), AccentText: accText.hex(), Link: on(acc),
		Danger: st[0], OK: st[1], Warn: st[2]}
}

// stateGap это расстояние по тону между цветом состояния и акцентом, до которого сдвигается состояние, в градусах:
// нужно не меньше 30, градус сверху это запас на погрешность счёта.
const stateGap = 31

// apart отодвигает тон цвета состояния от тона акцента, пока между ними меньше stateGap, и доводит светлоту до
// контраста 4.5 к фонам. Если сдвиг от акцента привёл бы «внимание» к цвету ошибки danger, тон идёт в другую сторону.
func apart(c, acc, danger rgb, darker bool, bgs ...rgb) rgb {
	a := acc.hsl().h
	dir := 1.0
	if hueDelta(c.hsl().h, a) < 0 {
		dir = -1
	}
	out, moved := shiftHue(c, a, dir, darker, bgs)
	if moved && math.Abs(hueDelta(out.hsl().h, danger.hsl().h)) < stateGap {
		out, _ = shiftHue(c, a, -dir, darker, bgs)
	}
	return out
}

// shiftHue сдвигает тон по градусу в сторону dir, пока до тона a меньше stateGap. Расстояние меряется у готового
// цвета: округление каналов немного сдвигает тон. moved: тон пришлось сдвинуть.
func shiftHue(c rgb, a, dir float64, darker bool, bgs []rgb) (out rgb, moved bool) {
	h := c.hsl()
	out = readableOn(c, MinContrast, darker, bgs...)
	for range 180 {
		if math.Abs(hueDelta(out.hsl().h, a)) >= stateGap {
			break
		}
		moved = true
		h.h = math.Mod(h.h+dir+360, 360)
		out = readableOn(h.rgb(), MinContrast, darker, bgs...)
	}
	return out, moved
}
