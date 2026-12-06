package settings

// ScreenBrand это экран «Палитра» админки.
const ScreenBrand = "brand"

// Палитра бренда: набор цветов кабинета, Mini App и админки. Проверки значений ставит ядро: оно знает наборы
// и считает контраст.
func init() {
	registry = append(registry,
		Def{Key: "brand.palette", Kind: KindString, Default: "forest", Group: "brand", Screen: ScreenBrand,
			Desc: "Палитра кабинета, Mini App и админки: forest, petrol, sage, amber, graphite, ocean или custom (свой цвет из brand.accent)"},
		Def{Key: "brand.accent", Kind: KindString, Default: "#1f6f5c", Group: "brand", Screen: ScreenBrand,
			Desc: "Свой акцентный цвет для палитры custom в виде #rrggbb. Цвет, на котором ни белый, ни тёмный текст не читается, не принимается"},
	)
}
