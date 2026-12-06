package tg

import "context"

// RichText это Rich-текст: строка, список RichText или оформленный кусок (Styled, Link, DateTime, CustomEmoji).
type RichText any

// Styled это текст с одним видом оформления: bold, italic, underline, strikethrough, spoiler, code.
type Styled struct {
	Type string   `json:"type"`
	Text RichText `json:"text"`
}

// Bold, Italic, Underline, Strike, Spoiler, Code оформляют кусок текста.
func Bold(t RichText) Styled      { return Styled{"bold", t} }
func Italic(t RichText) Styled    { return Styled{"italic", t} }
func Underline(t RichText) Styled { return Styled{"underline", t} }
func Strike(t RichText) Styled    { return Styled{"strikethrough", t} }
func Spoiler(t RichText) Styled   { return Styled{"spoiler", t} }
func Code(t RichText) Styled      { return Styled{"code", t} }

// Link это текст со ссылкой.
type Link struct {
	Type string   `json:"type"`
	Text RichText `json:"text"`
	URL  string   `json:"url"`
}

// NewLink делает ссылку.
func NewLink(t RichText, url string) Link { return Link{"url", t, url} }

// DateTime это дата, которую Telegram показывает в часовом поясе читающего. Format по правилам Telegram
// для date-time, пусто: вид по умолчанию.
type DateTime struct {
	Type     string   `json:"type"`
	Text     RichText `json:"text"`
	UnixTime int64    `json:"unix_time"`
	Format   string   `json:"date_time_format,omitempty"`
}

// NewDateTime делает дату. Text это запасной вид для клиентов, которые не умеют дату.
func NewDateTime(t RichText, unix int64, format string) DateTime {
	return DateTime{"date_time", t, unix, format}
}

// CustomEmoji это Premium-эмодзи в тексте, Alt виден там, где он не показывается.
type CustomEmoji struct {
	Type string `json:"type"`
	ID   string `json:"custom_emoji_id"`
	Alt  string `json:"alternative_text,omitempty"`
}

// NewCustomEmoji делает Premium-эмодзи.
func NewCustomEmoji(id, alt string) CustomEmoji { return CustomEmoji{"custom_emoji", id, alt} }

// RichBlock это блок Rich-сообщения: Paragraph, Heading, Footer, Divider, Quote, Table, Details, PhotoBlock.
type RichBlock any

// TextBlock это блок из одного текста: paragraph, footer.
type TextBlock struct {
	Type string   `json:"type"`
	Text RichText `json:"text"`
}

// Paragraph это абзац.
func Paragraph(t RichText) TextBlock { return TextBlock{"paragraph", t} }

// Footer это мелкая подпись внизу.
func Footer(t RichText) TextBlock { return TextBlock{"footer", t} }

// Heading это заголовок, Size от 1 (крупный) до 6.
type Heading struct {
	Type string   `json:"type"`
	Text RichText `json:"text"`
	Size int      `json:"size"`
}

// NewHeading делает заголовок.
func NewHeading(t RichText, size int) Heading { return Heading{"heading", t, size} }

// Divider это черта между блоками.
type Divider struct {
	Type string `json:"type"`
}

// NewDivider делает черту.
func NewDivider() Divider { return Divider{"divider"} }

// Quote это цитата из блоков.
type Quote struct {
	Type   string      `json:"type"`
	Blocks []RichBlock `json:"blocks"`
}

// NewQuote делает цитату.
func NewQuote(b ...RichBlock) Quote { return Quote{"blockquote", b} }

// Details это раскрывающийся блок: Summary виден всегда, Blocks по нажатию.
type Details struct {
	Type    string      `json:"type"`
	Summary RichText    `json:"summary"`
	Blocks  []RichBlock `json:"blocks"`
	IsOpen  bool        `json:"is_open,omitempty"`
}

// NewDetails делает раскрывающийся блок.
func NewDetails(summary RichText, b ...RichBlock) Details {
	return Details{"details", summary, b, false}
}

// Table это таблица.
type Table struct {
	Type     string        `json:"type"`
	Cells    [][]TableCell `json:"cells"`
	Bordered bool          `json:"is_bordered,omitempty"`
	Striped  bool          `json:"is_striped,omitempty"`
	Compact  bool          `json:"is_compact,omitempty"`
	Caption  RichText      `json:"caption,omitempty"`
}

// NewTable делает таблицу.
func NewTable(cells [][]TableCell) Table { return Table{Type: "table", Cells: cells} }

// TableCell это ячейка. Align и Valign Telegram требует всегда.
type TableCell struct {
	Text     RichText `json:"text,omitempty"`
	IsHeader bool     `json:"is_header,omitempty"`
	Align    string   `json:"align"`
	Valign   string   `json:"valign"`
}

// Cell делает ячейку с выравниванием влево и посередине по высоте.
func Cell(t RichText) TableCell { return TableCell{Text: t, Align: "left", Valign: "middle"} }

// InputMediaPhoto это фото: file_id или attach://имя при загрузке файлом.
type InputMediaPhoto struct {
	Type  string `json:"type"`
	Media string `json:"media"`
}

// PhotoBlock это фото в Rich-сообщении.
type PhotoBlock struct {
	Type  string          `json:"type"`
	Photo InputMediaPhoto `json:"photo"`
}

// NewPhoto делает блок фото по file_id или attach://имя.
func NewPhoto(media string) PhotoBlock {
	return PhotoBlock{"photo", InputMediaPhoto{"photo", media}}
}

// InputRichMessage это Rich-сообщение из блоков.
type InputRichMessage struct {
	Blocks []RichBlock `json:"blocks"`
}

// RichParams это параметры sendRichMessage.
type RichParams struct {
	ChatID int64
	Rich   InputRichMessage
	Markup *InlineKeyboardMarkup
}

type sendRichReq struct {
	ChatID int64                 `json:"chat_id"`
	Rich   InputRichMessage      `json:"rich_message"`
	Markup *InlineKeyboardMarkup `json:"reply_markup,omitempty"`
}

// SendRichMessage отправляет Rich-сообщение.
func (c *Client) SendRichMessage(ctx context.Context, p RichParams) (Message, error) {
	var m Message
	err := c.call(ctx, "sendRichMessage", sendRichReq(p), &m)
	return m, err
}
