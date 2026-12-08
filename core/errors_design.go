package core

// Группа 7xxx это свой дизайн Mini App. Ошибки моста wd с E7001: их страница кабинета отдаёт дизайну в ответ
// на запрос, ошибки ядра идут дизайну как есть. Превью видит только админ. E7009 страница отдаёт, когда запрос
// не дошёл до сервера, E7010 SDK отдаёт сам, когда кабинет не ответил на подключение.
var (
	ErrBridgeNoMethod    = newErr("E7001", "err.bridge_no_method", "метода нет в возможностях моста")
	ErrBridgeBadParams   = newErr("E7002", "err.bridge_bad_params", "запрос моста не по форме")
	ErrBridgeBusy        = newErr("E7003", "err.bridge_busy", "такое действие уже идёт")
	ErrBridgeUnavailable = newErr("E7004", "err.bridge_unavailable", "действие недоступно здесь")
	ErrBridgeCancelled   = newErr("E7005", "err.bridge_cancelled", "абонент отменил действие")
	ErrBridgeVersion     = newErr("E7006", "err.bridge_version", "версия протокола моста не поддерживается")
	ErrBridgePreview     = newErr("E7007", "err.bridge_preview", "в превью действие не выполняется")
	ErrBridgeRate        = newErr("E7008", "err.bridge_rate", "слишком много запросов моста")
	ErrBridgeOffline     = newErr("E7009", "err.bridge_offline", "нет связи с сервером")
	ErrBridgeNoHost      = newErr("E7010", "err.bridge_no_host", "кабинет не ответил дизайну на подключение")
)

// Ошибки настроек своего дизайна с E7050, чтобы не пересекаться с ошибками моста.
var (
	ErrDesignNoSource     = newErr("E7050", "err.design_no_source", "для вида «Свой» нужен источник: активный архив или адрес своего хостинга")
	ErrDesignOwnDomain    = newErr("E7051", "err.design_own_domain", "адрес своего дизайна не может быть доменом бота или его поддоменом")
	ErrDesignShaElsewhere = newErr("E7052", "err.design_sha_elsewhere", "архив дизайна включается кнопкой «Сделать активным»")
)

// Ошибки архива своего дизайна: подсказка с пределом или именем файла идёт пояснением (WithDetail).
var (
	ErrDesignTooBig    = newErr("E7060", "err.design_too_big", "архив больше предела")
	ErrDesignBadZip    = newErr("E7061", "err.design_bad_zip", "файл не читается как zip")
	ErrDesignBadFile   = newErr("E7062", "err.design_bad_file", "в архиве файл с недопустимым путём, именем или типом")
	ErrDesignNoIndex   = newErr("E7063", "err.design_no_index", "в архиве нет index.html в корне или в единственной папке")
	ErrDesignRootLinks = newErr("E7064", "err.design_root_links", "html или css ссылается на корневой путь Worker")
)
