package bot

import (
	"context"
	"errors"
	"strings"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/tg"
)

var _ core.BroadcastSender = (*Bot)(nil)

// Сбой связи во время рассылки: через сколько секунд повторить и сколько раз подряд ждать одного абонента, если
// Telegram отвечает 5xx. Обычно это сбой у всех, но бывает и у одного чата: рассылка из-за него не встанет.
const (
	outagePause  = 30
	serverFaults = 10
)

// Send отправляет одно сообщение рассылки (sendText). Сбой связи с Telegram не вина абонента: он даёт
// *core.RetryAfter, рассылка подождёт и повторит ему же.
func (b *Bot) Send(ctx context.Context, tgID int64, text, buttonText, buttonURL string) error {
	err := b.sendText(ctx, tgID, text, buttonText, buttonURL)
	wait := &core.RetryAfter{Seconds: outagePause}
	var te *tg.Error
	switch {
	case errors.Is(err, tg.ErrNoConn), errors.As(err, &te) && te.IsBadToken():
	case te != nil && te.Code >= 500:
		wait.Tries = serverFaults
	default:
		return err
	}
	b.log.Warn("рассылка ждёт Telegram", "err", err)
	return wait
}

// sendText отправляет в личку Rich-сообщение: текст в разметке Telegram HTML (ядро проверило её при сохранении)
// и по желанию одна кнопка-ссылка. Заблокировавший бота даёт core.ErrRecipientGone, ответ 429 даёт *core.RetryAfter.
func (b *Bot) sendText(ctx context.Context, tgID int64, text, buttonText, buttonURL string) error {
	s := Screen{Text: text}
	if buttonText != "" && buttonURL != "" {
		s.Rows = [][]Button{{{Text: buttonText, URL: buttonURL}}}
	}
	_, err := b.send(ctx, tgID, s)
	var te *tg.Error
	switch {
	case !errors.As(err, &te):
		return err
	case te.IsBlocked():
		return core.ErrRecipientGone
	case te.Code == 400 && markupRejected(te.Description):
		return core.ErrMarkupRejected
	case te.Code == 429:
		return &core.RetryAfter{Seconds: te.RetryAfter}
	}
	return err
}

// markupRejected узнаёт ответ Telegram об ошибке разбора разметки.
func markupRejected(desc string) bool {
	d := strings.ToLower(desc)
	return strings.Contains(d, "can't parse entities") || strings.Contains(d, "can't find end of")
}
