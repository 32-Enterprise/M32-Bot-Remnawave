package settings

// Режим бота: кнопками в чате или через Mini App.
func init() {
	registry = append(registry,
		Def{Key: "bot.mode", Kind: KindString, Default: "text", Group: "bot", Screen: ScreenMiniApp,
			Desc: "Как абонент пользуется ботом: text кнопками в чате, app через Mini App (на любой экран меню бот присылает одно сообщение с кнопкой «Открыть»). Для app нужны включённый раздел Mini App и адрес сервиса на https"},
	)
	SetCheck("bot.mode", func(v string) *Hint {
		switch v {
		case "text", "app":
			return nil
		}
		return Bad("одно из: text, app")
	})
}
