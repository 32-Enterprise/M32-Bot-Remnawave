package core

// Ошибки своего дизайна Mini App (группа 7xxx). Настройки и архив с E7050, чтобы не пересекаться с ошибками моста.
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
