package settings

import (
	"net/netip"
	"net/url"
	"regexp"
	"strings"
)

// ScreenMiniApp это экран «Mini App» админки: режим бота, кнопка меню, название, иконка, полный экран и вид.
const ScreenMiniApp = "miniapp"

// Полный экран, вид Mini App и источник своего дизайна.
func init() {
	registry = append(registry,
		Def{Key: "app.fullscreen", Kind: KindBool, Default: "true", Group: "bot", Screen: ScreenMiniApp,
			Desc: "Mini App на телефоне открывается на весь экран Telegram (нужен Telegram с Bot API 8.0). Выключено или компьютер: Mini App только разворачивается"},
		Def{Key: "app.style", Kind: KindString, Default: "card", Group: "bot", Screen: ScreenMiniApp,
			Desc: "Вид Mini App и кабинета на сайте, один для всех абонентов: card «Карта», wallet «Кошелёк», aura «Свет», custom «Свой» (дизайн владельца, источник в app.design_source). Новый вид абонент видит при следующем открытии"},
		Def{Key: "app.design_source", Kind: KindString, Default: "archive", Group: "bot", Screen: ScreenMiniApp,
			Desc: "Откуда вид «Свой» берёт дизайн: archive архив, загруженный в разделе «Mini App», url свой хостинг по адресу app.design_url"},
		Def{Key: "app.design_url", Kind: KindString, Default: "", Group: "bot", Screen: ScreenMiniApp,
			Desc: "Адрес своего хостинга дизайна для вида «Свой»: https, не домен бота и не его поддомен. Хостинг видит данные абонентов, которые показывает дизайн"},
		Def{Key: "app.design_sha", Kind: KindString, Default: "", Group: "bot", Screen: ScreenMiniApp,
			Desc: "Активный архив своего дизайна (sha256 архива). Ставится только кнопкой «Сделать активным» в разделе «Mini App»"},
	)
	SetCheck("app.style", func(v string) *Hint {
		switch v {
		case "card", "wallet", "aura", "custom":
			return nil
		}
		return Bad("одно из: card, wallet, aura, custom")
	})
	SetCheck("app.design_source", func(v string) *Hint {
		if v == "archive" || v == "url" {
			return nil
		}
		return Bad("одно из: archive, url")
	})
	SetCheck("app.design_url", checkDesignURL)
	SetCheck("app.design_sha", func(v string) *Hint {
		if v == "" || shaRe.MatchString(v) {
			return nil
		}
		return Bad("sha256 архива: 64 знака 0-9 и a-f")
	})
}

var (
	shaRe = regexp.MustCompile(`^[0-9a-f]{64}$`)
	// hostRe это доменное имя латиницей: метки из букв, цифр и дефиса через точку, хотя бы одна точка.
	// Домен на кириллице записывается в punycode (xn--...).
	hostRe = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)
)

// checkDesignURL проверяет форму адреса своего хостинга: пусто или https с доменным именем, без логина в адресе
// и без знаков, которые ломают атрибут страницы. Домен бота сюда не входит: его знает ядро.
func checkDesignURL(v string) *Hint {
	if v == "" {
		return nil
	}
	hint := Bad("нужен адрес https с доменом, без логина и пробелов, пример https://design.example.com")
	if len(v) > maxLinkLen || strings.ContainsAny(v, " \t\r\n<>\"'`\\") {
		return hint
	}
	u, err := url.Parse(v)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Opaque != "" {
		return hint
	}
	host := strings.ToLower(u.Hostname())
	if _, err := netip.ParseAddr(host); err == nil || !hostRe.MatchString(host) {
		return hint
	}
	return nil
}
