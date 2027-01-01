package core

import (
	"context"
	"crypto/rand"
	"io"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Clock даёт текущее время. Тесты подставляют часы, которые двигают руками.
type Clock interface {
	Now() time.Time
}

// SystemClock это настоящие часы.
type SystemClock struct{}

func (SystemClock) Now() time.Time { return time.Now() }

// Store это хранилище ядра. Реализует его пакет store на SQLite, в тестах стоит фейк из coretest.
type Store interface {
	AdminStore
	ConsoleStore
	GrowthStore
	RetentionStore
	ScreenPhotoStore
	DesignStore
	WithdrawStore
	ReadKeyStore
	// EmailCode читает код из письма с читающего соединения: письмо собирается вне транзакции.
	EmailCode(ctx context.Context, id int64) (EmailCode, error)
	// AbsorbedInto отдаёт аккаунт, в котором сейчас влитый аккаунт from: его записи журнала связываний переезжают при
	// каждом вливании. Читает с читающего соединения, уведомление собирается вне транзакции. Не вливали: ErrNotFound.
	AbsorbedInto(ctx context.Context, from int64) (int64, error)
	RecurringStore
	// Tx выполняет fn в одной транзакции: либо всё, либо ничего.
	Tx(ctx context.Context, fn func(Tx) error) error
	User(ctx context.Context, id int64) (User, error)
	UserByTg(ctx context.Context, tgID int64) (User, error)
	// Ledger отдаёт историю денег абонента, новые строки первыми.
	Ledger(ctx context.Context, userID int64, limit int) ([]LedgerEntry, error)
	// Tariffs отдаёт тарифы в порядке админа. onlyActive оставляет только те, что продаются.
	Tariffs(ctx context.Context, onlyActive bool) ([]Tariff, error)
	SubByUser(ctx context.Context, userID int64) (Subscription, error)
	RefStats(ctx context.Context, userID int64) (RefStats, error)
	Admins(ctx context.Context) ([]Admin, error)
	// Sessions отдаёт сессии админки, которые открыты и не истекли к моменту now.
	Sessions(ctx context.Context, now time.Time) ([]Session, error)
	// SubsInPanel отдаёт подписки, у которых уже есть абонент в панели. Нужно для сверки.
	SubsInPanel(ctx context.Context) ([]Subscription, error)

	// DueTasks отдаёт невыполненные задачи очереди, время которых пришло: массовые (EnqueueBulk) после всех остальных.
	DueTasks(ctx context.Context, now time.Time, limit int) ([]Task, error)
	TaskDone(ctx context.Context, id int64, at time.Time) error
	TaskFailed(ctx context.Context, id int64, attempts int, next time.Time, lastErr string) error
	// StuckTasks отдаёт невыполненные задачи старше before, о которых админу ещё не сообщали. Массовая задача без
	// попыток не зависла: до неё ещё не дошла очередь.
	// Уведомления админу сюда не попадают, иначе тревога о тревоге шла бы по кругу.
	StuckTasks(ctx context.Context, before time.Time) ([]Task, error)

	// UserSession читает сессию абонента с читающего соединения: проверка токена на каждом запросе не занимает пишущее.
	UserSession(ctx context.Context, tokenHash []byte) (UserSession, error)

	// DeleteSupportBefore удаляет связи поддержки старше before.
	DeleteSupportBefore(ctx context.Context, before time.Time) (int, error)

	// PendingPayments отдаёт платежи «ожидает», созданные раньше before.
	PendingPayments(ctx context.Context, before time.Time) ([]Payment, error)
}

// Tx это действия внутри транзакции. Все изменения ядра идут только через Tx.
type Tx interface {
	AdminTx
	CabinetTx
	GrowthTx
	RetentionTx
	ScreenPhotoTx
	DesignTx
	ReadKeyTx
	EmailTx
	LinkTx
	RecurringTx
	StarSubTx
	WithdrawTx
	RefShareTx
	User(id int64) (User, error)
	UserByTg(tgID int64) (User, error)
	// UserByEmail находит абонента по почте (нижний регистр). Нет такого: ErrNotFound.
	UserByEmail(email string) (User, error)
	// CreateUser создаёт абонента. Повтор Telegram ID, почты или реферального кода даёт ErrDuplicate.
	// TgID 0 значит абонента без Telegram, пустая Email значит абонента без почты.
	CreateUser(u User) (int64, error)
	UserByRef(code string) (User, error)
	// AddLedger пишет строку истории и меняет кэш баланса. Повтор пары (RefType, RefID) или у того же абонента
	// пары (RefType, Key) даёт ErrDuplicate, уход в минус даёт ErrNotEnoughMoney. Зовёт его только post (ledger.go).
	AddLedger(e LedgerEntry) (int64, error)
	SetTrialUsed(userID int64) error
	// SetUnreachable отмечает, что абонент заблокировал бота. Нулевое время снимает отметку.
	SetUnreachable(userID int64, at time.Time) error
	// SetBanned ставит бан. Нулевое время снимает его.
	SetBanned(userID int64, at time.Time) error
	// AddSupportMsg запоминает, что сообщение в группе поддержки относится к абоненту.
	AddSupportMsg(chatID, chatMsgID, userID int64, at time.Time) error
	// SupportMsg отдаёт абонента и время связи по сообщению в группе. Нет связи: ErrNotFound.
	SupportMsg(chatID, chatMsgID int64) (userID int64, at time.Time, err error)
	// SetLang меняет язык абонента.
	SetLang(userID int64, lang string) error
	// SetReferrer запоминает, кто привёл абонента. Нужен переезду из чужого бота: связь ставится после переноса
	// всех абонентов. При регистрации пригласивший пишется сразу в CreateUser.
	SetReferrer(userID, referrerID int64) error
	// SetScreenMsg запоминает сообщение-экран абонента.
	SetScreenMsg(userID, msgID int64) error
	// AcceptLegal записывает согласие абонента с офертой и политикой версии version.
	AcceptLegal(userID int64, version string, at time.Time) error

	Tariff(id int64) (Tariff, error)
	// SaveTariff создаёт тариф (ID == 0) или заменяет его вместе с периодами.
	SaveTariff(t Tariff) (int64, error)

	Sub(id int64) (Subscription, error)
	SubByUser(userID int64) (Subscription, error)
	// SubByPanel находит подписку по идентификатору в панели. Пустой ref ничего не находит.
	SubByPanel(ref string) (Subscription, error)
	// PanelNameTaken говорит, что имя name в панели осталось за другой подпиской, не subID (Own.Username).
	PanelNameTaken(name string, subID int64) (bool, error)
	// SaveSub создаёт подписку (ID == 0) или обновляет её.
	SaveSub(s Subscription) (int64, error)
	// ActiveSubsUntil отдаёт активные подписки, которые кончаются не позже t.
	ActiveSubsUntil(t time.Time) ([]Subscription, error)
	// ActiveSubsOfTariff отдаёт активные подписки тарифа по возрастанию номера.
	ActiveSubsOfTariff(tariffID int64) ([]Subscription, error)
	// ActiveTrialSubs отдаёт активные пробные подписки по возрастанию номера.
	ActiveTrialSubs() ([]Subscription, error)
	// ExtraTrafficEnded отдаёт активные подписки, у которых докупленный трафик кончился не позже t.
	ExtraTrafficEnded(t time.Time) ([]Subscription, error)

	// Enqueue кладёт задачу в очередь (outbox). Она выполнится после коммита и будет повторяться до успеха.
	Enqueue(kind string, payload []byte, at time.Time) (int64, error)
	// EnqueueBulk кладёт массовую задачу: она выполнится, когда в очереди не останется других задач, время которых пришло.
	EnqueueBulk(kind string, payload []byte, at time.Time) error
	// AddNotice отмечает отправленное уведомление. false значит, что такое уже было.
	AddNotice(userID int64, kind, ref string, at time.Time) (bool, error)
	// MarkAlerted отмечает, что о задачах админу уже сообщили.
	MarkAlerted(ids []int64) error
	// PruneTasks стирает задачи, выполненные раньше before. Невыполненные остаются.
	PruneTasks(before time.Time) error

	CreatePayment(p Payment) (int64, error)
	Payment(id int64) (Payment, error)
	PaymentByExt(gateway, externalID string) (Payment, error)
	// PaidSum это сколько абонент заплатил настоящими деньгами: сумма оплаченных платежей, копейки.
	PaidSum(userID int64) (int64, error)
	// RefRealUsed это сколько настоящих денег абонента уже пошло в счёт процента рефералки, копейки.
	RefRealUsed(userID int64) (int64, error)
	// AddRefRealUsed прибавляет к RefRealUsed сумму покупки, оплаченную настоящими деньгами.
	AddRefRealUsed(userID, amount int64) error
	// SetPaymentExt запоминает номер и сумму платежа в кассе.
	SetPaymentExt(id int64, externalID string, extAmount int64, extCurrency string) error
	// MarkReview переводит неоплаченный платёж («ожидает», «истёк» или «ошибка») в «на проверке» (PayReview).
	// false значит, что он уже на проверке, оплачен или возвращён.
	MarkReview(id int64) (bool, error)
	// MarkPaid переводит платёж в «оплачен» из «ожидает», «истёк», «ошибка» или «на проверке»: деньги могли прийти
	// позже срока.
	// false значит, что платёж уже оплачен или возвращён.
	// Пустой externalID оставляет прежний номер.
	MarkPaid(id int64, externalID string, at time.Time) (bool, error)
	// MarkPartRefund записывает у платежа сумму частичных возвратов: back в копейках, backExt в валюте кассы, и время.
	// Пишет, только если backExt больше записанной и платёж не возвращён целиком; false значит, что записывать нечего.
	MarkPartRefund(id, back, backExt int64, at time.Time) (bool, error)
	// Promo ищет промокод без учёта регистра.
	Promo(code string) (Promo, error)
	SavePromo(p Promo) (int64, error)
	// UsePromo отмечает активацию: повтор того же абонента даёт ErrDuplicate, исчерпанный лимит ErrPromoExhausted.
	UsePromo(promoID, userID int64, at time.Time) error

	// Limit читает счётчик попыток по ключу (например promo:42). Нет счётчика: 0 и нулевое время.
	Limit(key string) (count int, until time.Time, err error)
	SetLimit(key string, count int, until time.Time) error

	Admin(tgID int64) (Admin, error)
	// SaveAdmin создаёт или заменяет админа.
	SaveAdmin(a Admin) error
	// AddAudit пишет строку журнала действий. Правки и удаления журнала нет.
	AddAudit(a AuditEntry) error

	CreateConfirm(cf Confirm) (int64, error)
	Confirm(id int64) (Confirm, error)
	// AnswerConfirm записывает ответ, только если ответа ещё нет и срок не вышел. false значит поздно.
	AnswerConfirm(id int64, answer string, at time.Time) (bool, error)
	// UseConfirm отмечает, что подтверждением воспользовались. Второй раз false.
	UseConfirm(id int64, at time.Time) (bool, error)

	CreateSession(tokenHash []byte, s Session) error
	Session(tokenHash []byte) (Session, error)
	// TouchSession запоминает время последнего запроса сессии.
	TouchSession(tokenHash []byte, at time.Time) error
	CloseSession(id string, at time.Time) error
	CloseAdminSessions(adminTg int64, at time.Time) error

	AdminChat() (AdminChat, error)
	SaveAdminChat(ch AdminChat) error

	SetPendingBuy(pb PendingBuy) error
	// PendingBuy отдаёт запомненный выбор абонента. Нет выбора: ErrNotFound.
	PendingBuy(userID int64) (PendingBuy, error)
	DeletePendingBuy(userID int64) error

	// SetPaymentStatus меняет статус, только если сейчас он from. false значит, что статус уже другой.
	SetPaymentStatus(id int64, from, to PayStatus) (bool, error)
}

// Notifier отправляет уведомления. Реализует его бот, до бота задачи ждут в очереди. Telegram попросил подождать:
// ошибка *RetryAfter сразу, без ожидания внутри вызова, очередь откладывает задачу на этот срок.
type Notifier interface {
	User(ctx context.Context, n NotifyTask) error
	Admin(ctx context.Context, n AdminTask) error
	// Owner шлёт тревогу безопасности владельцу в личку.
	Owner(ctx context.Context, n AdminTask) error
	// Confirm шлёт админу в личку сообщение с кнопками «Да» и «Нет».
	Confirm(ctx context.Context, n ConfirmTask) error
}

// Channels говорит, подписан ли человек на канал. Реализует бот через getChatMember.
type Channels interface {
	IsMember(ctx context.Context, channel string, tgID int64) (bool, error)
}

// Config это настройки, которые читает ядро. Реализует их пакет settings.
type Config interface {
	Bool(key string) bool
	Int(key string) int64
	String(key string) string
}

// Deps это всё, что ядру нужно снаружи.
type Deps struct {
	Store    Store
	Clock    Clock
	Config   Config
	Panel    Panel
	Notifier Notifier
	// Mailer шлёт письма. Может быть nil: письма не уходят, задачи писем считаются выполненными.
	Mailer   Mailer
	Gateways []Gateway
	Telegram TelegramAPI
	// Photos загружает фото экранов в Telegram. nil: фото экранов не задаются.
	Photos PhotoUploader
	// Sender шлёт сообщения рассылки. Может быть nil: рассылки не отправляются.
	Sender BroadcastSender
	// Texts это редактор текстов бота. Может быть nil: правка текстов недоступна.
	Texts TextEditor
	// Channels проверяет подписку на канал перед пробным периодом. Может быть nil: проверки не будет.
	Channels Channels
	// Group спрашивает Telegram о группе уведомлений и шлёт в её темы. nil: админка видит группу только из базы.
	Group GroupTelegram
	// Profile читает и меняет профиль бота в Telegram. nil: профиль из админки не меняется.
	Profile BotProfileAPI
	// OwnerID это Telegram ID владельца из окружения. Изнутри системы он не меняется.
	OwnerID int64
	// BotTokenEnvMark это отпечаток BOT_TOKEN из окружения (settings.BotTokenMark). Смена токена на экране «Бот»
	// пишет его той же транзакцией, что новый токен: по нему settings.BotToken решает, какой токен главнее.
	BotTokenEnvMark string
	// GiftKey это секрет, из которого выводятся коды подарков. Пусто: ключ случайный на время жизни процесса.
	GiftKey []byte
	// MailKey это секрет, из которого считаются коды из писем и подписи ссылок отписки. Пусто: ключ случайный
	// на время жизни процесса, и коды, выданные до перезапуска, перестают подходить.
	MailKey []byte
	// PublicURL это публичный адрес сервиса: письма ведут по нему в кабинет и на отписку.
	PublicURL string
	// Secrets это фильтр секретов журнала. Ядро добавляет в него новые ключи после их смены
	// и пропускает через него тексты ошибок, которые пишет в базу. Может быть nil.
	Secrets SecretFilter
	// Methods шифрует способы оплаты автоплатежа. nil: автоплатёж выключен.
	Methods MethodSealer
	// StarSubs отменяет автоплатежи звёздами в Telegram. nil: задачи отмены ждут, пока его подключат.
	StarSubs StarSubCanceler
	// BotBackups хранит бэкапы чужих ботов, загруженные из админки для переезда. nil: переезд из админки недоступен.
	BotBackups BotBackups
	Log        *slog.Logger
}

// SecretFilter это фильтр секретов: запомнить секрет и вычистить известные секреты из строки.
type SecretFilter interface {
	Add(vals ...string)
	String(text string) string
}

// Core это сценарии ядра. Бот, Mini App и админка зовут только их.
type Core struct {
	store    Store
	clock    Clock
	cfg      Config
	panel    Panel
	notifier Notifier
	mailer   Mailer
	gateways []Gateway
	telegram TelegramAPI
	photos   PhotoUploader
	// photoMu не даёт сотне абонентов разом загружать одно фото заново после смены токена бота.
	photoMu  sync.Mutex
	sender   BroadcastSender
	texts    TextEditor
	importMu sync.Mutex
	importAt atomic.Value // time.Time: когда был последний пробный прогон импорта
	bcNext   atomic.Value // time.Time: раньше этого момента пачка рассылки не уходит
	// bcStuck это абонент, которого ждёт рассылка, и сколько раз подряд (bcWait).
	bcStuck struct {
		user int64
		n    int
	}
	botTitle atomic.Value // string: имя бота (first_name из getMe), запасное название сервиса
	channels Channels
	group    GroupTelegram
	profile  BotProfileAPI
	probes   probeLimit
	owner    int64
	giftKey  []byte
	mailKey  []byte
	pubURL   string
	log      *slog.Logger
	kick     chan struct{}
	secrets  pending
	envMark  string // отпечаток BOT_TOKEN окружения, пишется вместе с новым токеном бота
	runs     runs
	bg       background
	filter   SecretFilter
	methods  MethodSealer
	starSubs StarSubCanceler
	actions  map[string]action
	backups  BotBackups
	botFiles pendingFiles
	// designFiles это распакованные архивы своего дизайна для раздачи с /design/.
	designFiles designCache
	// mailHealth это серия отказов почты подряд: тревога владельцу и пункт «Нужно внимание».
	mailHealth mailHealth
}

// New собирает ядро. Часы, уведомления и журнал можно не задавать: будут настоящие часы,
// очередь уведомлений будет ждать бота, журнал никуда не пишет.
func New(d Deps) *Core {
	if d.Clock == nil {
		d.Clock = SystemClock{}
	}
	if d.Notifier == nil {
		d.Notifier = noNotifier{}
	}
	if d.Log == nil {
		d.Log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	if d.Mailer == nil {
		d.Mailer = noMailer{}
	}
	c := &Core{
		mailer: d.Mailer, store: d.Store, clock: d.Clock, cfg: d.Config, panel: d.Panel,
		notifier: d.Notifier, gateways: d.Gateways, telegram: d.Telegram, photos: d.Photos, channels: d.Channels, group: d.Group, owner: d.OwnerID, log: d.Log,
		kick: make(chan struct{}, 1), actions: map[string]action{}, filter: d.Secrets, methods: d.Methods,
		sender: d.Sender, texts: d.Texts, starSubs: d.StarSubs, backups: d.BotBackups, profile: d.Profile,
	}
	c.giftKey, c.envMark = d.GiftKey, d.BotTokenEnvMark
	if len(c.giftKey) == 0 {
		c.giftKey = make([]byte, 32)
		_, _ = rand.Read(c.giftKey) // rand.Read в Go не возвращает ошибку
	}
	c.mailKey, c.pubURL = d.MailKey, strings.TrimRight(d.PublicURL, "/")
	if len(c.mailKey) == 0 {
		c.mailKey = make([]byte, 32)
		_, _ = rand.Read(c.mailKey)
	}
	c.bcNext.Store(time.Time{})
	c.actions["setting"] = action{perm: PermOwner, fn: c.onSettingApproved}
	c.actions["broadcast_start"] = action{perm: PermBroadcast, fn: c.onBroadcastApproved}
	c.actions["text_set"] = action{perm: PermOwner, fn: c.onTextApproved}
	c.actions["maintenance_text"] = action{perm: PermOwner, fn: c.onMaintenanceTextApproved}
	c.actions["tariff_save"] = action{perm: PermTariffs, fn: c.onTariffApproved}
	c.actions["import"] = action{perm: PermOwner, start: c.startImport}
	c.actions["import_bot"] = action{perm: PermOwner, start: c.startBotImport}
	return c
}

// Kick сигналит воркеру очереди, что появились задачи. Воркер слушает его вместе с таймером.
func (c *Core) Kick() <-chan struct{} { return c.kick }

// tx выполняет транзакцию и после успеха будит воркер очереди, чтобы задача ушла сразу.
func (c *Core) tx(ctx context.Context, fn func(Tx) error) error {
	if err := c.store.Tx(ctx, fn); err != nil {
		return err
	}
	select {
	case c.kick <- struct{}{}:
	default:
	}
	return nil
}
