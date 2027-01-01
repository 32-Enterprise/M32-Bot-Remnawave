package core

import (
	"context"
	"errors"
	"strings"
)

// ContactLink делает ссылку из контакта поддержки: @имя ведёт в Telegram, https-ссылка остаётся как есть.
// Контакт другого вида (почта, телефон) ссылки не даёт.
func ContactLink(contact string) string {
	contact = strings.TrimSpace(contact)
	if name, ok := strings.CutPrefix(contact, "@"); ok {
		if tgName(name) {
			return "https://t.me/" + name
		}
		return ""
	}
	if strings.HasPrefix(contact, "https://") && !strings.ContainsAny(contact, " \t\n<>\"") {
		return contact
	}
	return ""
}

// tgName говорит, что строка похожа на имя в Telegram: 4-32 латинских буквы, цифры и подчёркивания.
func tgName(s string) bool {
	if len(s) < 4 || len(s) > 32 {
		return false
	}
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_') {
			return false
		}
	}
	return true
}

// SupportInChat говорит, что вопросы абонентов уходят в тему «Поддержка» группы: группа привязана и тема включена.
func (c *Core) SupportInChat(ctx context.Context) (bool, error) {
	_, err := c.AdminChat(ctx)
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	return err == nil && c.cfg.Bool("notify.support"), err
}

// SupportLink это куда вести абонента кнопкой «Поддержка» вне бота: на контакт из настроек, пока вопросы
// не уходят в тему поддержки группы. Пусто, если раздел выключен, вопросы идут в группу или у контакта нет ссылки.
func (c *Core) SupportLink(ctx context.Context) (string, error) {
	if !c.Feature(FeatureSupport) {
		return "", nil
	}
	in, err := c.SupportInChat(ctx)
	if err != nil || in {
		return "", err
	}
	return ContactLink(c.cfg.String("support.contact")), nil
}

// supportDeadEnd говорит, что кнопка «Поддержка» ведёт абонента в тупик: раздел включён, вопросы не уходят в тему
// поддержки группы (группы нет или тема выключена), а контакта в настройках нет. Бот тогда отвечает support.none.
func (c *Core) supportDeadEnd(ctx context.Context) (bool, error) {
	if !c.Feature(FeatureSupport) || strings.TrimSpace(c.cfg.String("support.contact")) != "" {
		return false, nil
	}
	in, err := c.SupportInChat(ctx)
	return err == nil && !in, err
}
