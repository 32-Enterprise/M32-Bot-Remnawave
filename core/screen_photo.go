package core

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"slices"
	"time"
)

// Пределы фото экрана, как у sendPhoto в Telegram: до 5 МБ, сумма сторон до 10000, стороны не больше чем в 20 раз.
const (
	maxPhotoBytes = 5 << 20
	maxPhotoSides = 10000
	maxPhotoRatio = 20
)

// ScreenPhotoMaxBytes это самое большое фото экрана: админка проверяет файл до загрузки.
const ScreenPhotoMaxBytes = maxPhotoBytes

// ScreenDefault это общий баннер: его показывает экран без своего фото.
const ScreenDefault = "default"

// screenKeys это экраны бота, которым можно задать фото.
var screenKeys = []string{ScreenDefault, "menu", "sub", "buy", "period", "pay", "balance", "topup", "ref", "gifts",
	"devices", "connect", "help", "lang", "legal", "maintenance", "page", "app"}

// ScreenKeys отдаёт экраны, которым можно задать фото, общий баннер первым.
func ScreenKeys() []string { return slices.Clone(screenKeys) }

// PhotoUploader загружает фото в Telegram и отдаёт его file_id. Реализует бот: отправка владельцу и удаление
// сообщения. Отказ Telegram приходит ошибкой ядра с причиной.
type PhotoUploader interface {
	UploadPhoto(ctx context.Context, data []byte, mime string) (string, error)
}

// PhotoRejected это отказ Telegram в фото с его причиной для админа. Пустая причина: Telegram не вернул фото.
func PhotoRejected(reason string) error {
	if reason == "" {
		return WithDetail(ErrInvalid, "Telegram не вернул фото")
	}
	return WithDetail(ErrInvalid, "Telegram не принял фото: "+reason)
}

// ScreenPhotos отдаёт заданные фото без самих файлов: для раздела «Оформление».
func (c *Core) ScreenPhotos(ctx context.Context, actor Actor) ([]ScreenPhoto, error) {
	if _, err := c.readAs(ctx, actor, PermOwner, "design.view"); err != nil {
		return nil, err
	}
	return c.store.ScreenPhotos(ctx)
}

// ScreenPhotoFile отдаёт фото экрана с файлом: превью в «Оформлении». Нет фото: ErrNotFound.
func (c *Core) ScreenPhotoFile(ctx context.Context, actor Actor, screen string) (ScreenPhoto, error) {
	if _, err := c.readAs(ctx, actor, PermOwner, "design.view"); err != nil {
		return ScreenPhoto{}, err
	}
	return c.store.ScreenPhoto(ctx, screen)
}

// ScreenPhotoFor отдаёт фото, которое показывает экран: своё, иначе общий баннер, иначе ErrNotFound. Без файла.
func (c *Core) ScreenPhotoFor(ctx context.Context, screen string) (ScreenPhoto, error) {
	list, err := c.store.ScreenPhotos(ctx)
	if err != nil {
		return ScreenPhoto{}, err
	}
	var banner *ScreenPhoto
	for i, p := range list {
		if p.Screen == screen {
			return p, nil
		}
		if p.Screen == ScreenDefault {
			banner = &list[i]
		}
	}
	if banner == nil {
		return ScreenPhoto{}, ErrNotFound
	}
	return *banner, nil
}

// SetScreenPhoto задаёт фото экрана. Только владелец. Файл JPEG или PNG по содержимому; сначала он уходит
// в Telegram за file_id, и только при успехе фото и запись журнала сохраняются, прежнее фото заменяется.
func (c *Core) SetScreenPhoto(ctx context.Context, actor Actor, screen string, data []byte) error {
	if _, err := c.readAs(ctx, actor, PermOwner, "design.photo_set"); err != nil {
		return err
	}
	if !slices.Contains(screenKeys, screen) {
		return WithDetail(ErrInvalid, "нет такого экрана")
	}
	mime, err := checkPhoto(data)
	if err != nil {
		return err
	}
	fileID, err := c.uploadPhoto(ctx, data, mime)
	if err != nil {
		return err
	}
	return c.ownerAction(ctx, actor, "design.photo_set", func(tx Tx, now time.Time, res *ownerResult) error {
		res.Target, res.Details = "screen:"+screen, map[string]string{"bytes": itoa(int64(len(data))), "mime": mime}
		return tx.SaveScreenPhoto(ScreenPhoto{Screen: screen, Data: data, Mime: mime, FileID: fileID, UpdatedAt: now})
	})
}

// ResetScreenPhoto убирает фото экрана: экран покажет общий баннер или пойдёт без фото. Только владелец.
func (c *Core) ResetScreenPhoto(ctx context.Context, actor Actor, screen string) error {
	return c.ownerAction(ctx, actor, "design.photo_reset", func(tx Tx, _ time.Time, res *ownerResult) error {
		if !slices.Contains(screenKeys, screen) {
			return WithDetail(ErrInvalid, "нет такого экрана")
		}
		res.Target = "screen:" + screen
		return tx.DeleteScreenPhoto(screen)
	})
}

// RefreshScreenPhoto загружает фото экрана заново, когда Telegram не принял его file_id (сменили токен бота),
// и сохраняет новый id. Зовёт бот при показе экрана.
func (c *Core) RefreshScreenPhoto(ctx context.Context, screen, old string) (string, error) {
	c.photoMu.Lock()
	defer c.photoMu.Unlock()
	p, err := c.store.ScreenPhoto(ctx, screen)
	if err != nil {
		return "", err
	}
	if p.FileID != old {
		return p.FileID, nil // фото уже заменили или загрузили заново
	}
	fileID, err := c.uploadPhoto(ctx, p.Data, p.Mime)
	if err != nil {
		return "", err
	}
	return fileID, c.tx(ctx, func(tx Tx) error { return tx.SetScreenPhotoFileID(screen, old, fileID) })
}

// uploadPhoto зовёт загрузку вне транзакции. Ошибка ядра с причиной идёт админу как есть, прочая (сеть) только
// в журнал процесса: в её тексте может быть адрес запроса.
func (c *Core) uploadPhoto(ctx context.Context, data []byte, mime string) (string, error) {
	if c.photos == nil {
		return "", WithDetail(ErrInvalid, "бот не подключён, фото загрузить некуда")
	}
	id, err := c.photos.UploadPhoto(ctx, data, mime)
	var ce *Error
	switch {
	case err == nil && id != "":
		return id, nil
	case errors.As(err, &ce):
		return "", err
	case err != nil:
		c.log.Warn("фото экрана не загружено в Telegram", "err", err)
	}
	return "", WithDetail(ErrInvalid, "Telegram не ответил, попробуйте ещё раз")
}

// checkPhoto узнаёт JPEG или PNG по содержимому и проверяет пределы Telegram. Имя и тип файла от браузера
// не в счёт: ZIP с именем photo.png не пройдёт.
func checkPhoto(data []byte) (string, error) {
	if len(data) > maxPhotoBytes {
		return "", ErrTooLong
	}
	var cfg image.Config
	var err error
	mime := ""
	switch {
	case bytes.HasPrefix(data, []byte("\xff\xd8\xff")):
		mime = "image/jpeg"
		cfg, err = jpeg.DecodeConfig(bytes.NewReader(data))
	case bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")):
		mime = "image/png"
		cfg, err = png.DecodeConfig(bytes.NewReader(data))
	default:
		return "", WithDetail(ErrInvalid, "нужен JPEG или PNG")
	}
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return "", WithDetail(ErrInvalid, "файл картинки повреждён")
	}
	if cfg.Width+cfg.Height > maxPhotoSides || max(cfg.Width, cfg.Height) > maxPhotoRatio*min(cfg.Width, cfg.Height) {
		return "", WithDetail(ErrInvalid, "сумма сторон до 10000 точек, одна сторона не длиннее другой в 20 раз")
	}
	if !decodes(mime, data) {
		return "", WithDetail(ErrInvalid, "файл картинки повреждён")
	}
	return mime, nil
}

// decodes разбирает картинку целиком: обрезанный файл с целым заголовком Telegram не примет.
func decodes(mime string, data []byte) bool {
	var err error
	if mime == "image/png" {
		_, err = png.Decode(bytes.NewReader(data))
	} else {
		_, err = jpeg.Decode(bytes.NewReader(data))
	}
	return err == nil
}
