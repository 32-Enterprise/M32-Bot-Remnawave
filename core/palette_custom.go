package core

import (
	"math"
	"strings"
)

// CustomPalette собирает палитру из своего акцента. Светлая сторона рисует кнопки этим цветом, фоны и линии общие
// с готовыми наборами (calmSide). Тёмная сторона берёт тот же оттенок светлее. На насыщенном акценте текст белый,
// если для этого хватает сдвига светлоты до 0,15 (whiteText); иначе текст белый или почти чёрный по контрасту.
// Ссылка, подсказка и цвета состояний сдвигаются по светлоте до контраста 4.5 к фону и
// поверхности, «успех» и «внимание» ещё и по тону: от акцента не ближе 30 градусов. Нечитаемый или неразобранный
// акцент (AccentReadable) не даёт палитры.
func CustomPalette(accent string) (Palette, bool) {
	acc, ok := parseHex(accent)
	if !ok || !AccentReadable(accent) {
		return Palette{}, false
	}
	return Palette{Name: PaletteCustom, Accent: acc.hex(), Light: customLight(acc), Dark: customDark(acc)}, true
}

// calmSide отдаёт общие поверхности палитры (calmLight или calmDark): фон, поверхность, вторую поверхность, текст,
// подсказку и линию. Свой цвет красит только акцент, как готовые наборы.
func calmSide(dark bool) (bg, surface, surface2, text, hint, line rgb) {
	src := calmLight
	if dark {
		src = calmDark
	}
	var c [6]rgb
	for i, f := range strings.Fields(src) {
		c[i], _ = parseHex(f)
	}
	return c[0], c[1], c[2], c[3], c[4], c[5]
}

func customLight(acc rgb) PaletteSide {
	bg, surface, surface2, text, hint, line := calmSide(false)
	return finish(whiteText(acc, bg, 0), stateLight, true, bg, surface, surface2, line, text, hint)
}

func customDark(acc rgb) PaletteSide {
	bg, surface, surface2, text, hint, line := calmSide(true)
	// Кнопка в тёмной стороне светлее, чтобы была видна на тёмном фоне, и светлеет дальше, пока текст на ней
	// не станет читаемым.
	light := acc.hsl()
	light.l = max(light.l, 0.62)
	a := readableOn(light.rgb(), 3, false, bg)
	ah := a.hsl()
	for range 101 {
		if _, k := textOn(a); k >= MinContrast {
			break
		}
		ah.l = clamp01(ah.l + 0.01)
		a = ah.rgb()
	}
	return finish(whiteText(a, bg, 3), stateDark, false, bg, surface, surface2, line, text, hint)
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

// Белый текст на акценте: насыщенность акцента от whiteSat и сдвиг светлоты не больше whiteShift сотыми.
const (
	whiteSat   = 0.5
	whiteShift = 15
)

// whiteText темнит насыщенный акцент, на котором белый текст не читается, по 0,01 светлоты, пока белый не даст
// контраст 4.5, но не больше чем на whiteShift сотых и так, чтобы кнопка на фоне bg оставалась с контрастом
// не ниже minBg. Не вышло или акцент не насыщенный: акцент как есть, текст на нём выберет textOn.
func whiteText(acc, bg rgb, minBg float64) rgb {
	h := acc.hsl()
	if h.s < whiteSat || contrast(white, acc) >= MinContrast {
		return acc
	}
	for i := 1; i <= whiteShift; i++ {
		c := hsl{h.h, h.s, h.l - float64(i)/100}.rgb()
		if contrast(c, bg) < minBg {
			break
		}
		if contrast(white, c) >= MinContrast {
			return c
		}
	}
	return acc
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
