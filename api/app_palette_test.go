package api

import "testing"

// Палитру видит и страница входа: адрес открыт без сессии. Свой цвет из настроек уходит в ответ и в главную.
func TestPaletteOpen(t *testing.T) {
	e := newAppEnv(t)
	rec := e.req("GET", "/api/app/palette", "")
	if rec.Code != 200 {
		t.Fatalf("палитра без входа: %d %s", rec.Code, rec.Body)
	}
	golden(t, "palette_forest", rec.Body.Bytes())

	for k, v := range map[string]string{"brand.palette": "custom", "brand.accent": "#c2410c"} {
		if err := e.cfg.Set(k, v); err != nil {
			t.Fatal(err)
		}
	}
	var p PaletteView
	decode(t, e.req("GET", "/api/app/palette", ""), &p)
	if p.Name != "custom" || p.Light.Accent != "#c2410c" || p.Light.AccentText != "#ffffff" {
		t.Errorf("свой цвет: %+v", p)
	}
	var me MeResponse
	decode(t, e.as(e.login(11), "GET", "/api/app/me", ""), &me)
	if me.Palette != p {
		t.Errorf("палитра главной %+v, ждали %+v", me.Palette, p)
	}
}

// Насыщенный свой цвет, на котором белый текст читается после небольшого сдвига светлоты: кнопка того же тона
// чуть темнее, текст на ней белый. Админка показывает в поле свой цвет как его задал владелец.
func TestPaletteWhiteOnBlue(t *testing.T) {
	e := newAppEnv(t)
	for k, v := range map[string]string{"brand.palette": "custom", "brand.accent": "#3b82f6"} {
		if err := e.cfg.Set(k, v); err != nil {
			t.Fatal(err)
		}
	}
	rec := e.req("GET", "/api/app/palette", "")
	golden(t, "palette_custom_blue", rec.Body.Bytes())
	var p PaletteView
	decode(t, rec, &p)
	if p.Light.AccentText != "#ffffff" || p.Light.Accent == "#3b82f6" {
		t.Errorf("синий бренд: %+v", p.Light)
	}
}
