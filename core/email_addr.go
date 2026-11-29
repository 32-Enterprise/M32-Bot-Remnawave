package core

import "strings"

// Пределы адреса почты (RFC 5321): всего 254, до собаки 64, метка домена 63.
const (
	maxEmail      = 254
	maxEmailLocal = 64
	maxEmailLabel = 63
)

// NormalizeEmail разбирает адрес и приводит его к нижнему регистру. Принимает обычные адреса: латиница, цифры,
// точка, подчёркивание, процент, плюс и дефис до собаки, домен из латинских меток (кириллический домен нужен
// в punycode). Имя с угловыми скобками, кавычки, запятые, пробелы, переводы строк, IP-адрес вместо домена и
// всё, что нельзя безопасно положить в заголовок письма или команду SMTP, отклоняется: ErrBadEmail.
func NormalizeEmail(s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" || len(s) > maxEmail {
		return "", ErrBadEmail
	}
	local, domain, ok := strings.Cut(s, "@")
	if !ok || !validEmailLocal(local) || !validEmailDomain(domain) {
		return "", ErrBadEmail
	}
	return s, nil
}

func validEmailLocal(l string) bool {
	if l == "" || len(l) > maxEmailLocal || l[0] == '.' || l[len(l)-1] == '.' || strings.Contains(l, "..") {
		return false
	}
	for i := 0; i < len(l); i++ {
		c := l[i]
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '.' || c == '_' || c == '%' || c == '+' || c == '-') {
			return false
		}
	}
	return true
}

func validEmailDomain(d string) bool {
	labels := strings.Split(d, ".")
	if len(labels) < 2 {
		return false
	}
	for _, l := range labels {
		if l == "" || len(l) > maxEmailLabel || l[0] == '-' || l[len(l)-1] == '-' {
			return false
		}
		for i := 0; i < len(l); i++ {
			c := l[i]
			if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
				return false
			}
		}
	}
	tld := labels[len(labels)-1]
	if len(tld) < 2 {
		return false
	}
	// Зона из одних цифр это не имя, а часть IP-адреса.
	for i := 0; i < len(tld); i++ {
		if tld[i] < '0' || tld[i] > '9' {
			return true
		}
	}
	return false
}
