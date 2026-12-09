package bot

import (
	"context"

	"github.com/32-Enterprise/worker/tg"
)

// API это методы Telegram, которые зовёт бот. Реализует *tg.Client, в тестах стоит фейк, который записывает вызовы.
type API interface {
	SendMessage(ctx context.Context, p tg.SendParams) (tg.Message, error)
	SendRichMessage(ctx context.Context, p tg.RichParams) (tg.Message, error)
	EditMessageText(ctx context.Context, p tg.EditParams) error
	EditMessageReplyMarkup(ctx context.Context, chatID int64, messageID int, markup *tg.InlineKeyboardMarkup) error
	AnswerCallbackQuery(ctx context.Context, id, text string, showAlert bool) error
	CopyMessage(ctx context.Context, toChat int64, thread int, fromChat int64, msgID, replyTo int) (int, error)
	SendInvoice(ctx context.Context, p tg.InvoiceParams) (tg.Message, error)
	CreateInvoiceLink(ctx context.Context, p tg.InvoiceParams) (string, error)
	AnswerPreCheckoutQuery(ctx context.Context, id string, ok bool, errMsg string) error
	SetMyCommands(ctx context.Context, cmds []tg.BotCommand, lang string) error
	DeleteMyCommands(ctx context.Context, lang string) error
	SetChatMenuButton(ctx context.Context, chatID int64, text, webAppURL string) error
	CreateForumTopic(ctx context.Context, chat int64, name string) (int, error)
	GetChatMember(ctx context.Context, chat string, user int64) (string, error)
	GetChatMemberFull(ctx context.Context, chat, user int64) (tg.ChatMember, error)
	GetChat(ctx context.Context, chat int64) (tg.Chat, error)
	GetMe(ctx context.Context) (tg.User, error)
	LeaveChat(ctx context.Context, chat int64) error
	SendPhoto(ctx context.Context, chatID int64, data []byte, name, mime string) (tg.Message, error)
	DeleteMessage(ctx context.Context, chatID int64, msgID int) error
}

var _ API = (*tg.Client)(nil)
