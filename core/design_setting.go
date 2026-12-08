package core

import (
	"net/url"
	"strings"
)

// Настройки своего дизайна Mini App.
const (
	StyleCustom     = "custom"
	setStyle        = "app.style"
	setDesignSource = "app.design_source"
	setDesignURL    = "app.design_url"
	setDesignSHA    = "app.design_sha"
	sourceURL       = "url"
)

// checkDesign держит вид «Свой» с источником: его не поставить без активного архива или адреса хостинга
// (по app.design_source) и источник не убрать, пока вид «Свой». Адрес хостинга не домен бота и не его
// поддомен: поддомен того же сайта близок к cookie и API бота. Прочие настройки читаются из cfg: при правке
// нескольких сразу это настройки, какими они станут.
func (c *Core) checkDesign(p settingPayload, cfg Config) error {
	switch p.Key {
	case setStyle, setDesignSource, setDesignURL:
	default:
		return nil
	}
	value := p.Value
	if p.Reset {
		def, _ := settingDef(p.Key)
		value = def.Default
	}
	if p.Key == setDesignURL && value != "" && c.botDomain(value) {
		return ErrDesignOwnDomain
	}
	view := draftConfig{base: cfg, over: map[string]string{p.Key: value}}
	if view.String(setStyle) != StyleCustom || designReady(view) {
		return nil
	}
	if p.Key == setStyle {
		return ErrDesignNoSource
	}
	return WithDetail(ErrDesignNoSource, "вид «Свой» включён: сначала выберите другой вид")
}

// designReady говорит, что у своего дизайна есть источник по app.design_source.
func designReady(cfg Config) bool {
	if cfg.String(setDesignSource) == sourceURL {
		return cfg.String(setDesignURL) != ""
	}
	return cfg.String(setDesignSHA) != ""
}

// botDomain говорит, что адрес на домене бота (из PUBLIC_URL) или его поддомене. Без адреса сервиса сравнивать
// не с чем.
func (c *Core) botDomain(raw string) bool {
	bot, err := url.Parse(c.pubURL)
	if err != nil || bot.Hostname() == "" {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	own := strings.TrimSuffix(strings.ToLower(bot.Hostname()), ".")
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	return host == own || strings.HasSuffix(host, "."+own)
}
