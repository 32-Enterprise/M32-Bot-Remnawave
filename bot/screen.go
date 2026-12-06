package bot

import (
	"context"
	"errors"

	"github.com/32-Enterprise/worker/tg"
)

// Screen это один экран бота: блоки Rich-сообщения и кнопки рядами. Экран собирает функция без побочных действий,
// а показывает его show. Так экран легко сравнить с эталоном в тесте. Text это текст в HTML-разметке текстов:
// если блоков нет, он становится абзацами.
type Screen struct {
	Text   string
	Blocks []tg.RichBlock
	Rows   [][]Button
	// Photo это ключ экрана для фото владельца (core.ScreenKeys). Пусто: общий баннер, если он задан.
	Photo string
}

// Button это кнопка экрана. Заполнено ровно одно из Data, URL, Copy, WebApp.
type Button struct {
	Text   string
	Data   string // нажатие возвращается боту
	URL    string // ссылка
	Copy   string // текст в буфер обмена
	WebApp string // адрес Mini App
	// Emoji это id Premium-эмодзи для значка кнопки, его ставит оформление владельца. Пусто: кнопка без значка.
	Emoji string
	// Key это ключ текста кнопки: по нему накладывается оформление владельца (bot.buttons). Пусто: кнопка не настраивается.
	Key string
	// Style это цвет кнопки по смыслу: primary, success, danger. Пусто: цвет клиента.
	Style string
}

// prepend ставит текст в HTML-разметке текстов над экраном: подсказка «кнопка устарела» над меню.
func (s *Screen) prepend(text string) {
	if len(s.Blocks) == 0 {
		s.Text = text + "\n\n" + s.Text
		return
	}
	s.Blocks = append(tg.HTMLParagraphs(text), s.Blocks...)
}

// withPhoto ставит фото первым блоком. Пустой id: экран без фото.
func (s Screen) withPhoto(fileID string) Screen {
	if fileID != "" {
		s.Blocks = append([]tg.RichBlock{tg.NewPhoto(fileID)}, s.rich().Blocks...)
	}
	return s
}

// rich собирает Rich-сообщение экрана. Пустой экран получает пустой абзац: Telegram не шлёт сообщение без блоков.
func (s Screen) rich() tg.InputRichMessage {
	blocks := s.Blocks
	if len(blocks) == 0 {
		blocks = textBlocks(s.Text)
	}
	if len(blocks) == 0 {
		blocks = []tg.RichBlock{tg.Paragraph(" ")}
	}
	return tg.InputRichMessage{Blocks: blocks}
}

func (s Screen) markup() *tg.InlineKeyboardMarkup {
	if len(s.Rows) == 0 {
		return nil
	}
	kb := &tg.InlineKeyboardMarkup{InlineKeyboard: make([][]tg.InlineKeyboardButton, 0, len(s.Rows))}
	for _, row := range s.Rows {
		out := make([]tg.InlineKeyboardButton, 0, len(row))
		for _, b := range row {
			if b.Text == "" {
				continue // спрятанная кнопка: раздел выключен или владелец скрыл
			}
			btn := tg.InlineKeyboardButton{Text: b.Text, CallbackData: b.Data, URL: b.URL, IconCustomEmojiID: b.Emoji, Style: b.Style}
			if b.Copy != "" {
				btn.CopyText = &tg.CopyTextButton{Text: b.Copy}
			}
			if b.WebApp != "" {
				btn.WebApp = &tg.WebAppInfo{URL: b.WebApp}
			}
			out = append(out, btn)
		}
		if len(out) > 0 {
			kb.InlineKeyboard = append(kb.InlineKeyboard, out)
		}
	}
	if len(kb.InlineKeyboard) == 0 {
		return nil
	}
	return kb
}

// show показывает экран. Нажатие кнопки правит сообщение, в котором она была. Если править нельзя
// (сообщение удалено или старше 48 часов) или экран открыт командой, бот шлёт новое сообщение
// и запоминает его как сообщение-экран абонента. Фото экрана или общий баннер встаёт первым блоком.
func (b *Bot) show(ctx context.Context, r *req, s Screen) error {
	s = b.dress(r, s)
	if r.capture != nil {
		*r.capture = s
		return nil
	}
	return b.withPhoto(ctx, s.Photo, func(photo string) error { return b.showOnce(ctx, r, s.withPhoto(photo)) })
}

func (b *Bot) showOnce(ctx context.Context, r *req, s Screen) error {
	if r.msgID != 0 {
		msg := s.rich()
		err := b.api.EditMessageText(ctx, tg.EditParams{ChatID: r.chatID, MessageID: r.msgID, Rich: &msg, Markup: s.markup()})
		var te *tg.Error
		switch {
		case err == nil, errors.As(err, &te) && te.IsNotModified():
			return nil
		case !errors.As(err, &te) || !te.IsNotFound():
			return err
		}
	}
	m, err := b.sendDressed(ctx, r.chatID, s)
	if err != nil {
		return err
	}
	r.msgID = m.MessageID
	if r.user.ID != 0 {
		return b.core.SetScreen(ctx, r.user.ID, int64(m.MessageID))
	}
	return nil
}

// send шлёт экран абоненту новым Rich-сообщением в оформлении владельца.
func (b *Bot) send(ctx context.Context, chatID int64, s Screen) (tg.Message, error) {
	return b.sendDressed(ctx, chatID, b.dress(nil, s))
}

func (b *Bot) sendDressed(ctx context.Context, chatID int64, s Screen) (tg.Message, error) {
	return b.api.SendRichMessage(ctx, tg.RichParams{ChatID: chatID, Rich: s.rich(), Markup: s.markup()})
}

// say шлёт абоненту отдельное короткое сообщение, не трогая экран.
func (b *Bot) say(ctx context.Context, chatID int64, text string) error {
	_, err := b.send(ctx, chatID, Screen{Text: text})
	return err
}
