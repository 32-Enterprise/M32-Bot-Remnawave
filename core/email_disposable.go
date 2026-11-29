package core

import (
	"slices"
	"strings"
)

// disposableDomains это известные сервисы одноразовых адресов. Список короткий и намеренно не претендует на полноту:
// владелец дополняет его настройкой mail.block_domains.
var disposableDomains = []string{
	"mailinator.com", "guerrillamail.com", "guerrillamail.net", "guerrillamail.org", "guerrillamailblock.com", "sharklasers.com",
	"grr.la", "10minutemail.com", "10minutemail.net", "temp-mail.org", "tempmail.com", "tempmail.net", "tempmailo.com",
	"throwawaymail.com", "yopmail.com", "yopmail.net", "trashmail.com", "trashmail.net", "dispostable.com", "getnada.com",
	"maildrop.cc", "fakeinbox.com", "mailnesia.com", "mintemail.com", "mohmal.com", "spamgourmet.com", "mytemp.email",
	"emailondeck.com", "burnermail.io", "discard.email", "tempinbox.com", "mailcatch.com", "moakt.com", "tmpmail.org",
	"tmpmail.net", "tmail.ws", "33mail.com", "anonbox.net", "dropmail.me", "emltmp.com", "inboxkitten.com", "minuteinbox.com",
	"tempr.email", "temp-mail.io", "mail.tm", "1secmail.com", "1secmail.org", "1secmail.net", "linshiyouxiang.net",
}

// disposable говорит, что домен адреса запрещён: настройка mail.block_disposable включает встроенный список,
// а mail.block_domains (домены через запятую) действует всегда, как только задан.
func (c *Core) disposable(email string) bool {
	domain := email[strings.LastIndexByte(email, '@')+1:]
	for _, d := range splitList(strings.ToLower(c.cfg.String("mail.block_domains"))) {
		if domainIs(domain, d) {
			return true
		}
	}
	if !c.cfg.Bool("mail.block_disposable") {
		return false
	}
	return slices.ContainsFunc(disposableDomains, func(d string) bool { return domainIs(domain, d) })
}

// domainIs говорит, что domain это d или его поддомен.
func domainIs(domain, d string) bool {
	return domain == d || strings.HasSuffix(domain, "."+d)
}
