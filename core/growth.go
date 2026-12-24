package core

import (
	"context"
	"time"
)

// GrowthStore это чтение подарков, кампаний и показателей оплат вне транзакции.
type GrowthStore interface {
	// GiftsByBuyer отдаёт подарки покупателя, новые первыми.
	GiftsByBuyer(ctx context.Context, buyerID int64, limit int) ([]Gift, error)
	// Campaigns отдаёт кампании, новые первыми.
	Campaigns(ctx context.Context) ([]Campaign, error)
	// CampaignByID отдаёт кампанию. Нет такой: ErrNotFound.
	CampaignByID(ctx context.Context, id int64) (Campaign, error)
	// UserCampaign отдаёт кампанию, по ссылке которой пришёл абонент. Пришёл не по ссылке: ErrNotFound.
	UserCampaign(ctx context.Context, userID int64) (Campaign, error)
	// CampaignCounts считает цифры кампании за период запросом по таблицам, отдельных счётчиков нет.
	CampaignCounts(ctx context.Context, q CampaignQuery) (CampaignCounts, error)
	// PayFunnel считает показатели оплат за период [from, to) на момент now: недостача моложе суток ещё не неудача.
	PayFunnel(ctx context.Context, from, to, now time.Time) (PayFunnel, error)
	// RefLeaders отдаёт до limit пригласивших, у кого больше всех пришло по ссылке, при равенстве раньше заведённых:
	// пришло, купили, начислено денег за покупки и подарки приглашённых, дней по отметкам ref_days.
	RefLeaders(ctx context.Context, limit int) ([]RefLeader, error)
}

// GrowthTx это записи подарков и кампаний внутри транзакции.
type GrowthTx interface {
	// CreateGift записывает подарок и отдаёт его номер. Повтор хэша кода даёт ErrDuplicate.
	CreateGift(g Gift) (int64, error)
	// GiftByHash находит подарок по хэшу кода. Нет такого: ErrNotFound.
	GiftByHash(hash []byte) (Gift, error)
	// GiftByID находит подарок по номеру. Нет такого: ErrNotFound.
	GiftByID(id int64) (Gift, error)
	// OpenGifts отдаёт не полученные и не возвращённые подарки покупателя, новые первыми.
	OpenGifts(buyerID int64) ([]Gift, error)
	// ExtraDevicesEnded отдаёт активные подписки, у которых докупленные устройства закончились не позже t.
	ExtraDevicesEnded(t time.Time) ([]Subscription, error)
	// ClaimGiftRow отмечает подарок полученным, только если он ещё не получен и не возвращён. false значит поздно.
	ClaimGiftRow(id, userID int64, at time.Time) (bool, error)
	// RefundGiftRow отмечает подарок возвращённым, только если он не получен и не возвращён. false значит поздно.
	RefundGiftRow(id int64, at time.Time) (bool, error)
	// DueGifts отдаёт не полученные и не возвращённые подарки, срок которых вышел к before.
	DueGifts(before time.Time, limit int) ([]Gift, error)

	// PruneLimits удаляет счётчики попыток с этим началом ключа, окно которых кончилось раньше before.
	PruneLimits(prefix string, before time.Time) error

	// SaveCampaign создаёт кампанию (ID == 0) или меняет имя, долю и признак «включена». Код не меняется.
	// Повтор кода без учёта регистра даёт ErrDuplicate.
	SaveCampaign(c Campaign) (int64, error)
	// CampaignByCode находит кампанию по коду без учёта регистра. Нет такой: ErrNotFound.
	CampaignByCode(code string) (Campaign, error)
	// PinCampaign закрепляет абонента за кампанией, только если он ещё ни за какой не закреплён.
	PinCampaign(userID, campaignID int64) error
	// AddCampaignHit прибавляет запуск к дневной свёртке. Номер дня считает ядро.
	AddCampaignHit(campaignID, day int64) error
}
