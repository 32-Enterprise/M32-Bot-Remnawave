package core

// LocalMailHost говорит, что SMTP-сервер на этой же машине: только ему письма и пароль идут без шифрования
// (mail.security=none).
func LocalMailHost(host string) bool {
	switch host {
	case "localhost", "127.0.0.1", "::1", "[::1]":
		return true
	}
	return false
}

// checkMailSecurity не сохраняет почту без шифрования с чужим сервером: письма и пароль SMTP шли бы по сети
// открытым текстом, и отправка такие письма не шлёт. Пустой адрес сервера годится: без него письма не уходят вовсе.
func (c *Core) checkMailSecurity(p settingPayload, cfg Config) error {
	if p.Key != "mail.host" && p.Key != "mail.security" {
		return nil
	}
	value := p.Value
	if p.Reset {
		def, _ := settingDef(p.Key)
		value = def.Default
	}
	view := draftConfig{base: cfg, over: map[string]string{p.Key: value}}
	host := view.String("mail.host")
	if view.String("mail.security") != "none" || host == "" || LocalMailHost(host) {
		return nil
	}
	return WithDetail(ErrBadSetting, "без шифрования (none) письма уходят только на сервер этой же машины: localhost или 127.0.0.1")
}
