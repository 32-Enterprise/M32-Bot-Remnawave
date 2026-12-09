package tg

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/textproto"
)

// Профиль бота (core.telegram.org/bots/api#setmyname и рядом): имя, описание в пустом чате и короткое описание
// в профиле и превью ссылки задаются по языку, пустой lang: для всех, у кого нет своего. Пустое значение снимает
// своё значение языка. Отказ Telegram, и 429 тоже, возвращается сразу: у setMyName частота считается часами.

// GetMyName отдаёт имя бота для языка.
func (c *Client) GetMyName(ctx context.Context, lang string) (string, error) {
	var res struct {
		Name string `json:"name"`
	}
	err := c.callNoRetry(ctx, "getMyName", langReq(lang), &res)
	return res.Name, err
}

// SetMyName ставит имя бота для языка, 0-64 знака.
func (c *Client) SetMyName(ctx context.Context, name, lang string) error {
	return c.callNoRetry(ctx, "setMyName", withLang(map[string]any{"name": name}, lang), nil)
}

// GetMyDescription отдаёт описание бота для языка: его видно в пустом чате с ботом.
func (c *Client) GetMyDescription(ctx context.Context, lang string) (string, error) {
	var res struct {
		Description string `json:"description"`
	}
	err := c.callNoRetry(ctx, "getMyDescription", langReq(lang), &res)
	return res.Description, err
}

// SetMyDescription ставит описание бота для языка, 0-512 знаков.
func (c *Client) SetMyDescription(ctx context.Context, text, lang string) error {
	return c.callNoRetry(ctx, "setMyDescription", withLang(map[string]any{"description": text}, lang), nil)
}

// GetMyShortDescription отдаёт короткое описание бота для языка: его видно в профиле и в превью ссылки на бота.
func (c *Client) GetMyShortDescription(ctx context.Context, lang string) (string, error) {
	var res struct {
		ShortDescription string `json:"short_description"`
	}
	err := c.callNoRetry(ctx, "getMyShortDescription", langReq(lang), &res)
	return res.ShortDescription, err
}

// SetMyShortDescription ставит короткое описание бота для языка, 0-120 знаков.
func (c *Client) SetMyShortDescription(ctx context.Context, text, lang string) error {
	return c.callNoRetry(ctx, "setMyShortDescription", withLang(map[string]any{"short_description": text}, lang), nil)
}

// SetMyProfilePhoto ставит аватар бота: JPEG новым файлом (InputProfilePhotoStatic), file_id Telegram не принимает.
func (c *Client) SetMyProfilePhoto(ctx context.Context, jpeg []byte) error {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	if err := w.WriteField("photo", `{"type":"static","photo":"attach://avatar"}`); err != nil {
		return err
	}
	h := textproto.MIMEHeader{}
	h.Set("Content-Disposition", `form-data; name="avatar"; filename="avatar.jpg"`)
	h.Set("Content-Type", "image/jpeg")
	part, err := w.CreatePart(h)
	if err != nil {
		return err
	}
	if _, err := part.Write(jpeg); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.callNoRetry(ctx, "setMyProfilePhoto", multipartBody{data: buf.Bytes(), ctype: w.FormDataContentType()}, nil)
}

// RemoveMyProfilePhoto убирает аватар бота.
func (c *Client) RemoveMyProfilePhoto(ctx context.Context) error {
	return c.callNoRetry(ctx, "removeMyProfilePhoto", nil, nil)
}

// langReq это тело запроса get*: только язык, пустой не передаётся.
func langReq(lang string) map[string]any { return withLang(map[string]any{}, lang) }

func withLang(req map[string]any, lang string) map[string]any {
	if lang != "" {
		req["language_code"] = lang
	}
	return req
}
