package core

import "time"

// MigSource это бот, из которого переезжают.
type MigSource string

const (
	MigBedolaga  MigSource = "bedolaga"
	MigRemnashop MigSource = "remnashop"
)

// MigBundle это данные чужого бота для переезда, уже разобранные из его бэкапа: значения проверены по виду
// и пределам, но не сверены с нашей базой. Решения (кого переносить, какую подписку взять, как поступить с дублями
// Telegram ID) принимает ядро. Ссылки между записями идут по исходным id бота (Ref).
type MigBundle struct {
	Source    MigSource
	Users     []MigUser
	Subs      []MigSub // все подписки бота, у абонента их может быть несколько
	Promos    []MigPromo
	PromoUses []MigPromoUse
	Warnings  []MigWarning // что при разборе пропущено или понято не полностью
}

// MigUser это абонент чужого бота.
type MigUser struct {
	Ref           int64 // исходный id абонента в боте
	TgID          int64 // 0, если Telegram нет (вход по почте)
	Email         string
	EmailVerified bool
	Username      string // имя в Telegram без @
	Name          string // имя и фамилия
	Lang          string // "ru" или "en"; пусто, если бот язык не знает
	Banned        bool
	Deleted       bool // бот считает абонента удалённым
	CreatedAt     time.Time
	Balance       int64 // копейки
	NoBalance     bool  // баланса в рублях у бота нет, Balance не значит ничего
	TrialUsed     bool  // брал пробный
	Paid          bool  // платил: подписку или пополнение
	ReferrerRef   int64 // исходный id пригласившего, 0 если пришёл сам
}

// MigSub это подписка абонента чужого бота.
type MigSub struct {
	Ref          int64  // исходный id подписки
	UserRef      int64  // исходный id абонента
	PanelUUID    string // UUID пользователя панели 2.x, пусто если бот его не знает
	PanelID      int64  // номер пользователя панели 3.x, 0 если бот его не знает
	ShortUUID    string
	SubURL       string
	ExpireAt     time.Time
	Status       string // статус в боте в нижнем регистре: active, expired, disabled, deleted и др.
	Trial        bool
	Current      bool  // бот сам отметил подписку текущей у абонента (remnashop)
	TrafficBytes int64 // 0 значит без предела
	Devices      int   // 0 значит без предела
	Squads       []string
}

// MigPromo это промокод чужого бота. Kind пуст, если вид у нас не поддерживается: причина в Unsupported.
type MigPromo struct {
	Ref         int64
	Code        string
	Kind        PromoKind
	Unsupported string
	Value       int64 // копейки для PromoMoney, дни для PromoDays
	MaxUses     int   // 0 значит без предела
	Uses        int
	ExpiresAt   time.Time // нулевое время значит бессрочно
	Active      bool
	NewOnly     bool
}

// MigPromoUse это использование промокода абонентом.
type MigPromoUse struct {
	Code    string
	UserRef int64
}

// MigWarning это запись, пропущенная или прочитанная не полностью, с причиной. Ref это исходный id записи,
// 0 если его нет.
type MigWarning struct {
	Table  string
	Ref    int64
	Reason string
}
