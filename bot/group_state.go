package bot

import (
	"context"
	"errors"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/tg"
)

// GroupInfo отвечает ядру о группе уведомлений: название и темы по getChat, права бота по getChatMember.
// Это реализация core.GroupTelegram.
func (b *Bot) GroupInfo(ctx context.Context, chatID int64) (core.GroupInfo, error) {
	ch, err := b.api.GetChat(ctx, chatID)
	if err != nil {
		return core.GroupInfo{}, err
	}
	// Свой номер бот спрашивает каждый раз: токен меняется без перезапуска, а с ним и бот.
	me, err := b.api.GetMe(ctx)
	if err != nil {
		return core.GroupInfo{}, err
	}
	m, err := b.api.GetChatMemberFull(ctx, chatID, me.ID)
	if err != nil {
		return core.GroupInfo{}, err
	}
	all := m.Status == "creator" // создателю Telegram прав не перечисляет: ему можно всё
	return core.GroupInfo{Title: ch.Title, Forum: ch.IsForum, Rights: core.ChatRights{Status: m.Status,
		ManageTopics: all || m.CanManageTopics, DeleteMessages: all || m.CanDeleteMessages, PinMessages: all || m.CanPinMessages}}, nil
}

// ProbeTopic шлёт в тему пробное сообщение. Темы нет: core.ErrTopicGone.
func (b *Bot) ProbeTopic(ctx context.Context, chatID, thread int64, topic string) error {
	r := b.sysReq()
	text := b.t(r, "chat.probe", map[string]string{"topic": b.t(r, "topic."+topic, nil)})
	_, err := b.api.SendMessage(ctx, tg.SendParams{ChatID: chatID, ThreadID: int(thread), Text: text, ParseMode: "HTML", DisablePreview: true})
	var te *tg.Error
	if errors.As(err, &te) && te.IsNotFound() {
		return core.ErrTopicGone
	}
	return err
}

// CreateTopic создаёт тему ядра в группе с названием из текстов. Номер запоминает ядро.
func (b *Bot) CreateTopic(ctx context.Context, chatID int64, topic string) (int64, error) {
	topicMu.Lock()
	defer topicMu.Unlock()
	id, err := b.api.CreateForumTopic(ctx, chatID, b.t(b.sysReq(), "topic."+topic, nil))
	return int64(id), err
}
