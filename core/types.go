package core

import "time"

// User это абонент бота.
type User struct {
	ID int64
	// TgID это Telegram ID; 0, если у абонента нет Telegram (аккаунт по почте).
	TgID       int64
	Username   string
	Lang       string
	ReferrerID int64  // 0, если абонент пришёл сам
	RefCode    string // код личной реферальной ссылки
	Balance    int64  // копейки, кэш суммы истории денег
	TrialUsed  bool
	BannedAt   time.Time // нулевое время, если бана нет
	CreatedAt  time.Time
	// UnreachableAt это когда абонент заблокировал бота. Нулевое время: бот может ему писать.
	UnreachableAt time.Time
	ScreenMsgID   int64 // сообщение-экран, которое бот правит; 0, если его ещё нет
	// LegalVersion это версия оферты и политики, с которой абонент согласился; пусто, если согласия нет.
	LegalVersion string
	LegalAt      time.Time // когда согласился
	// Email это подтверждённый адрес почты в нижнем регистре; пусто, если почты нет.
	Email           string
	EmailVerifiedAt time.Time
	// MailOff это отписка от писем кроме служебных (код входа, чек): напоминания и новости на почту не идут.
	MailOff bool
	// NotifyMail это выбор абонента с Telegram получать уведомления ещё и на почту.
	NotifyMail bool
}

// Tariff это тариф: лимиты и группы серверов в панели.
type Tariff struct {
	ID           int64
	Name         string
	TrafficBytes int64    // 0 значит без лимита
	Devices      int      // 0 значит без лимита
	Reset        string   // когда панель сбрасывает трафик, например NO_RESET или MONTH
	Squads       []string // группы серверов в Remnawave
	Active       bool
	Sort         int
	Periods      []Period
	CreatedAt    time.Time
	// Version это версия тарифа, прочитанного для правки (отпечаток всех полей): правка несёт её обратно, и ядро
	// отказывает, если тариф успели изменить. Заполняет ядро при чтении и сохранении, в базе её нет.
	Version string `json:"-"`
}

// PromoKind это вид промокода.
type PromoKind string

const (
	PromoMoney PromoKind = "money" // сумма на баланс, Value в копейках
	PromoDays  PromoKind = "days"  // дни к подписке, Value в днях
)

// Promo это промокод.
type Promo struct {
	ID        int64
	Code      string
	Kind      PromoKind
	Value     int64
	TariffID  int64 // тариф для кода на дни, если у абонента нет подписки
	MaxUses   int   // 0 значит без лимита
	Uses      int
	NewOnly   bool
	ExpiresAt time.Time // нулевое время значит бессрочно
	Active    bool
	CreatedAt time.Time
	// Version это версия промокода, прочитанного для правки (отпечаток полей формы): правка несёт её обратно, и ядро
	// отказывает, если код успели изменить. Заполняет ядро при чтении и сохранении, в базе её нет.
	Version string `json:"-"`
}

// RefStats это цифры приглашений абонента.
type RefStats struct {
	Invited int
	Bought  int
	Earned  int64 // копейки
	Days    int   // дней подписки начислено за друзей (отметки ref_days)
}

// RefLeader это строка списка «Кто сколько привёл»: пригласивший, сколько пришло по его ссылке, сколько из них
// купили, сколько денег за покупки и подарки приглашённых и сколько дней подписки (ref.days) ему начислено.
type RefLeader struct {
	UserID   int64
	TgID     int64
	Username string
	Email    string
	Invited  int
	Bought   int
	Earned   int64 // копейки
	Days     int
}

// Period это срок тарифа и его цена.
type Period struct {
	Days  int
	Price int64 // копейки
}

// PerMonth это цена срока за 30 дней в копейках, округлённая до целого рубля. Срок без дней: 0.
func (p Period) PerMonth() int64 {
	if p.Days <= 0 {
		return 0
	}
	return roundDiv(p.Price*30, int64(p.Days)*100) * 100
}

// Saving это выгода срока в целых процентах к цене за 30 дней самого короткого срока periods (сроки того же
// тарифа). 0 у самого короткого срока, у бесплатного самого короткого и когда срок не дешевле.
func (p Period) Saving(periods []Period) int {
	var base Period
	for i, x := range periods {
		if i == 0 || x.Days < base.Days {
			base = x
		}
	}
	if len(periods) == 0 || base.Days <= 0 || p.Days <= base.Days || base.Price <= 0 {
		return 0
	}
	// Цена месяца срока к цене месяца самого короткого: p.Price/p.Days против base.Price/base.Days.
	den := int64(p.Days) * base.Price
	return int(max(roundDiv((den-p.Price*int64(base.Days))*100, den), 0))
}

// SubStatus это состояние подписки.
type SubStatus string

const (
	SubActive   SubStatus = "active"
	SubExpired  SubStatus = "expired"
	SubDisabled SubStatus = "disabled"
)

// Subscription это подписка абонента. Цена и срок заморожены на момент покупки.
type Subscription struct {
	ID         int64
	UserID     int64
	TariffID   int64
	PeriodDays int
	Price      int64 // копейки: цена купленного срока вместе с продлёнными докупленными устройствами
	Trial      bool
	PanelUUID  string
	SubURL     string
	ExpiresAt  time.Time
	AutoRenew  bool
	Status     SubStatus
	CreatedAt  time.Time
	UpdatedAt  time.Time

	// Ждущая смена тарифа: включится, когда закончится текущий период. NextTariffID 0 значит смены нет.
	NextTariffID int64
	NextDays     int
	NextPrice    int64 // копейки, уже списаны с баланса
	// Докупленное: трафик действует до конца периода, устройства переходят в следующий.
	NextBuyID int64 // списание за ждущую смену
	// NextGift значит, что ждущая смена пришла подарком: её нельзя отменить, а NextPrice это цена подарка, не деньги к возврату.
	NextGift bool
	// AfterTariffID и AfterDays это тариф, который включится после платного пробного периода. 0 у обычной подписки.
	AfterTariffID int64
	AfterDays     int
	// PaidDays и PaidPrice это срок и цена своей покупки, которой оплачен идущий срок: по ним возврат платежа переводит
	// в дни то, что не покрыл баланс. Подарок их не меняет. 0: своих оплаченных дней в идущем сроке нет.
	PaidDays  int
	PaidPrice int64
	// ExtraDevicesUntil это когда докупленные устройства заканчиваются раньше конца подписки: дальше идут подаренные дни,
	// за которые они не оплачены. Нулевое время: устройства живут весь оплаченный период.
	ExtraDevicesUntil time.Time
	ExtraTrafficBytes int64
	ExtraTrafficUntil time.Time // конец периода, в котором куплен трафик
	ExtraDevices      int

	// Imported значит, что подписка перенесена из панели: лимиты и имя берутся из снимка Own, а не из тарифа.
	// Покупка нашего тарифа снимает признак.
	Imported bool
	Own      PanelLimits

	// Мягкий доступ после окончания платной подписки: GraceUntil пуст, пока его нет; GraceEndedAt это
	// когда закончился последний. ExpiresAt в мягком доступе остаётся прежней датой окончания.
	GraceUntil   time.Time
	GraceEndedAt time.Time
	// GraceSquads это сквады абонента в панели на входе в мягкий доступ, GraceSquadsKept говорит, что снимок снят.
	// После мягкого доступа они возвращаются, если у тарифа своих сквадов нет.
	GraceSquads     []string
	GraceSquadsKept bool
}

// PanelLimits это лимиты и имя пользователя в панели, перенесённые как есть.
type PanelLimits struct {
	Username     string
	TrafficBytes int64
	Devices      int
	Reset        string
	Squads       []string
}

// Reason это причина движения денег.
type Reason string

const (
	ReasonTopup    Reason = "topup"
	ReasonBuy      Reason = "buy"
	ReasonPromo    Reason = "promo"
	ReasonReferral Reason = "referral"
	ReasonAdmin    Reason = "admin"
	ReasonRefund   Reason = "refund"
	ReasonImport   Reason = "import"   // баланс, перенесённый из чужого бота при переезде
	ReasonWithdraw Reason = "withdraw" // заявка на вывод денег за друзей: сумма заморожена или выплачена
	ReasonRefBack  Reason = "ref_back" // бонус за друга снят: друг вернул платёж, за который он начислен
)

// LedgerEntry это одна строка истории денег. Сумма со знаком: плюс зачисление, минус списание.
type LedgerEntry struct {
	ID        int64
	UserID    int64
	Amount    int64
	Reason    Reason
	RefType   RefType // откуда движение: payment, refund, promo и т.п.
	RefID     int64   // 0, если ссылки нет; пара (RefType, RefID) двигает деньги один раз
	AdminID   int64   // 0, если правка не от админа
	Key       string  // ключ повтора у видов без номера события; пара (RefType, Key) у абонента двигает деньги один раз
	Comment   string
	CreatedAt time.Time
}

// PayStatus это состояние платежа.
type PayStatus string

const (
	PayPending  PayStatus = "pending"
	PayPaid     PayStatus = "paid"
	PayExpired  PayStatus = "expired"
	PayRefunded PayStatus = "refunded"
	PayFailed   PayStatus = "failed"
	// PayReview: касса подтвердила оплату не на ту сумму, деньги не зачислены. Кассу о платеже больше не спрашивают,
	// он не истекает и ждёт решения админа. Его ещё может зачислить уведомление кассы о верной сумме или закрыть возврат.
	PayReview PayStatus = "review"
)

// Payment это платёж через кассу.
type Payment struct {
	ID          int64
	UserID      int64
	Gateway     string
	Amount      int64 // копейки
	ExtAmount   int64 // сумма в валюте кассы, например в звёздах
	ExtCurrency string
	// Recurring: списание автоплатежа (звёзды, карта по согласию, подписка кассы), деньги сразу идут на продление.
	// Так же помечен первый платёж подписки кассы: пока он ждёт, номер кассы у него это номер подписки.
	Recurring  bool
	Status     PayStatus
	ExternalID string
	CreatedAt  time.Time
	PaidAt     time.Time
	RefundedAt time.Time // когда возвращён; нулевое время, если не возвращён
	// PartRefunded это сколько из Amount касса вернула частичными возвратами, копейки, PartRefundedExt то же в валюте
	// кассы, как ExtAmount. Возврат остатка снимает с абонента только Amount - PartRefunded. PartRefundedAt это когда
	// записан последний частичный возврат; нулевое время, если их не было.
	PartRefunded    int64
	PartRefundedExt int64
	PartRefundedAt  time.Time
	// Source это откуда создан платёж: пусто бот и Mini App, PaySourceWeb кабинет в браузере. От этого зависит адрес возврата из кассы.
	Source string
	// Buyer это покупатель для запроса к кассе. Ядро заполняет его перед Create, CreateSaving и CreateSubscription,
	// в базе его нет: у прочитанного платежа он пустой.
	Buyer PayBuyer
	// Description это описание подписки для формы оплаты кассы: текст recurring.sub_description с названием тарифа
	// на языке абонента. Ядро заполняет его перед CreateSubscription, в базе его нет.
	Description string
}

// PaySourceWeb помечает платёж, созданный в кабинете в браузере.
const PaySourceWeb = "web"
