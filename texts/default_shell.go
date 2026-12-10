package texts

// shellDefs это тексты каркаса кабинета и Mini App: вкладки, главная, экран «Ещё».
var shellDefs = []Def{
	{Key: "app.tabs", Default: "Разделы", En: "Sections"},
	{Key: "app.tab_home", Default: "Главная", En: "Home"},
	{Key: "app.tab_tariffs", Default: "Тарифы", En: "Plans"},
	{Key: "app.tab_devices", Default: "Устройства", En: "Devices"},
	{Key: "app.tab_more", Default: "Ещё", En: "More"},
	{Key: "app.days_forms", Default: "день|дня|дней", En: "day|days"},
	{Key: "app.home_devices_of", Params: []string{"n", "max"}, Default: "{n} из {max}", En: "{n} of {max}"},
	{Key: "app.home_link", Default: "Ссылка подписки", En: "Subscription link"},
	{Key: "app.home_copy", Default: "Скопировать", En: "Copy"},
	{Key: "app.home_topup", Default: "Пополнить", En: "Top up"},
	{Key: "app.home_price_from", Params: []string{"price"}, Default: "от {price}", En: "from {price}"},
	{Key: "app.home_plans", Default: "Все тарифы и сроки", En: "All plans and terms"},
	{Key: "app.home_buy_hint", Default: "Полный доступ", En: "Full access"},
	{Key: "app.home_ended", Params: []string{"date"}, Default: "закончилась {date}", En: "ended {date}"},
	{Key: "app.more_title", Default: "Ещё", En: "More"},
	{Key: "app.more_money", Default: "Подписка и оплата", En: "Subscription and payments"},
	{Key: "app.more_account", Default: "Аккаунт и помощь", En: "Account and help"},
	// Лист Worker поверх своего дизайна: alert и confirm дизайна в браузере, лист оплаты и заявки на вывод.
	{Key: "app.wd_ok", Default: "Хорошо", En: "OK"},
	{Key: "app.wd_cancel", Default: "Отмена", En: "Cancel"},
	{Key: "app.wd_close", Default: "Закрыть", En: "Close"},
	{Key: "app.wd_withdraw_ask", Params: []string{"amount", "details"}, Default: "Вывести {amount} на {details}?",
		En: "Withdraw {amount} to {details}?"},
}
