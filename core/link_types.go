package core

import "time"

// Footprint это что есть у аккаунта: по нему решают, пустой ли он. Пустой аккаунт можно влить в другой,
// непустой нельзя: слияния данных нет.
type Footprint struct {
	Balance  int64 // копейки на балансе
	Ledger   int   // записей в истории денег
	Subs     int   // подписок, в том числе закончившихся и пробных
	Payments int   // платежей любого статуса
	Gifts    int   // подарков, купленных или полученных
	Invited  int   // приглашённых этим аккаунтом: они остались бы без пригласившего, а он без бонусов
}

// Empty говорит, что у аккаунта нет денег, подписки, платежей, подарков и приглашённых.
func (f Footprint) Empty() bool {
	return f.Balance == 0 && f.Ledger == 0 && f.Subs == 0 && f.Payments == 0 && f.Gifts == 0 && f.Invited == 0
}

// TgLink это ссылка «привязать Telegram» (t.me/<бот>?start=link_<nonce>). В базе хэш nonce.
type TgLink struct {
	ID        int64
	NonceHash []byte
	UserID    int64 // аккаунт по почте, к которому привязывают Telegram
	TgID      int64 // кто открыл ссылку в боте; 0, пока никто
	CreatedAt time.Time
	ExpiresAt time.Time
	UsedAt    time.Time
}

// Виды связывания в журнале.
const (
	LinkKindEmail    = "email"
	LinkKindTelegram = "telegram"
)

// AccountLink это запись журнала связываний: что получил аккаунт и какой пустой аккаунт влит (0, если никакой).
type AccountLink struct {
	UserID     int64
	Kind       string
	AbsorbedID int64
	At         time.Time
}

// LinkTx это действия хранилища для связывания аккаунтов.
type LinkTx interface {
	// SetUserEmail записывает подтверждённую почту. Занятая другим аккаунтом почта даёт ErrDuplicate.
	SetUserEmail(userID int64, email string, verifiedAt time.Time) error
	// SetUserTg записывает Telegram ID и имя. Занятый другим аккаунтом Telegram ID даёт ErrDuplicate.
	// Отметки «бот заблокирован» и сообщения-экрана сбрасываются: это новая связь с ботом.
	SetUserTg(userID, tgID int64, username string) error
	// UserFootprint считает, что есть у аккаунта.
	UserFootprint(userID int64) (Footprint, error)
	// AbsorbUser вливает пустой аккаунт from в into: приглашённые им переходят к into, пробный и использованные
	// промокоды запоминаются, его сессии, коды и ссылки удаляются, затем удаляется он сам.
	AbsorbUser(into, from int64) error
	AddAccountLink(l AccountLink) error
	CreateTgLink(l TgLink) (int64, error)
	TgLink(id int64) (TgLink, error)
	TgLinkByNonce(hash []byte) (TgLink, error)
	SaveTgLink(l TgLink) error
	// CloseTgLinks гасит все неиспользованные ссылки привязки Telegram этого аккаунта: живая только последняя.
	CloseTgLinks(userID int64, at time.Time) error
	// LastAccountLink отдаёт последнюю запись журнала связываний аккаунта любого вида. Записи влитого аккаунта
	// переезжают к нему, но остаются раньше записи о вливании. Нет записей: ErrNotFound.
	LastAccountLink(userID int64) (AccountLink, error)
	// ClearUserTg отвязывает Telegram от аккаунта: Telegram ID и имя пустые.
	ClearUserTg(userID int64) error
	// HasAutopayConsent говорит, есть ли у аккаунта хоть одна запись в таблицах автоплатежа: согласие в любом состоянии
	// или предложение согласия при оплате. Такой аккаунт не пустой: на его номер ссылаются записи, и вливать его нельзя.
	HasAutopayConsent(userID int64) (bool, error)
	// SetNotifyMail записывает выбор «слать уведомления ещё и на почту».
	SetNotifyMail(userID int64, on bool) error
	// SetMailOff записывает отписку от писем кроме служебных (и возврат в рассылку).
	SetMailOff(userID int64, off bool) error
}
