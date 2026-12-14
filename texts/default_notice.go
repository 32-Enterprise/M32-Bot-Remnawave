package texts

// noticeDefs это тексты предупреждения на главной Mini App и кабинета во всех видах (app.notice_*): плашка с сутью,
// пояснением и своей кнопкой. Мягкий доступ берёт заголовок app.home_status_grace.
var noticeDefs = []Def{
	{Key: "app.notice_ended", Default: "Подписка закончилась", En: "Your plan has ended"},
	{Key: "app.notice_ended_hint", Default: "Продлите, и VPN снова заработает", En: "Renew and the VPN works again"},
	{Key: "app.notice_grace_hint", Default: "Подписка закончилась, но доступ ещё открыт. Продлите, пока он не закрылся",
		En: "Your plan has ended, but access is still open. Renew before it closes"},
	{Key: "app.notice_ending", Params: []string{"n"}, Default: "Осталось {n|день|дня|дней}", En: "{n|day|days} left"},
	{Key: "app.notice_ending_today", Default: "Подписка кончается сегодня", En: "Your plan ends today"},
	{Key: "app.notice_ending_hint", Default: "Продлите, чтобы VPN не остановился", En: "Renew so the VPN keeps working"},
	{Key: "app.notice_ending_devices", Params: []string{"n"},
		Default: "Потом VPN остановится на {n|устройстве|устройствах|устройствах}", En: "Then the VPN stops on {n|device|devices}"},
	{Key: "app.notice_no_devices", Default: "Ни одного устройства", En: "No devices yet"},
	{Key: "app.notice_no_devices_hint", Default: "Подключите телефон или компьютер, это пара минут",
		En: "Connect a phone or computer, it takes a couple of minutes"},
}
