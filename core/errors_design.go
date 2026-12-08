package core

// Ошибки своего дизайна Mini App (группа 7xxx). Настройки и архив с E7050, чтобы не пересекаться с ошибками моста.
var (
	ErrDesignNoSource     = newErr("E7050", "err.design_no_source", "для вида «Свой» нужен источник: активный архив или адрес своего хостинга")
	ErrDesignOwnDomain    = newErr("E7051", "err.design_own_domain", "адрес своего дизайна не может быть доменом бота или его поддоменом")
	ErrDesignShaElsewhere = newErr("E7052", "err.design_sha_elsewhere", "архив дизайна включается кнопкой «Сделать активным»")
)
