package mail

import (
	"errors"
	"net"
	"strconv"
	"strings"
)

// Режимы защиты соединения с SMTP-сервером.
const (
	SecurityStartTLS = "starttls" // обычное соединение, затем STARTTLS (порт 587)
	SecurityTLS      = "tls"      // сразу TLS (порт 465)
	SecurityNone     = "none"     // без шифрования: только для локального сервера
)

// Config это настройки SMTP. Пароль секретный: его нельзя печатать, писать в журнал и в ошибки.
type Config struct {
	Enabled  bool
	Host     string
	Port     int
	Security string
	User     string
	Password string
	From     string // адрес отправителя
	FromName string // имя отправителя, может быть пустым
}

// Ошибки настроек.
var (
	ErrBadHost     = errors.New("адрес SMTP-сервера: имя или IP без пробелов и двоеточий")
	ErrBadSecurity = errors.New("защита соединения: starttls, tls или none")
)

// Addr это адрес сервера для соединения.
func (c Config) Addr() string { return net.JoinHostPort(c.Host, strconv.Itoa(c.Port)) }

// CheckHost проверяет адрес SMTP-сервера из настройки: имя или IP, без схемы, порта и пробелов.
func CheckHost(v string) error {
	if v == "" {
		return nil
	}
	if len(v) > 253 || strings.ContainsAny(v, " \t\r\n/:@\\") {
		return ErrBadHost
	}
	return nil
}

// CheckSecurity проверяет режим защиты соединения.
func CheckSecurity(v string) error {
	switch v {
	case SecurityStartTLS, SecurityTLS, SecurityNone:
		return nil
	}
	return ErrBadSecurity
}

// checkTransport не даёт слать письма и пароль открытым текстом на чужой сервер: режим none годится только для
// сервера на этой же машине.
func checkTransport(c Config) error {
	if c.Security != SecurityNone {
		return nil
	}
	if c.Host == "localhost" || c.Host == "127.0.0.1" || c.Host == "::1" || c.Host == "[::1]" {
		return nil
	}
	return errors.New("mail.security=none разрешён только для сервера на этой машине (localhost или 127.0.0.1)")
}
