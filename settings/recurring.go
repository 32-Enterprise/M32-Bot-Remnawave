package settings

// Настройки автоплатежа. Всё это двигает деньги абонентов, поэтому меняется через «Да» владельца.
func init() {
	registry = append(registry,
		Def{Key: "recurring.enabled", Kind: KindBool, Default: "false", Group: "recurring", Money: true,
			Desc: "Можно ли подключать автоплатёж картой или СБП. Уже подключённые согласия работают и при выключенной настройке"},
		Def{Key: "recurring.before_hours", Kind: KindInt, Default: "48", Group: "recurring", Money: true,
			Desc: "За сколько часов до окончания подписки списывать деньги по согласию (1-240). Повтор после отказа идёт через сутки"},
	)
	SetCheck("recurring.before_hours", intRange("в часах, от 1 до 240", 1, 240))
}
