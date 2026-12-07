package settings

// ScreenMiniApp это экран «Mini App» админки: режим бота, кнопка меню, название, иконка, полный экран и вид.
const ScreenMiniApp = "miniapp"

// Полный экран и вид Mini App.
func init() {
	registry = append(registry,
		Def{Key: "app.fullscreen", Kind: KindBool, Default: "true", Group: "bot", Screen: ScreenMiniApp,
			Desc: "Mini App на телефоне открывается на весь экран Telegram (нужен Telegram с Bot API 8.0). Выключено или компьютер: Mini App только разворачивается"},
		Def{Key: "app.style", Kind: KindString, Default: "card", Group: "bot", Screen: ScreenMiniApp,
			Desc: "Вид Mini App и кабинета на сайте, один для всех абонентов: card «Карта», wallet «Кошелёк», aura «Свет». Новый вид абонент видит при следующем открытии"},
	)
	SetCheck("app.style", func(v string) *Hint {
		switch v {
		case "card", "wallet", "aura":
			return nil
		}
		return Bad("одно из: card, wallet, aura")
	})
}
