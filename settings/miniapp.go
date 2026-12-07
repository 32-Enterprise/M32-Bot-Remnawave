package settings

// ScreenMiniApp это экран «Mini App» админки: режим бота, кнопка меню, название, иконка и полный экран.
const ScreenMiniApp = "miniapp"

// Полный экран Mini App на телефоне.
func init() {
	registry = append(registry,
		Def{Key: "app.fullscreen", Kind: KindBool, Default: "true", Group: "bot", Screen: ScreenMiniApp,
			Desc: "Mini App на телефоне открывается на весь экран Telegram (нужен Telegram с Bot API 8.0). Выключено или компьютер: Mini App только разворачивается"},
	)
}
