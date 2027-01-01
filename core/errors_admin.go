package core

// Ошибки админки. Номера взяты с отступом от общих рядов (E1051 вместо следующего свободного),
// чтобы ошибки других частей рядом не пересекались с ними.
var (
	ErrBadMarkup     = newErr("E1051", "err.bad_markup", "разметка не прошла проверку")
	ErrBadText       = newErr("E1052", "err.bad_text", "текст не подходит")
	ErrBadSetting    = newErr("E1053", "err.bad_setting", "значение настройки не подходит")
	ErrPeriodTooLong = newErr("E1054", "err.period_too_long", "период больше 90 дней")
	ErrBroadcastBusy = newErr("E1055", "err.broadcast_busy", "дождитесь конца текущей рассылки")
	ErrUnreachable   = newErr("E1056", "err.unreachable", "абонент заблокировал бота")
	ErrBadBackup     = newErr("E1057", "err.bad_backup", "файл не читается как бэкап этого бота")
	ErrBackupTooBig  = newErr("E1058", "err.backup_too_big", "файл бэкапа больше предела загрузки")
	ErrImportBusy    = newErr("E1059", "err.import_busy", "перенос уже идёт, дождитесь итога")
	ErrAlreadyPaid   = newErr("E2050", "err.already_paid", "платёж уже зачислен")
	ErrNoKeys        = newErr("E4050", "err.no_keys", "сначала заполните ключи кассы")
	ErrGraceNoSquad  = newErr("E3060", "err.grace_no_squad", "сначала укажите сквады мягкого доступа")
	ErrTariffDays    = newErr("E3061", "err.tariff_days", "срок тарифа от 1 до 3650 дней")
)

// Правка из формы, открытой до чужой правки: форма несёт версию, прочитанную при открытии, и не перезаписывает
// то, что успели изменить.
var (
	ErrTariffChanged = newErr("E3062", "err.tariff_changed", "тариф уже изменили: откройте его заново и повторите правку")
	ErrPromoChanged  = newErr("E5050", "err.promo_changed", "промокод уже изменили: откройте его заново и повторите правку")
)

// ErrTokenOnBotScreen отвечает на bot.token общим путём настроек: токен меняют опасные действия «Настроек»
// с проверкой в Telegram.
var ErrTokenOnBotScreen = newErr("E4051", "err.token_on_bot_screen", "токен бота меняется в «Настройках», в опасных действиях")

// Режим бота Mini App: он ставится, только когда абонент сможет открыть Mini App, и держит раздел включённым.
var (
	ErrNeedAppFeature = newErr("E1060", "err.need_app_feature", "для режима Mini App включите раздел Mini App")
	ErrNeedHTTPS      = newErr("E1061", "err.need_https", "для режима Mini App нужен адрес сервиса на https")
	ErrAppModeOn      = newErr("E1062", "err.app_mode_on", "бот в режиме Mini App: сначала переключите его в текстовый режим")
)

// Отказы Telegram в действии владельца (профиль бота): причина и код ответа Telegram идут пояснением.
var (
	ErrTelegramRefused = newErr("E1063", "err.telegram_refused", "Telegram не принял изменение")
	ErrTelegramWait    = newErr("E1064", "err.telegram_wait", "Telegram просит подождать перед следующей сменой")
)

// ErrWithdrawNoReason это отказ по заявке на вывод без причины или с причиной длиннее предела: абонент увидит её.
var ErrWithdrawNoReason = newErr("E1065", "err.withdraw_no_reason", "в отказе нужна причина до 500 знаков")

// ErrSetupElsewhere отвечает на правку настроек первой настройки общим путём: скрывает её кнопка на её экране,
// а отметку ставит сама проверка бота. Номер с отступом от общего ряда, как у остальных ошибок админки.
var ErrSetupElsewhere = newErr("E1080", "err.setup_elsewhere", "первая настройка скрывается и проверяется на своём экране")

// detailed это ошибка ядра с пояснением для админа: какой тег не разрешён, какие подстановки допустимы.
type detailed struct {
	base   *Error
	detail string
}

func (e *detailed) Error() string  { return e.base.Error() + ": " + e.detail }
func (e *detailed) Unwrap() error  { return e.base }
func (e *detailed) Detail() string { return e.detail }

// WithDetail добавляет к ошибке пояснение. errors.Is и errors.As видят в ней исходную ошибку.
func WithDetail(base *Error, detail string) error { return &detailed{base: base, detail: detail} }
