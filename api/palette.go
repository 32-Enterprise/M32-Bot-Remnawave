package api

import (
	"net/http"

	"github.com/32-Enterprise/worker/core"
)

// PaletteView это палитра бренда: набор и две стороны. Цвета #rrggbb, их считает ядро.
type PaletteView struct {
	Name  string          `json:"name"`
	Light PaletteSideView `json:"light"`
	Dark  PaletteSideView `json:"dark"`
}

// PaletteSideView это одна сторона палитры, светлая или тёмная.
type PaletteSideView struct {
	Bg         string `json:"bg"`
	Surface    string `json:"surface"`
	Surface2   string `json:"surface2"`
	Text       string `json:"text"`
	Hint       string `json:"hint"`
	Line       string `json:"line"`
	Accent     string `json:"accent"`
	AccentText string `json:"accent_text"`
	Link       string `json:"link"`
	Danger     string `json:"danger"`
	OK         string `json:"ok"`
	Warn       string `json:"warn"`
}

func paletteView(p core.Palette) PaletteView {
	return PaletteView{Name: p.Name, Light: paletteSideView(p.Light), Dark: paletteSideView(p.Dark)}
}

func paletteSideView(s core.PaletteSide) PaletteSideView {
	return PaletteSideView{Bg: s.Bg, Surface: s.Surface, Surface2: s.Surface2, Text: s.Text, Hint: s.Hint, Line: s.Line,
		Accent: s.Accent, AccentText: s.AccentText, Link: s.Link, Danger: s.Danger, OK: s.OK, Warn: s.Warn}
}

// palette отдаёт палитру без сессии: её берёт страница входа.
func (a *App) palette(_ http.ResponseWriter, _ *http.Request) (any, error) {
	return paletteView(a.Core.Palette()), nil
}
