package core

import (
	"context"
	"time"
)

// ConsentStatus это состояние согласия на автоплатёж.
type ConsentStatus string

const (
	ConsentActive  ConsentStatus = "active"  // списания идут
	ConsentPaused  ConsentStatus = "paused"  // списаний нет, ждём подтверждения абонента
	ConsentRevoked ConsentStatus = "revoked" // отключено, способ оплаты забыт
)

// Причины приостановки согласия.
const (
	PauseFails  = "fails"  // два отказа подряд
	PausePrice  = "price"  // цена периода изменилась
	PauseTariff = "tariff" // абонент перешёл на другой тариф или срок
)

// Consent это согласие абонента на автоплатёж. Способ оплаты хранится только ссылкой кассы и зашифрованным.
type Consent struct {
	ID        int64
	UserID    int64
	Gateway   string
	MethodEnc string // ссылка кассы на способ оплаты, зашифрована; пусто после отзыва
	TariffID  int64
	Days      int
	Amount    int64  // копейки, сумма, на которую согласился абонент
	Terms     string // текст условий, который абонент видел до оплаты
	Status    ConsentStatus
	Why       string // причина приостановки, пусто у живого согласия
	Fails     int
	// NextAt: раньше этого момента повторно не списываем. У подписки кассы (Scheduled) это когда пришло последнее
	// списание, а при просрочке (Fails > 0) конец срока, который просроченное списание продлевало.
	NextAt    time.Time
	CreatedAt time.Time
	PausedAt  time.Time
	RevokedAt time.Time
	// Scheduled значит, что подписку ведёт касса: она сама списывает раз в период, а мы принимаем её уведомления.
	// RefHash это хэш номера подписки в кассе.
	Scheduled bool
	RefHash   string
}

// ConsentOffer это согласие, данное при создании платежа. Станет согласием, когда касса подтвердит оплату и вернёт способ.
type ConsentOffer struct {
	PaymentID int64
	UserID    int64
	TariffID  int64
	Days      int
	Amount    int64
	Terms     string
	Trial     bool // платёж это пробный период: тариф начнётся после него
	CreatedAt time.Time
}

// AttemptStatus это исход попытки списания.
type AttemptStatus string

const (
	AttemptPending AttemptStatus = "pending" // касса принимает, ждём подтверждения
	AttemptPaid    AttemptStatus = "paid"
	AttemptFailed  AttemptStatus = "failed"
)

// ChargeAttempt это попытка списания за период. Period это дата окончания подписки, которую продлеваем.
type ChargeAttempt struct {
	ID        int64
	ConsentID int64
	Period    time.Time
	N         int
	PaymentID int64
	Status    AttemptStatus
	Renewed   bool // по этой попытке подписка уже продлена
	CreatedAt time.Time
}

// RecurringStore это чтение согласий с читающего соединения.
type RecurringStore interface {
	// UserConsents отдаёт согласия абонента, новые первыми (с отключёнными).
	UserConsents(ctx context.Context, userID int64) ([]Consent, error)
}

// RecurringTx это согласия, ожидающие оплаты согласия и попытки списания внутри транзакции.
type RecurringTx interface {
	// SaveOffer запоминает согласие, данное при платеже. Повтор для того же платежа заменяет прежнее.
	SaveOffer(o ConsentOffer) error
	OfferByPayment(paymentID int64) (ConsentOffer, error)
	DeleteOffer(paymentID int64) error
	// OldOffers отдаёт предложения, созданные раньше before.
	OldOffers(before time.Time) ([]ConsentOffer, error)
	// CreateConsent создаёт согласие. Второе живое согласие абонента даёт ErrDuplicate.
	CreateConsent(c Consent) (int64, error)
	Consent(id int64) (Consent, error)
	// LiveConsent отдаёт живое (не отозванное) согласие абонента. Нет: ErrNotFound.
	LiveConsent(userID int64) (Consent, error)
	// ConsentByRef находит согласие подписки кассы по хэшу номера подписки, в любом состоянии.
	ConsentByRef(gateway, refHash string) (Consent, error)
	SaveConsent(c Consent) error
	// LiveConsents отдаёт все согласия в состоянии active или paused.
	LiveConsents() ([]Consent, error)
	// AddAttempt создаёт попытку. Повтор той же тройки (согласие, период, номер) даёт ErrDuplicate.
	AddAttempt(a ChargeAttempt) (int64, error)
	SaveAttempt(a ChargeAttempt) error
	AttemptByPayment(paymentID int64) (ChargeAttempt, error)
	// LastAttempt отдаёт последнюю попытку согласия за период. Нет: ErrNotFound.
	LastAttempt(consentID int64, period time.Time) (ChargeAttempt, error)
	// PendingAttempts отдаёт открытые попытки: ждущие подтверждения кассы и оплаченные, по которым подписка ещё не продлена.
	PendingAttempts() ([]ChargeAttempt, error)
	// RevokedWithMethod отдаёт отозванные согласия, способ которых ещё не отозван у кассы.
	RevokedWithMethod() ([]Consent, error)
}
