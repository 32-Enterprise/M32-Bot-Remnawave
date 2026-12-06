package settings

// Настройки подарков. Срок возврата двигает деньги покупателей, поэтому меняется через «Да» владельца.
func init() {
	registry = append(registry,
		Def{Key: "gifts.enabled", Kind: KindBool, Default: "true", Group: "gifts", Screen: ScreenDesign,
			Desc: "Можно ли покупать подарочные подписки. Уже купленные подарки получаются и при выключенных"},
		Def{Key: "gifts.ttl_days", Kind: KindInt, Default: "30", Group: "gifts", Money: true,
			Desc: "Через сколько дней незабранный подарок возвращается покупателю на баланс (1-365)"},
	)
}
