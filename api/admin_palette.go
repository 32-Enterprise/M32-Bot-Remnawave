package api

import (
	"net/http"

	"github.com/32-Enterprise/worker/core"
)

// AdminPalette это экран «Палитра»: выбранный набор, его акцент (у своего цвета это brand.accent) и все готовые
// наборы с цветами из ядра для образцов.
type AdminPalette struct {
	Name    string        `json:"name"`
	Accent  string        `json:"accent"`
	Current PaletteView   `json:"current"`
	Sets    []PaletteView `json:"sets"`
}

// AdminPaletteReq это черновик палитры: набор и свой цвет для custom.
type AdminPaletteReq struct {
	Palette string `json:"palette"`
	Accent  string `json:"accent"`
}

// AdminPalettePreview это палитра по черновику. Problems не пусто: черновик не запишется, Palette тогда null.
type AdminPalettePreview struct {
	Palette  *PaletteView          `json:"palette"`
	Problems []AdminSettingProblem `json:"problems"`
}

func (a *adminAPI) paletteGet(_ http.ResponseWriter, _ *http.Request, _ adminCtx) (any, error) {
	cur := a.d.Core.Palette()
	accent := cur.Light.Accent
	if cur.Accent != "" {
		accent = cur.Accent
	}
	out := AdminPalette{Name: cur.Name, Accent: accent, Current: paletteView(cur), Sets: []PaletteView{}}
	for _, name := range core.PaletteNames() {
		if p, ok := core.PaletteSet(name); ok {
			out.Sets = append(out.Sets, paletteView(p))
		}
	}
	return out, nil
}

// palettePreview проверяет черновик теми же проверками, что запись brand.palette и brand.accent, и отдаёт
// палитру, какой её сделает ядро. Ничего не записывает.
func (a *adminAPI) palettePreview(w http.ResponseWriter, r *http.Request, ad adminCtx) (any, error) {
	var in AdminPaletteReq
	if err := Decode(w, r, &in); err != nil {
		return nil, err
	}
	p, problems, err := a.d.Core.PalettePreview(r.Context(), ad.Actor, in.Palette, in.Accent)
	if err != nil {
		return nil, err
	}
	out := AdminPalettePreview{Problems: []AdminSettingProblem{}}
	for _, x := range problems {
		out.Problems = append(out.Problems, AdminSettingProblem{Key: x.Key, Code: x.Code, Text: x.Text})
	}
	if len(out.Problems) == 0 {
		v := paletteView(p)
		out.Palette = &v
	}
	return out, nil
}
