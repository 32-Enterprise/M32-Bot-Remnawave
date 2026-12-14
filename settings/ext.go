package settings

import (
	"net"
	"net/url"
	"strings"
)

// Свой сайт владельца (например, кабинет, где абоненты покупали раньше): бот забирает с него подписки, которые
// переезжают в бота, показывает абоненту его другие услуги на сайте, а сайт продлевает подписки в боте. Пустой
// адрес или ключ: связи нет.
func init() {
	registry = append(registry,
		Def{Key: "ext.url", Kind: KindString, Default: "", Group: "ext", Screen: ScreenSettings,
			Desc: "Адрес связи со своим сайтом. С него бот забирает подписки абонентов по Telegram ID и показывает их другие услуги, вида https://site.example/api/v1/botlink. Пусто: связи нет"},
		Def{Key: "ext.key", Kind: KindString, Default: "", Group: "ext", Secret: true, Screen: ScreenSettings,
			Desc: "Общий ключ связи с сайтом. Бот шлёт его сайту, сайт с ним продлевает подписки в боте"},
		Def{Key: "ext.ip", Kind: KindString, Default: "", Group: "ext", Screen: ScreenSettings,
			Desc: "IP сервера сайта. Продление подписки бот принимает только с него"},
		Def{Key: "ext.gift_days", Kind: KindInt, Default: "0", Group: "ext", Money: true, Screen: ScreenSettings,
			Desc: "Дней в подарок за переезд подписки с сайта в бота, от 0 до 90, один раз на абонента; 0 выключено"},
		Def{Key: "ext.traffic_hidden", Kind: KindBool, Default: "false", Group: "ext", Screen: ScreenSettings,
			Desc: "Подписка с сайта без лимита трафика для абонента. В боте и Mini App написано «без лимита», а в панели лимит остаётся, какой был на сайте. Приложение VPN показывает лимит из панели"},
	)
	SetCheck("ext.gift_days", intRange("в днях, от 0 до 90: 0 выключает подарок за переезд", 0, 90))
	SetCheck("ext.url", func(v string) *Hint {
		if v == "" {
			return nil
		}
		u, err := url.Parse(v)
		if err != nil || u.Scheme != "https" || u.Host == "" || u.RawQuery != "" || u.Fragment != "" || strings.ContainsAny(v, " \t<>\"") {
			return Bad("адрес вида https://site.example/api/v1/botlink")
		}
		return nil
	})
	SetCheck("ext.ip", func(v string) *Hint {
		if v == "" || net.ParseIP(v) != nil {
			return nil
		}
		return Bad("один IP-адрес, например 203.0.113.10")
	})
}
