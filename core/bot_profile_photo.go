package core

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"time"
)

// SetBotPhoto ставит аватар бота. Только владелец. Файл JPEG или PNG по содержимому в пределах фото экранов;
// Telegram берёт аватар только в JPEG, поэтому PNG пересобирается в JPEG на белом фоне. Смена пишется в журнал
// после ответа Telegram.
func (c *Core) SetBotPhoto(ctx context.Context, actor Actor, data []byte) error {
	if _, err := c.readAs(ctx, actor, PermOwner, "bot.photo_set"); err != nil {
		return err
	}
	if c.profile == nil {
		return WithDetail(ErrInvalid, "бот не подключён к Telegram")
	}
	mime, err := checkPhoto(data)
	if err != nil {
		return err
	}
	if mime == "image/png" {
		if data, err = pngToJPEG(data); err != nil {
			return WithDetail(ErrInvalid, "файл картинки повреждён")
		}
	}
	if err := c.profile.SetProfilePhoto(ctx, data); err != nil {
		return c.telegramErr("аватар бота не поставлен", err)
	}
	return c.ownerAction(ctx, actor, "bot.photo_set", func(_ Tx, _ time.Time, res *ownerResult) error {
		res.Target, res.Details = "bot.photo", map[string]string{"bytes": itoa(int64(len(data))), "mime": mime}
		return nil
	})
}

// RemoveBotPhoto убирает аватар бота. Только владелец.
func (c *Core) RemoveBotPhoto(ctx context.Context, actor Actor) error {
	if _, err := c.readAs(ctx, actor, PermOwner, "bot.photo_remove"); err != nil {
		return err
	}
	if c.profile == nil {
		return WithDetail(ErrInvalid, "бот не подключён к Telegram")
	}
	if err := c.profile.RemoveProfilePhoto(ctx); err != nil {
		return c.telegramErr("аватар бота не убран", err)
	}
	return c.ownerAction(ctx, actor, "bot.photo_remove", func(_ Tx, _ time.Time, res *ownerResult) error {
		res.Target = "bot.photo"
		return nil
	})
}

// pngToJPEG пересобирает PNG в JPEG: прозрачное становится белым.
func pngToJPEG(data []byte) ([]byte, error) {
	src, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	dst := image.NewRGBA(src.Bounds())
	draw.Draw(dst, dst.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.Draw(dst, dst.Bounds(), src, src.Bounds().Min, draw.Over)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 90}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
