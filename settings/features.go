package settings

// Выключатели разделов бота, Mini App и кабинета. Пробный и подарки выключаются своими trial.enabled и gifts.enabled.
func init() {
	registry = append(registry,
		Def{Key: "feature.referrals", Kind: KindBool, Default: "true", Group: "features", Screen: ScreenDesign,
			Desc: "Приглашения друзей: ссылка, цифры и бонусы. Выключено: новые приглашения не записываются, бонусов нет, начисленные остаются"},
		Def{Key: "feature.promo", Kind: KindBool, Default: "true", Group: "features", Screen: ScreenDesign,
			Desc: "Ввод промокодов в боте, Mini App и по ссылке"},
		Def{Key: "feature.balance", Kind: KindBool, Default: "true", Group: "features", Screen: ScreenDesign,
			Desc: "Экран баланса, история и пополнение на свою сумму. Выключено: пополнение только на недостачу к покупке, деньги на балансе тратятся как обычно"},
		Def{Key: "feature.lang", Kind: KindBool, Default: "true", Group: "features", Screen: ScreenDesign,
			Desc: "Выбор языка абонентом. Выключено: язык берётся из Telegram"},
		Def{Key: "feature.support", Kind: KindBool, Default: "true", Group: "features", Screen: ScreenDesign,
			Desc: "Поддержка: экран и вопросы сообщением в группу"},
		Def{Key: "feature.app", Kind: KindBool, Default: "true", Group: "features", Screen: ScreenDesign,
			Desc: "Mini App и веб-кабинет: кнопка в боте, вход на сайт, API кабинета"},
		Def{Key: "feature.devices", Kind: KindBool, Default: "true", Group: "features", Screen: ScreenDesign,
			Desc: "Экран устройств: список, имена, отвязка"},
	)
}
