package texts

// recurringDefs это тексты автоплатежа: ошибки, условия и уведомления. Экраны бота и кабинета рядом в своих файлах.
var recurringDefs = []Def{
	{Key: "err.recurring_off", Default: "Автоплатёж сейчас выключен", En: "Autopay is turned off right now"},
	{Key: "err.consent_required", Default: "Чтобы подключить автоплатёж, отметьте согласие с условиями",
		En: "To turn on autopay, tick the box to accept the terms"},
	{Key: "err.no_consent", Default: "Автоплатёж не подключён", En: "Autopay isn't turned on"},
	{Key: "err.not_recurring", Default: "Эта касса не поддерживает автоплатёж, выберите другую",
		En: "This payment method doesn't support autopay, pick another one"},

	{Key: "recurring.terms", Params: []string{"tariff", "amount", "days", "hours"},
		Default: "Автоплатёж: тариф «{tariff}», {amount} за {days} дн. Деньги списываются с карты или счёта автоматически за {hours} ч до окончания подписки. Отключить можно в любой момент одной кнопкой.",
		En:      "Autopay: plan “{tariff}”, {amount} per {days} days. The money is charged automatically {hours} h before your subscription ends. You can turn it off at any time with one tap."},

	{Key: "notify.recurring_on", Params: []string{"tariff", "amount", "days"},
		Default: "✅ Автоплатёж подключён: «{tariff}», {amount} за {days} дн. Отключить можно в разделе подписки.",
		En:      "✅ Autopay is on: “{tariff}”, {amount} per {days} days. You can turn it off in the subscription section."},
	{Key: "notify.recurring_not_saved",
		Default: "⚠️ Платёж прошёл, но касса не сохранила способ оплаты, автоплатёж не подключён. Попробуйте ещё раз другой кассой.",
		En:      "⚠️ The payment went through, but the payment method wasn't saved, so autopay isn't on. Try again with another method."},
	{Key: "notify.recurring_ok", Params: []string{"until", "amount"},
		Default: "✅ Автоплатёж: списали {amount}, подписка продлена до {until}.",
		En:      "✅ Autopay: {amount} charged, subscription extended until {until}."},
	{Key: "notify.recurring_retry", Params: []string{"amount"},
		Default: "⚠️ Автоплатёж: списать {amount} не вышло. Попробуем ещё раз через сутки, проверьте, что на карте или счёте хватает денег.",
		En:      "⚠️ Autopay: we couldn't charge {amount}. We'll try again in a day, please check there's enough money on the card or account."},
	{Key: "notify.recurring_paused_fails", Params: []string{"amount"},
		Default: "⚠️ Автоплатёж остановлен: два раза не удалось списать {amount}. Продлите подписку вручную, автоплатёж можно подключить заново при оплате.",
		En:      "⚠️ Autopay is stopped: charging {amount} failed twice. Renew your subscription manually, you can turn autopay back on when you pay."},
	{Key: "notify.recurring_paused_price", Params: []string{"tariff", "amount"},
		Default: "⚠️ Цена тарифа «{tariff}» изменилась: теперь {amount}. Автоплатёж приостановлен, пока вы не подтвердите новую сумму.",
		En:      "⚠️ The price of “{tariff}” changed: it's now {amount}. Autopay is paused until you confirm the new amount."},
	{Key: "notify.recurring_paused_tariff", Params: []string{"tariff"},
		Default: "⚠️ Вы сменили тариф, автоплатёж на «{tariff}» приостановлен. Подтвердите автоплатёж на новый тариф или отключите его.",
		En:      "⚠️ You changed your plan, so autopay for “{tariff}” is paused. Confirm autopay for the new plan or turn it off."},
}
