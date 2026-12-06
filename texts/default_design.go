package texts

// designDefs это подписи Rich-экранов бота: заголовки и строки таблицы статуса.
var designDefs = []Def{
	{Key: "menu.title", Default: "Главное меню", En: "Main menu"},
	{Key: "sub.title", Default: "Моя подписка", En: "My subscription"},
	{Key: "row.sub", Default: "Подписка", En: "Subscription"},
	{Key: "row.tariff", Default: "Тариф", En: "Plan"},
	{Key: "row.until", Default: "Действует до", En: "Valid until"},
	{Key: "row.left", Default: "Осталось", En: "Left"},
	{Key: "row.days", Params: []string{"days"}, Default: "{days|день|дня|дней}", En: "{days|day|days}"},
	{Key: "row.traffic", Default: "Трафик", En: "Traffic"},
	{Key: "row.devices", Default: "Устройства", En: "Devices"},
	{Key: "row.autorenew", Default: "Автопродление", En: "Auto-renewal"},
	{Key: "row.balance", Default: "Баланс", En: "Balance"},
	{Key: "status.value.none", Default: "нет", En: "none"},
	{Key: "status.value.active", Default: "✅ активна", En: "✅ active"},
	{Key: "status.value.trial", Default: "🆓 пробная", En: "🆓 trial"},
	{Key: "status.value.expired", Default: "⛔ закончилась", En: "⛔ ended"},
	{Key: "status.value.grace", Default: "⏳ ограниченный доступ", En: "⏳ limited access"},
}
