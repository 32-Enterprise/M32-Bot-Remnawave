package core

import "time"

// Ошибки подарков и кампаний. Номера взяты с отступом (E5070 и дальше), чтобы ошибки соседних частей не пересекались.
var (
	ErrGiftNotFound = newErr("E5070", "err.gift_not_found", "подарок не найден")
	ErrGiftClaimed  = newErr("E5071", "err.gift_claimed", "подарок уже получен")
	ErrGiftGone     = newErr("E5072", "err.gift_gone", "срок подарка вышел")
	ErrGiftSelf     = newErr("E5073", "err.gift_self", "нельзя забрать свой подарок")
	ErrGiftOff      = newErr("E5074", "err.gift_off", "подарки сейчас выключены")
	ErrPlanGift     = newErr("E5075", "err.plan_gift", "смена тарифа пришла подарком, отменить её нельзя")
	ErrGiftPlanWait = newErr("E5076", "err.gift_plan_wait", "ждёт смена тарифа подарком: продлить или сменить тариф можно после её начала")
	ErrGiftBack     = newErr("E5077", "err.gift_back", "подарок уже вернулся покупателю, его цена на балансе")
	ErrGiftClosed   = newErr("E5078", "err.gift_closed", "подарок закрыт: платёж покупателя за него вернули")
	ErrCampaignCode = newErr("E5080", "err.campaign_code", "такой код кампании уже есть")
)

// GiftPlanWait это отказ купить тариф или забрать подарок другого тарифа, пока ждёт смена тарифа подарком: отменить
// её нельзя, поэтому отказ называет тариф подарка и день, когда он включится. Это тоже отказ «смена тарифа уже
// ждёт» (errors.Is(err, ErrPlanQueued) истинно), но код и текст у него свои (ErrGiftPlanWait).
type GiftPlanWait struct {
	Tariff string
	From   time.Time
}

func (e *GiftPlanWait) Error() string   { return ErrGiftPlanWait.Error() }
func (e *GiftPlanWait) Unwrap() []error { return []error{ErrGiftPlanWait, ErrPlanQueued} }

// TextVars это подстановки текста отказа: тариф подарка и дата его начала видом 02.01.2006, как в уведомлениях.
func (e *GiftPlanWait) TextVars() map[string]string {
	return map[string]string{"tariff": e.Tariff, "date": e.From.Format("02.01.2006")}
}
