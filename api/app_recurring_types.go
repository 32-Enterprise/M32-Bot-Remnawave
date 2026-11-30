package api

import "time"

// RecurringView это автоплатёж на главной: включён ли он в настройках, какими кассами подключается и текущее согласие.
type RecurringView struct {
	Enabled  bool         `json:"enabled"`
	Gateways []string     `json:"gateways"` // названия касс, которыми можно подключить автоплатёж
	Consent  *ConsentView `json:"consent"`  // нет согласия: null
	// Pending это запомненный выбор, который купится после пополнения: по нему при оплате предлагается автоплатёж.
	Pending *PendingView `json:"pending"`
}

// PendingView это запомненный выбор абонента. Trial значит, что это платный пробный период, а тариф и срок
// включатся после него.
type PendingView struct {
	TariffID int64 `json:"tariff_id"`
	Days     int   `json:"days"`
	Trial    bool  `json:"trial"`
}

// ConsentView это согласие на автоплатёж. Способ оплаты и текст условий наружу не отдаются.
// Status: active или paused; Why при paused: price (цена изменилась), tariff (сменили тариф) или fails (два отказа).
type ConsentView struct {
	Status    string    `json:"status"`
	Why       string    `json:"why"`
	TariffID  int64     `json:"tariff_id"`
	Tariff    string    `json:"tariff"`
	Days      int       `json:"days"`
	Amount    int64     `json:"amount"` // копейки
	Gateway   string    `json:"gateway"`
	CreatedAt time.Time `json:"created_at"`
	// CanConfirm значит, что приостановленное согласие можно подтвердить одной кнопкой (цена или тариф изменились).
	CanConfirm bool `json:"can_confirm"`
	// Proposal это условия, на которые согласие подтверждается: их абонент видит и их же присылает в подтверждении.
	Proposal *ProposalView `json:"proposal"`
}

// ProposalView это тариф и сумма нового согласия.
type ProposalView struct {
	TariffID int64  `json:"tariff_id"`
	Tariff   string `json:"tariff"`
	Days     int    `json:"days"`
	Amount   int64  `json:"amount"` // копейки
}

// ConfirmRequest это подтверждение условий: тариф и сумма, которые человек видел. Не совпали с текущими: ошибка и новый показ.
type ConfirmRequest struct {
	TariffID int64 `json:"tariff_id"`
	Amount   int64 `json:"amount"`
}

// PaidTrialView это платный пробный период: цена в копейках и срок. FreeToo значит, что бесплатный тоже доступен.
type PaidTrialView struct {
	Price   int64 `json:"price"`
	Days    int   `json:"days"`
	FreeToo bool  `json:"free_too"`
}

// AutopayRequest это согласие при оплате. Agree должен быть true: галку ставит человек, условия он видел
// (TermsResponse). TariffID и Days это тариф, на который подключается автоплатёж. Trial: платёж за платный пробный,
// тариф тогда включится после него.
type AutopayRequest struct {
	Agree    bool  `json:"agree"`
	Amount   int64 `json:"amount"` // сумма списания из условий (TermsResponse.Amount), которую человек видел
	TariffID int64 `json:"tariff_id"`
	Days     int   `json:"days"`
	Trial    bool  `json:"trial"`
}

// TermsResponse это текст условий автоплатежа и сумма списания: показывается до оплаты рядом с галкой.
type TermsResponse struct {
	Text   string `json:"text"`
	Amount int64  `json:"amount"`
}

// PaidTrialRequest это покупка платного пробного: тариф и срок, которые включатся после него, цена пробного,
// которую человек видел, и ключ повтора.
type PaidTrialRequest struct {
	TariffID int64  `json:"tariff_id"`
	Days     int    `json:"days"`
	Price    int64  `json:"price"`
	Key      string `json:"key"`
}
