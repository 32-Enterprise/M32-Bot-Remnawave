package core

import (
	"context"
	"crypto/subtle"
	"errors"
	"time"
)

// AdminChat это группа уведомлений админам с темами.
type AdminChat struct {
	ChatID   int64
	CodeHash []byte
	Topics   map[string]int64 // тема ядра (payments, new, errors, security) в номер темы Telegram
	BoundAt  time.Time
}

// NewChatCode выдаёт владельцу одноразовый код привязки группы. Новый код отменяет старый.
func (c *Core) NewChatCode(ctx context.Context, actor Actor) (string, error) {
	code := randomToken()[:16]
	err := c.asAdmin(ctx, actor, PermOwner, "chat.code", func(tx Tx, _ Admin, _ time.Time) (string, map[string]string, error) {
		ch, err := tx.AdminChat()
		if err != nil && !errors.Is(err, ErrNotFound) {
			return "", nil, err
		}
		ch.CodeHash = sha(code)
		return "", nil, tx.SaveAdminChat(ch)
	})
	if err != nil {
		return "", err
	}
	return code, nil
}

// BindChat привязывает группу по коду. Привязать может только владелец, код одноразовый.
// Без привязки бот в группу ничего не шлёт.
func (c *Core) BindChat(ctx context.Context, actor Actor, chatID int64, code string) error {
	// Код пишут в группе, куда может зайти кто угодно: чужая попытка тихая, без журнала и тревоги.
	if !c.isOwner(actor.tg) {
		return ErrForbidden
	}
	return c.asAdmin(ctx, actor, PermOwner, "chat.bind", func(tx Tx, _ Admin, now time.Time) (string, map[string]string, error) {
		ch, err := tx.AdminChat()
		if err != nil || len(ch.CodeHash) == 0 || subtle.ConstantTimeCompare(sha(code), ch.CodeHash) != 1 {
			return "", nil, ErrForbidden
		}
		ch.ChatID, ch.CodeHash, ch.BoundAt, ch.Topics = chatID, nil, now, nil
		if err := tx.SaveAdminChat(ch); err != nil {
			return "", nil, err
		}
		return itoa(chatID), nil, c.alert(tx, "admin.chat_bound", map[string]string{"chat": itoa(chatID)}, now)
	})
}

// AdminChat отдаёт привязанную группу. Нет привязки: ErrNotFound.
func (c *Core) AdminChat(ctx context.Context) (AdminChat, error) {
	var ch AdminChat
	err := c.store.Tx(ctx, func(tx Tx) error {
		var err error
		ch, err = tx.AdminChat()
		if err == nil && ch.ChatID == 0 {
			err = ErrNotFound
		}
		return err
	})
	return ch, err
}

// SetChatTopics запоминает номера тем, которые бот создал в группе.
func (c *Core) SetChatTopics(ctx context.Context, topics map[string]int64) error {
	return c.tx(ctx, func(tx Tx) error {
		ch, err := tx.AdminChat()
		if err != nil {
			return err
		}
		ch.Topics = topics
		return tx.SaveAdminChat(ch)
	})
}
