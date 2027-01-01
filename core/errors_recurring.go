package core

// Ошибки автоплатежа и платного пробного периода.
var (
	ErrRecurringOff    = newErr("E3070", "err.recurring_off", "автоплатёж сейчас выключен")
	ErrConsentRequired = newErr("E3071", "err.consent_required", "для автоплатежа нужна галка согласия")
	ErrNoConsent       = newErr("E3072", "err.no_consent", "автоплатёж не подключён")
	ErrNotRecurring    = newErr("E3073", "err.not_recurring", "эта касса не поддерживает автоплатёж")
	ErrConsentChanged  = newErr("E3074", "err.consent_changed", "условия автоплатежа изменились")
	ErrRecurringShort  = newErr("E3075", "err.recurring_short", "для такого срока автоплатёж не предлагается")
	ErrSubscribeLater  = newErr("E3076", "err.subscribe_later", "подписку на тариф ждущей смены оформляют после текущего")
	ErrStarsSubOn      = newErr("E3077", "err.stars_sub_on", "автоплатёж звёздами на этот тариф уже подключён")
)
