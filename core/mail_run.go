package core

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
)

// runMail отправляет письмо из очереди. Адрес и язык берутся из базы сейчас, не из задачи: письмо влитого аккаунта
// идёт на почту аккаунта, в который его влили (recipient). Нет почты у абонента или отписка от неслужебных писем
// к этому моменту: письмо не нужно, задача выполнена. Выключенная почта тоже не повод повторять: ErrMailOff
// закрывает задачу.
func (c *Core) runMail(ctx context.Context, payload []byte) error {
	var n MailTask
	if err := json.Unmarshal(payload, &n); err != nil {
		return err
	}
	var m MailMessage
	var ok bool
	var err error
	if n.CodeID != 0 {
		m, ok, err = c.codeMail(ctx, n)
	} else {
		m, ok, err = c.userMail(ctx, n)
	}
	if err != nil || !ok {
		return err
	}
	m.Vars = c.withURL(m.Vars)
	err = c.mailer.Send(ctx, m)
	if errors.Is(err, ErrMailOff) {
		return nil
	}
	return err
}

// withURL добавляет в подстановки адрес кабинета, если публичный адрес известен.
func (c *Core) withURL(vars map[string]string) map[string]string {
	if c.pubURL == "" {
		return vars
	}
	out := make(map[string]string, len(vars)+1)
	for k, v := range vars {
		out[k] = v
	}
	if _, ok := out["url"]; !ok {
		out["url"] = c.pubURL + "/app/"
	}
	return out
}

// userMail собирает письмо абоненту по уведомлению. ok false значит, что письмо уже не нужно.
func (c *Core) userMail(ctx context.Context, n MailTask) (MailMessage, bool, error) {
	u, ok, err := c.recipient(ctx, n.UserID)
	if err != nil || !ok {
		return MailMessage{}, false, err
	}
	if u.Email == "" || (!n.Force && !mailWanted(u, n.Key)) {
		return MailMessage{}, false, nil
	}
	m := MailMessage{To: u.Email, Lang: u.Lang, Key: n.Key, Vars: n.Vars}
	// Служебные письма без отписки; остальные несут ссылку в один клик (RFC 8058).
	if !serviceMail[n.Key] && c.pubURL != "" {
		m.Unsubscribe = c.pubURL + "/app/unsub?t=" + c.unsubToken(u, c.clock.Now())
	}
	return m, true, nil
}

// codeMail собирает письмо с кодом: код считается здесь из строки кода. Истёкший или использованный код не шлётся.
func (c *Core) codeMail(ctx context.Context, n MailTask) (MailMessage, bool, error) {
	ec, err := c.store.EmailCode(ctx, n.CodeID)
	if errors.Is(err, ErrNotFound) {
		return MailMessage{}, false, nil
	}
	if err != nil {
		return MailMessage{}, false, err
	}
	if !ec.Live(c.clock.Now()) {
		return MailMessage{}, false, nil
	}
	vars := map[string]string{"code": c.emailCodeFor(ec), "minutes": strconv.Itoa(int(emailCodeTTL.Minutes()))}
	return MailMessage{To: ec.Email, Lang: n.Lang, Key: n.Key, Vars: vars}, true, nil
}
