package core

import (
	"context"
	"encoding/json"
	"errors"
)

// runMail отправляет письмо из очереди. Адрес и язык берутся из базы сейчас, не из задачи. Нет почты у абонента
// или отписка от неслужебных писем к этому моменту: письмо не нужно, задача выполнена. Выключенная почта тоже
// не повод повторять: ErrMailOff закрывает задачу.
func (c *Core) runMail(ctx context.Context, payload []byte) error {
	var n MailTask
	if err := json.Unmarshal(payload, &n); err != nil {
		return err
	}
	u, err := c.store.User(ctx, n.UserID)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if !mailWanted(u, n.Key) {
		return nil
	}
	err = c.mailer.Send(ctx, MailMessage{To: u.Email, Lang: u.Lang, Key: n.Key, Vars: n.Vars})
	if errors.Is(err, ErrMailOff) {
		return nil
	}
	return err
}
