package tg

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/textproto"
	"strconv"
)

// multipartBody это готовое тело запроса с файлом: client.once шлёт его как есть, повтор берёт те же байты.
type multipartBody struct {
	data  []byte
	ctype string
}

// PhotoSize это один размер фото в сообщении.
type PhotoSize struct {
	FileID   string `json:"file_id"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	FileSize int    `json:"file_size"`
}

// Photos разбирает размеры фото сообщения. Фото нет или поле не разобралось: пусто.
func (m Message) Photos() []PhotoSize {
	var out []PhotoSize
	if len(m.Photo) > 0 && json.Unmarshal(m.Photo, &out) != nil {
		return nil
	}
	return out
}

// SendPhoto загружает фото файлом в чат без подписи и кнопок. mime задаёт тип части файла.
func (c *Client) SendPhoto(ctx context.Context, chatID int64, data []byte, name, mime string) (Message, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	if err := w.WriteField("chat_id", strconv.FormatInt(chatID, 10)); err != nil {
		return Message{}, err
	}
	if err := w.WriteField("disable_notification", "true"); err != nil {
		return Message{}, err
	}
	h := textproto.MIMEHeader{}
	h.Set("Content-Disposition", `form-data; name="photo"; filename="`+name+`"`)
	h.Set("Content-Type", mime)
	part, err := w.CreatePart(h)
	if err != nil {
		return Message{}, err
	}
	if _, err := part.Write(data); err != nil {
		return Message{}, err
	}
	if err := w.Close(); err != nil {
		return Message{}, err
	}
	var m Message
	err = c.call(ctx, "sendPhoto", multipartBody{data: buf.Bytes(), ctype: w.FormDataContentType()}, &m)
	return m, err
}

// DeleteMessage удаляет сообщение бота.
func (c *Client) DeleteMessage(ctx context.Context, chatID int64, msgID int) error {
	return c.call(ctx, "deleteMessage", map[string]any{"chat_id": chatID, "message_id": msgID}, nil)
}
