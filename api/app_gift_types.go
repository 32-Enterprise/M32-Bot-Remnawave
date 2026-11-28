package api

import "time"

// GiftBuyResponse это купленный подарок. Code и Link есть только в этом ответе: повторный запрос с тем же ключом
// даёт Replayed без них. Link пуст, если имя бота ещё не известно: тогда показывается один код.
type GiftBuyResponse struct {
	Code      string    `json:"code"`
	Link      string    `json:"link"`
	ExpiresAt time.Time `json:"expires_at"`
	Replayed  bool      `json:"replayed"`
}

// GiftView это подарок в списке покупателя. Status: open, claimed, refunded или expired.
type GiftView struct {
	Tariff    string    `json:"tariff"`
	Days      int       `json:"days"`
	Price     int64     `json:"price"` // копейки
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

// GiftsResponse это подарки абонента, новые первыми.
type GiftsResponse struct {
	Gifts []GiftView `json:"gifts"`
}

// GiftClaimRequest это код подарка или вставленная ссылка.
type GiftClaimRequest struct {
	Code string `json:"code"`
}

// GiftClaimResponse это подписка получателя после подарка. Queued: подарок другого тарифа ждёт конца текущего.
type GiftClaimResponse struct {
	Sub    SubView `json:"sub"`
	Queued bool    `json:"queued"`
	Tariff string  `json:"tariff"`
	Days   int     `json:"days"`
}
