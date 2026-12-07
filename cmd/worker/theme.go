package main

import (
	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/web"
)

// cssVar это имя CSS-переменной страницы для токена палитры ядра (web/src/lib/theme.css).
var cssVar = map[string]string{"surface2": "surface-2", "accentText": "accent-text"}

// pageTheme это то, что сервер вшивает в страницу: палитра и для кабинета полный экран и вид Mini App.
func pageTheme(p core.Palette, cfg core.Config) web.Theme {
	th := paletteTheme(p)
	th.Fullscreen = cfg.Bool("app.fullscreen")
	th.Style = cfg.String("app.style")
	return th
}

// paletteTheme переводит палитру ядра в переменные, которые сервер вшивает в страницу.
func paletteTheme(p core.Palette) web.Theme {
	return web.Theme{Light: themeVars(p.Light), Dark: themeVars(p.Dark)}
}

func themeVars(s core.PaletteSide) []web.Var {
	tokens := s.Tokens()
	out := make([]web.Var, 0, len(tokens))
	for _, tk := range tokens {
		name := tk.Name
		if v, ok := cssVar[name]; ok {
			name = v
		}
		out = append(out, web.Var{Name: name, Hex: tk.Hex})
	}
	return out
}
