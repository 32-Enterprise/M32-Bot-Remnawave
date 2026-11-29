package core

import "time"

// Назначения кода из письма.
const (
	CodeLogin = "login" // вход по почте
	CodeLink  = "link"  // привязка новой почты к аккаунту из открытого кабинета
)

// Пределы кода из письма.
const (
	emailCodeTTL      = 10 * time.Minute
	emailCodeAttempts = 5
	emailLiveCodes    = 3 // живых кодов на адрес: любой подходит, новый запрос не гасит прежние
	emailCodeDigits   = 6
)

// EmailCode это запрос кода на почту. Самого кода в базе нет: он считается из соли и секретного ключа сервера,
// поэтому по базе код не восстановить, а письму для отправки хватает номера строки.
type EmailCode struct {
	ID        int64
	Purpose   string
	Email     string
	UserID    int64 // для CodeLink аккаунт, к которому привязывают; для CodeLogin 0
	Salt      []byte
	Attempts  int // неверные попытки
	CreatedAt time.Time
	ExpiresAt time.Time
	UsedAt    time.Time // код использован или сгорел
}

// Live говорит, что код ещё можно ввести.
func (c EmailCode) Live(now time.Time) bool { return c.UsedAt.IsZero() && now.Before(c.ExpiresAt) }

// EmailTx это действия хранилища для почты: коды из писем.
type EmailTx interface {
	// CreateEmailCode записывает код и отдаёт его номер.
	CreateEmailCode(c EmailCode) (int64, error)
	// LiveEmailCodes отдаёт живые коды для почты, назначения и аккаунта: не использованные и не истёкшие к now,
	// старые первыми.
	LiveEmailCodes(email, purpose string, userID int64, now time.Time) ([]EmailCode, error)
	// SaveEmailCode записывает число неверных попыток и время использования.
	SaveEmailCode(c EmailCode) error
	// SeenIP говорит, открывал ли этот IP сессию аккаунта: адрес, с которого владелец уже входил.
	SeenIP(userID int64, ip string) (bool, error)
}
