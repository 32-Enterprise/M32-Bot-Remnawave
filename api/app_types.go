package api

import (
	"reflect"
	"time"
)

// Запросы и ответы кабинета. Структуры ответов попадают в types.gen.ts через appTypes.

// EmptyRequest это тело запроса без полей: `{}`.
type EmptyRequest struct{}

// SessionTgRequest это вход из Mini App.
type SessionTgRequest struct {
	InitData string `json:"init_data"`
}

// SessionResponse это сессия Mini App: токен идёт заголовком Authorization.
type SessionResponse struct {
	Token     string    `json:"token"`
	Lang      string    `json:"lang"`
	ExpiresAt time.Time `json:"expires_at"`
}

func appTypes() []reflect.Type {
	return []reflect.Type{
		reflect.TypeFor[SessionResponse](),
		reflect.TypeFor[LoginStartResponse](),
		reflect.TypeFor[LoginPollResponse](),
		reflect.TypeFor[LoginMethodsResponse](),
		reflect.TypeFor[LinkTgResponse](),
		reflect.TypeFor[MeResponse](),
		reflect.TypeFor[TextsResponse](),
		reflect.TypeFor[PaletteView](),
		reflect.TypeFor[SubView](),
		reflect.TypeFor[TariffsResponse](),
		reflect.TypeFor[QuoteResponse](),
		reflect.TypeFor[BuyResponse](),
		reflect.TypeFor[TopupResponse](),
		reflect.TypeFor[PaymentResponse](),
		reflect.TypeFor[HistoryResponse](),
		reflect.TypeFor[RefResponse](),
		reflect.TypeFor[PromoResponse](),
		reflect.TypeFor[WithdrawRequest](),
		reflect.TypeFor[WithdrawCancelRequest](),
		reflect.TypeFor[ConnectResponse](),
		reflect.TypeFor[DevicesResponse](),
		reflect.TypeFor[DeviceNameRequest](),
		reflect.TypeFor[TrafficRequest](),
		reflect.TypeFor[DeviceRequest](),
		reflect.TypeFor[GiftBuyResponse](),
		reflect.TypeFor[GiftsResponse](),
		reflect.TypeFor[GiftClaimResponse](),
		reflect.TypeFor[GiftCancelResponse](),
		reflect.TypeFor[TermsResponse](),
		reflect.TypeFor[ConfirmRequest](),
		reflect.TypeFor[DesignLogRequest](),
	}
}

// MeResponse это главная кабинета.
type MeResponse struct {
	Lang        string `json:"lang"`
	Username    string `json:"username"`
	Balance     int64  `json:"balance"` // копейки
	Maintenance bool   `json:"maintenance"`
	// Features это включённые разделы (core.Feature*): страница прячет остальные.
	Features       []string      `json:"features"`
	TrialAvailable bool          `json:"trial_available"`
	Sub            *SubView      `json:"sub"`
	Gateways       []GatewayView `json:"gateways"`
	TopupPresets   []int64       `json:"topup_presets"` // готовые суммы пополнения, копейки
	Addons         AddonsView    `json:"addons"`
	BotLink        string        `json:"bot_link"` // чат бота: поддержка и вход
	// SupportURL это контакт поддержки из настроек, если вопросы не уходят в группу: «Поддержка» ведёт туда, а не в бота.
	SupportURL string `json:"support_url,omitempty"`
	// Links это свои ссылки владельца для раздела «Ещё» (more.links).
	Links []LinkView `json:"links"`
	// Email это почта аккаунта; пусто, если не привязана. HasTelegram: у аккаунта есть Telegram. EmailOn: вход по почте
	// и привязка почты включены.
	Email       string `json:"email"`
	HasTelegram bool   `json:"has_telegram"`
	EmailOn     bool   `json:"email_on"`
	// NotifyMail: абонент с Telegram получает уведомления ещё и на почту. MailOff: отписан от напоминаний и новостей.
	NotifyMail bool `json:"notify_mail"`
	// TelegramName это имя привязанного Telegram; UnlinkUntil это до какого времени привязку можно отменить.
	TelegramName string     `json:"telegram_name"`
	UnlinkUntil  *time.Time `json:"unlink_until"`
	MailOff      bool       `json:"mail_off"`
	// Palette это палитра бренда: страница берёт из неё все цвета.
	Palette PaletteView `json:"palette"`
	// Fullscreen: Mini App на телефоне просит полный экран Telegram (app.fullscreen).
	Fullscreen bool `json:"fullscreen"`
	// Style это вид кабинета (app.style): card, wallet, aura или custom.
	Style string `json:"style"`
	// Design есть при виде «Свой» с источником: кабинет открывает этот дизайн во фрейме.
	Design *DesignView `json:"design,omitempty"`
	// AppName это название сервиса на языке абонента (core.AppName: app.name, иначе имя бота): Mini App пишет его
	// рядом с иконкой на главной.
	AppName string `json:"app_name"`
	// Legal есть, только если заданы ссылки на оферту или политику.
	Legal *LegalView `json:"legal,omitempty"`
	// Recurring это автоплатёж: доступен ли и текущее согласие.
	Recurring RecurringView `json:"recurring"`
	// PaidTrial есть, если предлагается платный пробный период.
	PaidTrial *PaidTrialView `json:"paid_trial"`
}

// DesignView это свой дизайн. Source: archive или url. URL у архива это /design/<sha>/index.html на домене бота,
// у своего хостинга адрес из app.design_url.
type DesignView struct {
	Source string `json:"source"`
	URL    string `json:"url"`
}

// LegalView это условия, с которыми абонент соглашается. Accepted: согласился с текущей версией.
type LegalView struct {
	OfferURL   string `json:"offer_url"`
	PrivacyURL string `json:"privacy_url"`
	Version    string `json:"version"`
	Accepted   bool   `json:"accepted"`
}

// LegalAcceptRequest это согласие с версией условий, которую абонент видел на экране.
type LegalAcceptRequest struct {
	Version string `json:"version"`
}

// GatewayView это касса для абонента.
type GatewayView struct {
	Name  string `json:"name"`
	Title string `json:"title"`
}

// SubView это подписка абонента. State: active, trial, grace (мягкий доступ после окончания) или expired. Лимиты 0 значат «без лимита».
type SubView struct {
	State             string        `json:"state"`
	Trial             bool          `json:"trial"`
	Imported          bool          `json:"imported"`
	TariffID          int64         `json:"tariff_id"`
	Tariff            string        `json:"tariff"` // пусто у пробной и перенесённой подписки
	ExpiresAt         time.Time     `json:"expires_at"`
	DaysLeft          int           `json:"days_left"`   // в мягком доступе дни до его конца
	Ending            bool          `json:"ending"`      // скоро кончится: идут напоминания о продлении или мягкий доступ
	GraceUntil        *time.Time    `json:"grace_until"` // до какого числа идёт мягкий доступ, иначе null
	AutoRenew         bool          `json:"auto_renew"`
	TrafficBytes      int64         `json:"traffic_bytes"`
	Devices           int           `json:"devices"`
	ExtraTrafficBytes int64         `json:"extra_traffic_bytes"`
	ExtraDevices      int           `json:"extra_devices"`
	Next              *NextPlanView `json:"next"`
	// RenewAmount это цена следующего продления тем же сроком, копейки: купленный срок своего тарифа и докупленные
	// устройства. 0: тем же сроком не продлить (пробная, перенесённая, срока у тарифа нет).
	RenewAmount int64 `json:"renew_amount"`
	// RenewAt это когда спишут за следующее продление: начало окна автоплатежа или конец срока при автопродлении
	// с баланса. null: продление не запланировано, в том числе в мягком доступе, когда с баланса уже не продлить.
	RenewAt *time.Time `json:"renew_at"`
	// RenewAutopay: следующее продление спишет автоплатёж, иначе баланс.
	RenewAutopay bool `json:"renew_autopay"`
}

// NextPlanView это оплаченная смена тарифа, которая включится, когда кончится текущий период.
type NextPlanView struct {
	TariffID int64     `json:"tariff_id"`
	Tariff   string    `json:"tariff"`
	Days     int       `json:"days"`
	StartsAt time.Time `json:"starts_at"`
	// Gift значит, что смена пришла подарком: отменить её нельзя.
	Gift bool `json:"gift"`
}

// TextsResponse это тексты кабинета на языке абонента.
type TextsResponse struct {
	Lang  string            `json:"lang"`
	Texts map[string]string `json:"texts"`
}

// QuoteRequest это выбор тарифа и срока для расчёта цены.
type QuoteRequest struct {
	TariffID int64 `json:"tariff_id"`
	Days     int   `json:"days"`
}

// BuyRequest это покупка. Key это ключ повтора: страница создаёт случайный на одно действие человека
// (16-64 знака из латиницы, цифр, `_` и `-`) и шлёт тот же при повторе. Price это цена из расчёта (quote),
// которую человек видел: другая цена сейчас даёт E3016 без списания.
type BuyRequest struct {
	TariffID int64  `json:"tariff_id"`
	Days     int    `json:"days"`
	Price    int64  `json:"price"`
	Key      string `json:"key"`
}

// KeyRequest это действие без параметров, кроме ключа повтора: отмена смены тарифа.
type KeyRequest struct {
	Key string `json:"key"`
}

// DeviceRequest это докупка устройства. Price это цена устройства с главной (addons.device_price), которую человек
// видел: другая цена сейчас даёт E3016 без списания. Key это ключ повтора, как у BuyRequest.
type DeviceRequest struct {
	Price int64  `json:"price"`
	Key   string `json:"key"`
}

// TariffsResponse это тарифы: для покупки себе (продаваемые и тариф своей подписки, даже скрытый) или для подарка
// (только продаваемые).
type TariffsResponse struct {
	Tariffs []TariffView `json:"tariffs"`
}

// TariffView это тариф со сроками. Лимиты 0 значат «без лимита».
type TariffView struct {
	ID           int64        `json:"id"`
	Name         string       `json:"name"`
	TrafficBytes int64        `json:"traffic_bytes"`
	Devices      int          `json:"devices"`
	Periods      []PeriodView `json:"periods"`
}

// PeriodView это срок тарифа и цена в копейках. PerMonth: цена за 30 дней до целого рубля, Saving: выгода в целых
// процентах к самому короткому сроку тарифа (считает ядро, все виды кабинета показывают одно и то же).
type PeriodView struct {
	Days     int   `json:"days"`
	Price    int64 `json:"price"`
	PerMonth int64 `json:"per_month"`
	Saving   int   `json:"saving"`
}

// QuoteResponse это расчёт покупки. StartsAt есть, когда тариф другой и включится с конца текущего периода.
type QuoteResponse struct {
	Price    int64      `json:"price"`
	Balance  int64      `json:"balance"`
	Missing  int64      `json:"missing"`
	Queued   bool       `json:"queued"`
	StartsAt *time.Time `json:"starts_at"`
}

// BuyResponse это подписка после покупки. Queued: покупка другого тарифа ждёт конца текущего периода.
type BuyResponse struct {
	Sub    SubView `json:"sub"`
	Queued bool    `json:"queued"`
}

// TopupRequest это пополнение: касса и сумма в копейках.
type TopupRequest struct {
	Gateway string `json:"gateway"`
	Amount  int64  `json:"amount"`
	// Autopay просит сохранить способ оплаты и подключить автоплатёж после оплаты. Без него платёж обычный.
	Autopay *AutopayRequest `json:"autopay,omitempty"`
}

// TopupResponse это созданный платёж. URL есть у касс со ссылкой, InvoiceLink у Stars, Details у ручной кассы.
type TopupResponse struct {
	PaymentID   int64  `json:"payment_id"`
	Gateway     string `json:"gateway"`
	URL         string `json:"url"`
	InvoiceLink string `json:"invoice_link"`
	Details     string `json:"details"`
	ExtAmount   int64  `json:"ext_amount"`
	ExtCurrency string `json:"ext_currency"`
}

// PaymentResponse это платёж абонента. Status: pending, paid, expired, refunded, failed или review
// (касса подтвердила другую сумму, платёж ждёт админа).
type PaymentResponse struct {
	ID        int64      `json:"id"`
	Gateway   string     `json:"gateway"`
	Amount    int64      `json:"amount"`
	Status    string     `json:"status"`
	CreatedAt time.Time  `json:"created_at"`
	PaidAt    *time.Time `json:"paid_at"`
}

// HistoryResponse это движения баланса, новые первыми.
type HistoryResponse struct {
	Items []HistoryItem `json:"items"`
}

// HistoryItem это одно движение: сумма со знаком в копейках и причина (topup, buy, promo, referral, admin, refund).
type HistoryItem struct {
	Amount    int64     `json:"amount"`
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"created_at"`
}

// RefResponse это реферальная ссылка и цифры приглашений. Reward это режим бонуса за друга: money (деньги
// на баланс) или days (дни подписки), подсказки и цифры говорят только о нём. Earned в копейках. Days это дни
// подписки пригласившему за первую покупку друга, в режиме денег 0. EarnedDays это сколько дней уже начислено.
// Withdraw это вывод денег за друзей, null, если он выключен и открытой заявки нет.
type RefResponse struct {
	Link       string       `json:"link"`
	Invited    int          `json:"invited"`
	Bought     int          `json:"bought"`
	Earned     int64        `json:"earned"`
	Reward     string       `json:"reward"`
	Days       int          `json:"days"`
	EarnedDays int          `json:"earned_days"`
	Withdraw   *RefWithdraw `json:"withdraw"`
}

// PromoRequest это введённый промокод.
type PromoRequest struct {
	Code string `json:"code"`
}

// PromoResponse это то, что дал промокод: money (Value в копейках) или days (Value в днях).
type PromoResponse struct {
	Kind  string `json:"kind"`
	Value int64  `json:"value"`
}

// AutoRenewRequest включает или выключает автопродление. Поле on обязательно.
type AutoRenewRequest struct {
	On *bool `json:"on"`
}

// ConnectResponse это ссылка подписки и приложения для подключения. SubURL пуст, пока подписку оформляет панель.
type ConnectResponse struct {
	SubURL string    `json:"sub_url"`
	Apps   []AppView `json:"apps"`
	// Other это ссылка под списком приложений (connect.other), например на другие протоколы.
	Other *LinkView `json:"other,omitempty"`
}

// LinkView это своя ссылка владельца: подпись и адрес https.
type LinkView struct {
	Text string `json:"text"`
	URL  string `json:"url"`
}

// AppView это приложение: ссылки на магазины по платформам (ios, android, desktop) и переход, который добавляет подписку.
type AppView struct {
	ID      string            `json:"id"`
	Name    string            `json:"name"`
	Stores  map[string]string `json:"stores"`
	OpenURL string            `json:"open_url"`
}

// DevicesResponse это устройства абонента.
type DevicesResponse struct {
	Devices []DeviceView `json:"devices"`
}

// DeviceView это устройство. HWID нужен, чтобы удалить или назвать именно его.
type DeviceView struct {
	HWID      string    `json:"hwid"`
	Platform  string    `json:"platform"`
	Model     string    `json:"model"`
	CreatedAt time.Time `json:"created_at"`
	Name      string    `json:"name"`      // своё имя абонента, пусто, если не задано
	App       string    `json:"app"`       // приложение из белого списка, пусто, если не узнали
	SeenDays  *int      `json:"seen_days"` // сколько суток назад подключалось (0 сегодня), null, если панель не отдаёт
}

// DeviceNameRequest это новое имя устройства. Пустое имя снимает прежнее.
type DeviceNameRequest struct {
	Name string `json:"name"`
}

// AddonsView это то, что можно докупить к платной подписке. DevicePrice 0 значит, что устройство докупить нельзя.
type AddonsView struct {
	Traffic     []PackView `json:"traffic"`
	DevicePrice int64      `json:"device_price"` // копейки
}

// PackView это пакет трафика: гигабайты и цена в копейках.
type PackView struct {
	GB    int64 `json:"gb"`
	Price int64 `json:"price"`
}

// TrafficRequest это выбранный пакет трафика. Price это цена пакета с главной (addons.traffic[].price), которую
// человек видел: другая цена сейчас даёт E3016 без списания. Key это ключ повтора, как у BuyRequest.
type TrafficRequest struct {
	GB    int64  `json:"gb"`
	Price int64  `json:"price"`
	Key   string `json:"key"`
}
