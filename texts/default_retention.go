package texts

// retentionDefs это тексты удержания: мягкий доступ после окончания подписки и устройства.
var retentionDefs = []Def{
	{Key: "notify.grace_started", Params: []string{"until", "text"},
		Default: "⏳ Подписка закончилась, но связь пока работает до {until} в ограниченном режиме. {text}\nПродлите, и всё вернётся сразу.",
		En:      "⏳ Your subscription has ended, but you stay connected in a limited mode until {until}. {text}\nRenew and everything comes back right away."},
	{Key: "notify.grace_remind", Params: []string{"until"},
		Default: "⏰ Ограниченный доступ закончится {until}. Продлите подписку, чтобы VPN не отключился.",
		En:      "⏰ Your limited access ends on {until}. Renew your subscription so your VPN doesn't switch off."},
	{Key: "notify.expired_grace",
		Default: "⛔ Ограниченный доступ закончился, VPN отключён. Продлите подписку, и он заработает сразу.",
		En:      "⛔ Your limited access has ended and the VPN is off. Renew your subscription and it works again right away."},
	{Key: "status.grace", Params: []string{"date"},
		Default: "⏳ Подписка закончилась, ограниченный доступ до {date}",
		En:      "⏳ Subscription ended, limited access until {date}"},
	{Key: "app.status_grace", Params: []string{"date"},
		Default: "Подписка закончилась, ограниченный доступ до {date}",
		En:      "Subscription ended, limited access until {date}"},
}
