package core

import (
	"math"
	"strconv"
)

// Цвета палитры: разбор #rrggbb, яркость и контраст по WCAG 2, перевод в HSL и обратно.

// rgb это цвет по 8 бит на канал.
type rgb struct{ r, g, b uint8 }

// MinContrast это наименьший контраст текста к фону, который палитра допускает (WCAG AA для обычного текста).
const MinContrast = 4.5

var (
	white     = rgb{0xff, 0xff, 0xff}
	nearBlack = rgb{0x11, 0x11, 0x11} // «почти чёрный» текст на светлом акценте
)

// parseHex разбирает цвет строго в виде #rrggbb, буквы любого регистра. Другие записи (#rgb, имена, rgb()) не
// принимаются: в CSS и в страницу уходит только то, что разобрано здесь.
func parseHex(s string) (rgb, bool) {
	if len(s) != 7 || s[0] != '#' {
		return rgb{}, false
	}
	var ch [3]uint8
	for i := range ch {
		n, err := strconv.ParseUint(s[1+2*i:3+2*i], 16, 8)
		if err != nil {
			return rgb{}, false
		}
		ch[i] = uint8(n)
	}
	return rgb{ch[0], ch[1], ch[2]}, true
}

// hex отдаёт цвет как #rrggbb маленькими буквами.
func (c rgb) hex() string {
	const digits = "0123456789abcdef"
	b := []byte{'#', 0, 0, 0, 0, 0, 0}
	for i, v := range []uint8{c.r, c.g, c.b} {
		b[1+2*i], b[2+2*i] = digits[v>>4], digits[v&0xf]
	}
	return string(b)
}

// luminance это относительная яркость цвета по WCAG 2.
func (c rgb) luminance() float64 {
	lin := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(c.r) + 0.7152*lin(c.g) + 0.0722*lin(c.b)
}

// contrast это контраст двух цветов по WCAG 2: от 1 до 21, порядок не важен.
func contrast(a, b rgb) float64 {
	la, lb := a.luminance(), b.luminance()
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// Contrast это контраст двух цветов #rrggbb по WCAG 2. Неразобранный цвет даёт 0.
func Contrast(a, b string) float64 {
	ca, ok1 := parseHex(a)
	cb, ok2 := parseHex(b)
	if !ok1 || !ok2 {
		return 0
	}
	return contrast(ca, cb)
}

// textOn выбирает текст для акцента: белый или почти чёрный, у кого контраст выше, и сам этот контраст.
func textOn(c rgb) (rgb, float64) {
	w, k := contrast(white, c), contrast(nearBlack, c)
	if w >= k {
		return white, w
	}
	return nearBlack, k
}

// hsl это цвет в HSL: оттенок в градусах, насыщенность и светлота от 0 до 1.
type hsl struct{ h, s, l float64 }

func (c rgb) hsl() hsl {
	r, g, b := float64(c.r)/255, float64(c.g)/255, float64(c.b)/255
	hi, lo := max(r, g, b), min(r, g, b)
	out := hsl{l: (hi + lo) / 2}
	d := hi - lo
	if d == 0 {
		return out
	}
	out.s = d / (1 - math.Abs(2*out.l-1))
	switch hi {
	case r:
		out.h = math.Mod((g-b)/d+6, 6)
	case g:
		out.h = (b-r)/d + 2
	default:
		out.h = (r-g)/d + 4
	}
	out.h *= 60
	return out
}

func (c hsl) rgb() rgb {
	l, s := clamp01(c.l), clamp01(c.s)
	ch := (1 - math.Abs(2*l-1)) * s
	x := ch * (1 - math.Abs(math.Mod(c.h/60, 2)-1))
	var r, g, b float64
	switch h := math.Mod(c.h, 360); {
	case h < 60:
		r, g = ch, x
	case h < 120:
		r, g = x, ch
	case h < 180:
		g, b = ch, x
	case h < 240:
		g, b = x, ch
	case h < 300:
		r, b = x, ch
	default:
		r, b = ch, x
	}
	m := l - ch/2
	to := func(v float64) uint8 { return uint8(math.Round(clamp01(v+m) * 255)) }
	return rgb{to(r), to(g), to(b)}
}

func clamp01(v float64) float64 { return min(max(v, 0), 1) }

// hueDelta это разница тонов a и b по кругу со знаком: от -180 до 180 градусов, плюс значит, что a дальше по кругу.
func hueDelta(a, b float64) float64 {
	return math.Mod(a-b+540, 360) - 180
}

// readableOn сдвигает светлоту цвета (темнее на светлом фоне, светлее на тёмном), пока контраст к каждому фону
// не станет не ниже want. Крайние светлоты это чёрный и белый: с ними контраст к фонам палитры выше 7, так что
// сдвиг всегда кончается.
func readableOn(c rgb, want float64, darker bool, bgs ...rgb) rgb {
	h := c.hsl()
	step := 0.01
	if darker {
		step = -step
	}
	for range 101 {
		if worst(c, bgs) >= want {
			break
		}
		h.l = clamp01(h.l + step)
		c = h.rgb()
	}
	return c
}

func worst(c rgb, bgs []rgb) float64 {
	low := 21.0
	for _, bg := range bgs {
		low = min(low, contrast(c, bg))
	}
	return low
}
