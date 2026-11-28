package core

// Ошибки подарков и кампаний. Номера взяты с отступом (E5070 и дальше), чтобы ошибки соседних частей не пересекались.
var (
	ErrGiftNotFound = newErr("E5070", "err.gift_not_found", "подарок не найден")
	ErrGiftClaimed  = newErr("E5071", "err.gift_claimed", "подарок уже получен")
	ErrGiftGone     = newErr("E5072", "err.gift_gone", "срок подарка вышел")
	ErrGiftSelf     = newErr("E5073", "err.gift_self", "нельзя забрать свой подарок")
	ErrGiftOff      = newErr("E5074", "err.gift_off", "подарки сейчас выключены")
	ErrPlanGift     = newErr("E5075", "err.plan_gift", "смена тарифа пришла подарком, отменить её нельзя")
	ErrCampaignCode = newErr("E5080", "err.campaign_code", "такой код кампании уже есть")
)
