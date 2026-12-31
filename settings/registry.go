package settings

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

// Kind это тип настройки.
type Kind int

const (
	KindBool     Kind = iota // true или false
	KindInt                  // целое число
	KindString               // строка
	KindDuration             // промежуток времени, например 72h
	KindMoney                // деньги в копейках, целое число
)

func (k Kind) String() string {
	switch k {
	case KindBool:
		return "bool"
	case KindInt:
		return "int"
	case KindString:
		return "string"
	case KindDuration:
		return "duration"
	case KindMoney:
		return "money"
	}
	return "unknown"
}

// Def описывает одну настройку. Настроек вне реестра не существует.
type Def struct {
	Key     string
	Kind    Kind
	Default string // умолчание в том же виде, в каком значение хранится в базе
	Desc    string
	Group   string
	// Money значит, что настройка меняет деньги или куда они идут (реквизиты, курсы, проценты, цены, адреса касс):
	// её меняют только через «Да» владельца в Telegram.
	Money  bool
	Secret bool // секрет хранится в базе зашифрованным и наружу целиком не отдаётся
	// Restart значит, что процесс читает настройку один раз при старте: новое значение действует после перезапуска.
	Restart bool
	// Screen это экран админки, на котором настройку правят (Screen*). Пусто: правят в общих «Настройках».
	Screen string
	// Choices это варианты настройки-выбора: другие значения не принимаются, админка показывает список.
	Choices []Choice
	// When это условие «ключ=значение»: настройка действует только при таком значении выбора (или флага true),
	// в другом админка её не показывает. Несколько условий через «&» действуют все сразу. Пусто: действует всегда.
	When string
}

// Экраны админки, у которых есть свои настройки. ScreenSettings это сами «Настройки»: так помечены ключи,
// которые там правят особо (поддержка и подключение в «Бот и оформление», токен бота в опасных действиях «Системы»).
const (
	ScreenGateways    = "gateways"
	ScreenNotify      = "notify"
	ScreenDesign      = "design"
	ScreenSettings    = "settings"
	ScreenMaintenance = "maintenance"
)

// Ошибки, по которым вызывающий отличает отказы.
var (
	ErrUnknownKey = errors.New("настройки с таким ключом нет")
	ErrBadValue   = errors.New("значение не подходит к типу настройки")
	// ErrSecretNeedsConfirm значит, что секрет нельзя записать обычной правкой, только подтверждением владельца.
	ErrSecretNeedsConfirm = errors.New("секрет меняется только подтверждением владельца")
)

// registry это весь список настроек. Новые ключи добавляют сюда.
var registry = base

// AddGateway добавляет в реестр общие настройки кассы (включена, название, порядок, пределы) и её собственные,
// например ключи. Касса зовёт его в init своего файла, поэтому новая касса не правит этот реестр.
// Зовётся только при старте программы, до чтения настроек.
func AddGateway(name, title string, extra ...Def) {
	for i := range extra {
		// Всё, что касса настраивает сама (ключи, адреса, магазин), ведёт деньги: только title и sort безобидны.
		extra[i].Money = !strings.HasSuffix(extra[i].Key, ".title") && !strings.HasSuffix(extra[i].Key, ".sort")
	}
	for _, d := range append(gatewayDefs(name, title), extra...) {
		if _, ok := find(d.Key); !ok {
			registry = append(registry, d)
		}
	}
	// Экран «Кассы» показывает все ключи с именем кассы в начале, и те, что заведены в общем реестре (stars.rate).
	for i := range registry {
		if strings.HasPrefix(registry[i].Key, name+".") {
			registry[i].Screen = ScreenGateways
		}
	}
}

// gatewayDefs описывает общие настройки кассы: включена, название, порядок, пределы суммы.
func gatewayDefs(name, title string) []Def {
	g := "pay." + name
	return []Def{
		{Key: name + ".enabled", Kind: KindBool, Default: "false", Group: g, Money: true, Desc: "Показывать ли кассу абонентам"},
		{Key: name + ".title", Kind: KindString, Default: title, Group: g, Desc: "Название кассы для абонента"},
		{Key: name + ".sort", Kind: KindInt, Default: "0", Group: g, Desc: "Порядок в списке касс, меньше значит выше"},
		{Key: name + ".min", Kind: KindMoney, Default: "0", Group: g, Money: true, Desc: "Минимальная сумма пополнения, копейки, 0 без предела"},
		{Key: name + ".max", Kind: KindMoney, Default: "0", Group: g, Money: true, Desc: "Максимальная сумма пополнения, копейки, 0 без предела"},
	}
}

var base = []Def{
	{Key: "pay.pending_hours", Kind: KindInt, Default: "24", Group: "pay",
		Desc: "Через сколько часов неоплаченный платёж считается истёкшим"},
	{Key: "trial.enabled", Kind: KindBool, Default: "true", Group: "trial", Screen: ScreenDesign,
		Desc: "Выдавать ли пробный период новым абонентам"},
	{Key: "mail.enabled", Kind: KindBool, Default: "false", Group: "mail",
		Desc: "Вход по почте и письма абонентам. Работает, когда настроен SMTP-сервер"},
	{Key: "mail.host", Kind: KindString, Default: "", Group: "mail", Money: true,
		Desc: "Адрес SMTP-сервера, например smtp.example.com. Меняется только подтверждением владельца: через него идут коды входа"},
	{Key: "mail.port", Kind: KindInt, Default: "587", Group: "mail", Money: true,
		Desc: "Порт SMTP-сервера: 587 для STARTTLS, 465 для TLS"},
	{Key: "mail.security", Kind: KindString, Default: "starttls", Group: "mail", Money: true,
		Desc: "Защита соединения: starttls, tls или none (без шифрования, только для сервера на этой же машине)"},
	{Key: "mail.user", Kind: KindString, Default: "", Group: "mail", Money: true,
		Desc: "Логин на SMTP-сервере. Пусто: без входа"},
	{Key: "mail.password", Kind: KindString, Default: "", Group: "mail", Secret: true,
		Desc: "Пароль на SMTP-сервере. Хранится зашифрованным, наружу не отдаётся, меняется подтверждением владельца"},
	{Key: "mail.from", Kind: KindString, Default: "", Group: "mail", Money: true,
		Desc: "Адрес отправителя, например no-reply@example.com. Для него нужны SPF и DKIM (docs/install.md)"},
	{Key: "mail.from_name", Kind: KindString, Default: "", Group: "mail",
		Desc: "Имя отправителя в письмах. Пусто: название сервиса"},
	{Key: "mail.fail_per_hour", Kind: KindInt, Default: "300", Group: "mail", Money: true,
		Desc: "Сколько неверных кодов входа по всей базе за час терпит сервер. Выше: проверки кодов закрыты до конца часа, владельцу приходит тревога. 0: без потолка"},
	{Key: "mail.per_minute", Kind: KindInt, Default: "30", Group: "mail", Money: true,
		Desc: "Сколько писем с кодом входа сервер отправляет за минуту всего. Защита ящика отправителя от массового перебора адресов"},
	{Key: "mail.block_disposable", Kind: KindBool, Default: "false", Group: "mail", Money: true,
		Desc: "Не принимать адреса сервисов одноразовой почты из встроенного списка"},
	{Key: "mail.block_domains", Kind: KindString, Default: "", Group: "mail", Money: true,
		Desc: "Свои запрещённые почтовые домены через запятую, например spam.example. Поддомены тоже закрыты"},
	{Key: "trial.auto", Kind: KindBool, Default: "false", Group: "trial",
		Desc: "Пробный включается сам при первом /start. Человек заходит в бота и в Mini App уже с пробным, ссылка подарка пробный не включает"},
	{Key: "trial.email", Kind: KindBool, Default: "false", Group: "trial",
		Desc: "Выдавать ли пробный период абонентам без Telegram (вход по почте). Завести почту проще, чем Telegram, поэтому по умолчанию выключено. Если задан канал пробного периода, таким абонентам пробный не выдаётся: подписку на канал по почте не проверить"},
	{Key: "trial.days", Kind: KindInt, Default: "3", Group: "trial",
		Desc: "Сколько дней длится пробный период"},
	{Key: "trial.traffic_gb", Kind: KindInt, Default: "5", Group: "trial",
		Desc: "Лимит трафика пробного периода, ГБ, от 0 до 10000: 0 без лимита"},
	{Key: "trial.traffic_hidden", Kind: KindBool, Default: "false", Group: "trial",
		Desc: "Пробный без лимита трафика для абонента. В боте и Mini App написано «без лимита», а в панели стоит лимит trial.traffic_gb, чтобы пробный не выкачивали. Приложение VPN показывает лимит из панели"},
	{Key: "trial.devices", Kind: KindInt, Default: "1", Group: "trial",
		Desc: "Сколько устройств можно подключить в пробный период, от 0 до 1000: 0 без лимита"},
	{Key: "trial.squads", Kind: KindString, Default: "", Group: "trial",
		Desc: "Сквады пробного периода через запятую (UUID групп серверов в Remnawave)"},
	{Key: "trial.channel", Kind: KindString, Default: "", Group: "trial",
		Desc: "Канал, на который надо подписаться перед пробным периодом: @имя или -100…. Пусто: без проверки. Бот должен быть админом канала"},
	{Key: "trial.channel_url", Kind: KindString, Default: "", Group: "trial",
		Desc: "Ссылка на канал для кнопки, если канал закрытый: https://t.me/+…. Для открытого хватит @имени"},
	{Key: "trial.max_per_hour", Kind: KindInt, Default: "30", Group: "trial",
		Desc: "Сколько пробных периодов выдать за час всем вместе, 0 без предела. Поток новых аккаунтов упрётся в предел"},
	{Key: "notify.payments", Kind: KindBool, Default: "true", Group: "notify", Screen: ScreenNotify,
		Desc: "Слать в группу тему «Платежи»"},
	{Key: "notify.trials", Kind: KindBool, Default: "true", Group: "notify", Screen: ScreenNotify,
		Desc: "Слать в группу тему «Пробные»"},
	{Key: "notify.new", Kind: KindBool, Default: "true", Group: "notify", Screen: ScreenNotify,
		Desc: "Слать в группу тему «Новые»"},
	{Key: "notify.support", Kind: KindBool, Default: "true", Group: "notify", Screen: ScreenNotify,
		Desc: "Слать в группу тему «Поддержка»"},
	{Key: "notify.errors", Kind: KindBool, Default: "true", Group: "notify", Screen: ScreenNotify,
		Desc: "Слать в группу тему «Ошибки»"},
	{Key: "notify.security", Kind: KindBool, Default: "true", Group: "notify", Screen: ScreenNotify,
		Desc: "Слать в группу тему «Безопасность (выключить нельзя)»"},
	{Key: "notify.summary", Kind: KindBool, Default: "true", Group: "notify", Screen: ScreenNotify,
		Desc: "Слать в группу тему «Сводка за день»"},
	{Key: "grace.enabled", Kind: KindBool, Default: "false", Group: "grace",
		Desc: "Мягкий доступ: после окончания платной подписки абонент ещё несколько дней сидит на отдельном скваде с малым лимитом. Включается только при заполненных сквадах"},
	{Key: "grace.days", Kind: KindInt, Default: "3", Group: "grace",
		Desc: "Сколько дней длится мягкий доступ, от 1 до 30"},
	{Key: "grace.traffic_gb", Kind: KindInt, Default: "1", Group: "grace",
		Desc: "Лимит трафика мягкого доступа, ГБ, от 1 до 1000"},
	{Key: "grace.squads", Kind: KindString, Default: "", Group: "grace",
		Desc: "Сквады мягкого доступа через запятую (UUID групп серверов в Remnawave)"},
	{Key: "grace.text", Kind: KindString, Default: "", Group: "grace",
		Desc: "Что доступно в мягком доступе: добавляется к сообщению о его начале, до 500 знаков"},
	{Key: "autorenew.days_before", Kind: KindInt, Default: "1", Group: "notify",
		Desc: "За сколько дней до окончания продлевать подписку с баланса"},
	{Key: "ref.reward", Kind: KindString, Default: refMoneyValue, Group: "referral", Money: true, Choices: refRewards,
		Desc: "Чем награждать за друга. Деньги на баланс по настройкам ниже или дни подписки пригласившему, работает только выбранное"},
	{Key: "ref.first_percent", Kind: KindInt, Default: "10", Group: "referral", Money: true, When: refMoney,
		Desc: "Процент пригласившему с первой покупки приглашённого, от части цены, оплаченной настоящими деньгами"},
	{Key: "ref.first_fixed", Kind: KindMoney, Default: "0", Group: "referral", Money: true, When: refMoney,
		Desc: "Фиксированный бонус пригласившему за первую покупку приглашённого, копейки. Приходит, когда оплаты приглашённого дошли до этой суммы"},
	{Key: "ref.each_percent", Kind: KindInt, Default: "0", Group: "referral", Money: true, When: refMoney,
		Desc: "Процент пригласившему с каждой следующей покупки приглашённого, от настоящих денег, 0 выключено"},
	{Key: "ref.welcome_bonus", Kind: KindMoney, Default: "0", Group: "referral", Money: true, When: refMoney,
		Desc: "Бонус приглашённому после его первой оплаты, копейки. Вернул оплату и стал ниже порога: бонус снимается"},
	{Key: "ref.min_paid", Kind: KindMoney, Default: "0", Group: "referral", Money: true, When: refMoney,
		Desc: "Бонусы рефералки только после оплат приглашённого на эту сумму, копейки; порог не меньше бонуса приглашённому, при 0 он равен этому бонусу"},
	{Key: "ref.days", Kind: KindInt, Default: "7", Group: "referral", Money: true, When: "ref.reward=days",
		Desc: "Дни подписки пригласившему за первую покупку друга. От 0 до 90, 0 выключено. Продлевают его подписку, даже закончившуюся; если подписки не было, не начисляются. Друг вернул оплату: дни снимаются"},
	{Key: "ref.withdraw", Kind: KindBool, Default: "false", Group: "referral", Money: true, When: refMoney,
		Desc: "Абоненты могут выводить деньги, заработанные на друзьях: оставляют заявку с реквизитами, сумма замораживается на балансе. Вы переводите сами вне бота и отмечаете заявку в разделе «Выводы»"},
	{Key: "ref.withdraw_min", Kind: KindMoney, Default: "50000", Group: "referral", Money: true, When: refMoney,
		Desc: "Наименьшая сумма вывода, копейки, не меньше 1 ₽"},
	{Key: "ref.withdraw_hold_days", Kind: KindInt, Default: "14", Group: "referral", Money: true, When: refMoney + "&ref.withdraw=true",
		Desc: "Через сколько дней после начисления бонус за друга можно вывести, от 0 до 90. Тратить его на подписку можно сразу, но покупки сначала уменьшают то, что уже можно вывести. Пока платёж друга можно вернуть, деньги за него не уйдут"},
	{Key: "summary.hour", Kind: KindInt, Default: "9", Group: "notify", Screen: ScreenNotify,
		Desc: "В котором часу (0-23, по времени сервера) слать в тему «Сводка» итог вчерашнего дня"},
	{Key: "summary.tz", Kind: KindString, Default: "Europe/Moscow", Group: "notify", Screen: ScreenNotify,
		Desc: "Часовой пояс дней в сводке и итоге дня, например Europe/Moscow или UTC"},
	{Key: "remind.days", Kind: KindString, Default: "3,1", Group: "notify", Screen: ScreenNotify,
		Desc: "За сколько дней до окончания напоминать, через запятую"},
	{Key: "remind.trial_hours", Kind: KindInt, Default: "0", Group: "notify", Screen: ScreenNotify,
		Desc: "За сколько часов до конца пробного напомнить. 0: не напоминать. Чтобы включить, поставьте число часов меньше срока пробного, например 3, но не больше 72"},
	{Key: "notify.connect_minutes", Kind: KindInt, Default: "0", Group: "notify", Screen: ScreenNotify,
		Desc: "Через сколько минут спросить, получилось ли подключиться. 0: не спрашивать. Чтобы включить, поставьте, например, 15: если за это время после выдачи подписки абонент ни разу не подключился, бот спросит и предложит помощь. Не больше 1440"},
	{Key: "addons.traffic", Kind: KindString, Default: "", Group: "pay", Money: true,
		Desc: "Пакеты докупки трафика: гигабайты и цена в копейках через двоеточие, пакеты через запятую, например 10:15000,50:50000. Пусто: докупки нет"},
	{Key: "addons.device_month", Kind: KindMoney, Default: "0", Group: "pay", Money: true,
		Desc: "Цена одного дополнительного устройства за 30 дней в копейках, 0: докупки устройств нет"},
	{Key: "stars.subscription", Kind: KindBool, Default: "false", Group: "pay", Money: true,
		Desc: "Автоплатёж звёздами: Telegram сам списывает звёзды раз в 30 дней за 30-дневный срок тарифа"},
	{Key: "pay.presets", Kind: KindString, Default: "100,250,500,1000", Group: "pay",
		Desc: "Готовые суммы пополнения в рублях через запятую"},
	{Key: "stars.rate", Kind: KindMoney, Default: "150", Group: "pay", Money: true,
		Desc: "Сколько копеек стоит одна звезда Telegram"},
	{Key: "connect.apps", Kind: KindString, Default: "happ,v2raytun", Group: "bot", Screen: ScreenSettings,
		Desc: "Приложения на экране подключения через запятую, первое главное. Лучше одно-два"},
	{Key: "connect.other", Kind: KindString, Default: "", Group: "bot", Screen: ScreenSettings,
		Desc: "Ссылка под приложениями на экране подключения. Строкой «Текст | ссылка», ссылка https:// или t.me/, например «Другие протоколы | https://cabinet.example». Пусто: не показывается"},
	{Key: "more.links", Kind: KindString, Default: "", Group: "bot", Screen: ScreenSettings,
		Desc: "Свои ссылки в «Ещё» Mini App. До 5 через «;», каждая «Текст | ссылка», ссылка https:// или t.me/, например «Личный кабинет | https://cabinet.example; Канал | t.me/channel»"},
	{Key: "app.miniapp", Kind: KindBool, Default: "false", Group: "bot", Screen: ScreenMiniApp,
		Desc: "Кнопка меню бота открывает Mini App (кабинет). Выключено: обычный список команд"},
	{Key: "app.name", Kind: KindString, Default: "", Group: "bot", Screen: ScreenMiniApp,
		Desc: "Название сервиса: в Mini App, на кнопке «Открыть», в письмах и под иконкой на экране телефона, до 45 знаков. Пусто: имя бота. Иконку загружают в разделе «Mini App»"},
	{Key: "bot.button_emoji", Kind: KindString, Default: "", Group: "bot", Screen: ScreenDesign,
		Desc: "Устарела, значки теперь в bot.buttons (поле icon). Пока у кнопки нет своего значка там, берётся отсюда: ключ кнопки и id custom emoji через равно, пары через запятую"},
	{Key: "bot.buttons", Kind: KindString, Default: "", Group: "bot", Screen: ScreenDesign,
		Desc: "Оформление кнопок бота, JSON по ключу кнопки: emoji (обычный эмодзи вместо эмодзи из текста, «-» убирает), icon (id Premium-эмодзи), style (primary, success, danger), hide (скрыть). Удобнее править в разделе «Оформление»"},
	{Key: "bot.menu", Kind: KindString, Default: "", Group: "bot", Screen: ScreenDesign,
		Desc: "Раскладка главного меню, JSON рядов по 1-3 пункта: sub, con, buy, bal, ref, promo, help, gf, lang, trial, app (открыть Mini App) и свои c:1 … c:10. Нужны buy и sub. Пусто: меню как было. Удобнее править в разделе «Оформление»"},
	{Key: "bot.custom", Kind: KindString, Default: "", Group: "bot", Screen: ScreenDesign,
		Desc: "Свои пункты меню, до 10: id, text, emoji, style и ровно одно из url (https:// или t.me/) и страницы (title до 64, body до 3000 символов). В меню попадают через c:id в bot.menu"},
	{Key: "bot.polling", Kind: KindBool, Default: "false", Group: "bot", Restart: true,
		Desc: "Опрос getUpdates вместо вебхука: для запуска на своём компьютере без https. Применяется после перезапуска"},
	{Key: "support.contact", Kind: KindString, Default: "", Group: "bot", Screen: ScreenSettings,
		Desc: "Контакт поддержки: @имя или ссылка. Его видят заблокированные абоненты, а если админ-группа не привязана, все. Пусто: текст без контакта"},
	{Key: "maintenance.on", Kind: KindBool, Default: "false", Group: "bot", Screen: ScreenMaintenance,
		Desc: "Техработы: абоненты видят текст о работах, админы пользуются ботом. Оплаты и панель работают"},
	{Key: "lang.default", Kind: KindString, Default: "ru", Group: "texts",
		Desc: "Язык текстов, если нужного перевода нет"},
	{Key: "admin.allow_ips", Kind: KindString, Default: "", Group: "http",
		Desc: "С каких адресов можно открывать админку: IP и сети через запятую, например 203.0.113.5, 10.0.0.0/8. Пусто: с любых. Меняется только через «Да» владельца"},
	{Key: "legal.offer_url", Kind: KindString, Default: "", Group: "legal",
		Desc: "Ссылка на публичную оферту (https). Если заданы ссылки на оферту или политику, абонент соглашается с ними при первом входе, без согласия покупка и пробный период недоступны"},
	{Key: "legal.privacy_url", Kind: KindString, Default: "", Group: "legal",
		Desc: "Ссылка на политику обработки данных (https)"},
	{Key: "legal.version", Kind: KindString, Default: "1", Group: "legal",
		Desc: "Версия оферты и политики. Сменили документы: поменяйте версию, и абоненты согласятся снова"},
	{Key: "promo.days_max_uses", Kind: KindInt, Default: "100", Group: "trial",
		Desc: "Наибольшее число активаций промокода на дни. У такого промокода предел активаций обязателен, без него ставится 1"},
	{Key: "http.addr", Kind: KindString, Default: "127.0.0.1:8080", Group: "http", Restart: true,
		Desc: "Адрес, на котором сервис принимает вебхуки (за обратным прокси с https). Применяется после перезапуска"},
	{Key: "http.trusted_proxies", Kind: KindString, Default: "127.0.0.1,::1", Group: "http",
		Desc: "Адреса обратных прокси, которым верим в заголовках X-Real-IP и X-Forwarded-For: IP и сети через запятую. Пусто: заголовки не читаются. Меняется только через «Да» владельца"},
	{Key: "backup.keep", Kind: KindInt, Default: "14", Group: "backup",
		Desc: "Сколько последних ежедневных бэкапов базы хранить, остальные удаляются"},
	{Key: "bot.token", Kind: KindString, Default: "", Group: "bot", Secret: true, Screen: ScreenSettings,
		Desc: "Новый токен бота после смены из админки. Пустой значит токен из .env"},
	{Key: "panel.reconcile_minutes", Kind: KindInt, Default: "60", Group: "panel",
		Desc: "Как часто сверять базу с панелью, минуты"},
	{Key: "panel.webhook_secret", Kind: KindString, Default: "", Group: "panel", Secret: true,
		Desc: "Секрет вебхуков панели (WEBHOOK_SECRET_HEADER в настройках Remnawave)"},
	{Key: "yookassa.secret_key", Kind: KindString, Default: "", Group: "pay", Secret: true,
		Desc: "Секретный ключ кассы ЮKassa"},
}

// Registry возвращает копию списка настроек.
func Registry() []Def {
	return append([]Def(nil), registry...)
}

func find(key string) (Def, bool) {
	for _, d := range registry {
		if d.Key == key {
			return d, true
		}
	}
	for _, d := range internal {
		if d.Key == key {
			return d, true
		}
	}
	return Def{}, false
}

// normalize проверяет значение по типу и приводит к одному виду записи.
// Значение в текст ошибки не попадает: оно может оказаться секретом.
// maxMoney это предел денежной настройки: 100 млн ₽ в копейках. Цена, умноженная на дни и устройства,
// не переполнит int64 и не уйдёт в минус.
const maxMoney = 10_000_000_000

func normalize(k Kind, raw string) (string, error) {
	bad := &BadValue{Kind: k}
	switch k {
	case KindBool:
		b, err := strconv.ParseBool(raw)
		if err != nil {
			return "", bad
		}
		return strconv.FormatBool(b), nil
	case KindInt:
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return "", bad
		}
		return strconv.FormatInt(n, 10), nil
	case KindMoney:
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || n < 0 || n > maxMoney {
			return "", bad
		}
		return strconv.FormatInt(n, 10), nil
	case KindDuration:
		d, err := time.ParseDuration(raw)
		if err != nil || d < 0 {
			return "", bad
		}
		return d.String(), nil
	case KindString:
		return raw, nil
	}
	return "", bad
}
