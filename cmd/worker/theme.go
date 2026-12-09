package main

import (
	"context"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/web"
)

// cssVar это имя CSS-переменной страницы для токена палитры ядра (web/src/lib/theme.css).
var cssVar = map[string]string{"surface2": "surface-2", "accentText": "accent-text"}

// themeSource это ядро для страницы: палитра, свой дизайн и название сервиса.
type themeSource interface {
	Palette() core.Palette
	ActiveDesign() (core.DesignChoice, bool)
	AppName(lang string) string
	AppIconURL(ctx context.Context) string
}

// pageTheme это то, что сервер вшивает в страницу: палитра и для кабинета полный экран, вид Mini App и свой дизайн.
// origin это источник сервиса: из него CSP кабинета пускает во фрейм архив своего дизайна. Адрес своего хостинга
// идёт в CSP админки для превью при любом виде.
func pageTheme(src themeSource, cfg core.Config, origin string) web.Theme {
	th := paletteTheme(src.Palette())
	th.Origin = origin
	th.Name = src.AppName("") // страница отдаётся до входа: язык по умолчанию
	th.Icon = src.AppIconURL(context.Background())
	th.Fullscreen = cfg.Bool("app.fullscreen")
	th.Style = cfg.String("app.style")
	th.Hosting = cfg.String("app.design_url")
	if d, ok := src.ActiveDesign(); ok {
		th.Design = web.DesignSource{Source: d.Source, URL: d.URL}
	}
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
