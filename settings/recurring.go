package settings

import "errors"

// Настройки автоплатежа. Всё это двигает деньги абонентов, поэтому меняется через «Да» владельца.
func init() {
	registry = append(registry,
		Def{Key: "recurring.enabled", Kind: KindBool, Default: "false", Group: "recurring", Money: true,
			Desc: "Можно ли подключать автоплатёж картой или СБП. Уже подключённые согласия работают и при выключенной настройке"},
		Def{Key: "recurring.before_hours", Kind: KindInt, Default: "48", Group: "recurring", Money: true,
			Desc: "За сколько часов до окончания подписки списывать деньги по согласию (48-240). Повтор после отказа идёт через сутки, поэтому меньше 48 нельзя"},
	)
	SetCheck("recurring.before_hours", intRange("в часах, от 48 до 240: повтор после отказа идёт через сутки и должен успеть до окончания", 48, 240))
}

// Платный пробный период: цена, срок и режим. Цена и срок двигают деньги абонентов, поэтому меняются через «Да» владельца.
func init() {
	registry = append(registry,
		Def{Key: "trial.price", Kind: KindMoney, Default: "0", Group: "trial", Money: true,
			Desc: "Цена платного пробного периода, копейки. 0: платного пробного нет"},
		Def{Key: "trial.paid_days", Kind: KindInt, Default: "3", Group: "trial", Money: true,
			Desc: "Сколько дней длится платный пробный период (1-365)"},
		Def{Key: "trial.mode", Kind: KindString, Default: "free", Group: "trial", Money: true,
			Desc: "Какой пробный период предлагать: free бесплатный, paid платный, both оба на выбор"},
	)
	SetCheck("trial.paid_days", intRange("в днях, от 1 до 365", 1, 365))
	SetCheck("trial.mode", func(v string) error {
		switch v {
		case "free", "paid", "both":
			return nil
		}
		return errors.New("одно из: free, paid, both")
	})
}
