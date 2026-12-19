package core

import "time"

// Gift это подарочная подписка. В базе лежит только хэш кода: ссылку по записи не восстановить.
// Цена и срок заморожены на момент покупки.
type Gift struct {
	ID         int64
	BuyerID    int64
	TariffID   int64
	Days       int
	Price      int64 // копейки
	CodeHash   []byte
	ReqKey     string // ключ повтора покупки: из него и секрета сервера выводится код
	CreatedAt  time.Time
	ExpiresAt  time.Time
	ClaimedBy  int64     // 0, пока не получен
	ClaimedAt  time.Time // нулевое время, пока не получен
	RefundedAt time.Time // нулевое время, пока не возвращён
}

// Status это состояние подарка на момент now: open, claimed, refunded или expired (срок вышел, возврат ещё не прошёл).
func (g Gift) Status(now time.Time) string {
	switch {
	case g.ClaimedBy != 0:
		return "claimed"
	case !g.RefundedAt.IsZero():
		return "refunded"
	case !now.Before(g.ExpiresAt):
		return "expired"
	}
	return "open"
}

// Campaign это рекламная кампания: ссылка t.me/<бот>?start=c_<код>.
type Campaign struct {
	ID             int64
	Code           string
	Name           string
	PartnerPercent int // доля партнёра, 0..100
	Active         bool
	CreatedAt      time.Time
}

// CampaignQuery это запрос цифр кампании за период [From, To). Запуски считаются по номерам местных дней
// [FromDay, ToDay).
type CampaignQuery struct {
	CampaignID     int64
	From, To       time.Time
	FromDay, ToDay int64
}

// CampaignCounts это то, что хранилище считает по кампании за период.
type CampaignCounts struct {
	Hits     int   // запусков по ссылке
	New      int   // новых абонентов, закреплённых за кампанией
	Trials   int   // из закреплённых взяли пробный период, перенесённые не считаются
	Payments int   // оплаченных платежей закреплённых
	Gross    int64 // сумма оплаченных, копейки
	Refunded int64 // сумма возвратов за период вместе с частичными, копейки
}

// CampaignReport это отчёт кампании за период. Доля партнёра это расчётная цифра, выплаты вручную.
type CampaignReport struct {
	Campaign     Campaign
	From, To     time.Time
	Hits         int
	New          int
	Trials       int
	Payments     int
	Revenue      int64 // оплачено за вычетом возвратов, копейки
	PartnerShare int64 // Revenue * процент / 100, копейки
}

// PayFunnel это показатели оплат за период, считает хранилище.
type PayFunnel struct {
	Created   int   // платежей создано
	Paid      int   // из созданных оплачено (в том числе потом возвращённых)
	Failed    int   // неудачных покупок: с недостачи прошли сутки, а оплаты не было
	Pending   int   // недостач моложе суток без оплаты: абонент ещё может оплатить
	Refunds   int   // платежей, по которым за период был возврат: частичный или остатка
	RefundSum int64 // сумма возвратов вместе с частичными, копейки
}
