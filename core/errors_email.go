package core

// Ошибки входа по почте и связывания. Номера E6050 и дальше: рядом с безопасностью, но отдельным блоком.
var (
	ErrBadEmail    = newErr("E6050", "err.bad_email", "неверный адрес почты")
	ErrEmailCode   = newErr("E6051", "err.email_code", "код неверный или устарел")
	ErrEmailOff    = newErr("E6052", "err.email_off", "вход по почте выключен")
	ErrEmailBlock  = newErr("E6053", "err.email_block", "почтовые адреса этого сервиса не принимаются")
	ErrLinkBusy    = newErr("E6054", "err.link_busy", "у этого аккаунта уже есть подписка или деньги, обратитесь в поддержку")
	ErrLinkSame    = newErr("E6055", "err.link_same", "это уже ваш аккаунт")
	ErrLinkHasMail = newErr("E6056", "err.link_has_mail", "у аккаунта уже есть другая почта")
	ErrLinkHasTg   = newErr("E6057", "err.link_has_tg", "у аккаунта уже есть Telegram")
	ErrUnlinkLate  = newErr("E6059", "err.unlink_late", "отменить привязку Telegram можно только в первые десять минут")
	ErrLinkGone    = newErr("E6058", "err.link_gone", "ссылка привязки устарела или уже использована")
)
