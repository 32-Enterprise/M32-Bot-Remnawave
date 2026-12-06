package bot

import (
	"context"
	"errors"

	"github.com/32-Enterprise/worker/core"
	"github.com/32-Enterprise/worker/tg"
)

// UploadPhoto загружает фото экрана в Telegram: шлёт его владельцу без звука, берёт file_id самого крупного
// размера и удаляет сообщение. Это реализация core.PhotoUploader. Отказ Telegram уходит админу с причиной.
func (b *Bot) UploadPhoto(ctx context.Context, data []byte, mime string) (string, error) {
	name := "photo.jpg"
	if mime == "image/png" {
		name = "photo.png"
	}
	m, err := b.api.SendPhoto(ctx, b.owner, data, name, mime)
	var te *tg.Error
	if errors.As(err, &te) {
		return "", core.PhotoRejected(te.Description)
	}
	if err != nil {
		return "", err
	}
	if err := b.api.DeleteMessage(ctx, b.owner, m.MessageID); err != nil {
		b.log.Warn("сообщение с загруженным фото не удалено", "err", err)
	}
	ps := m.Photos()
	if len(ps) == 0 {
		return "", core.PhotoRejected("")
	}
	return ps[len(ps)-1].FileID, nil
}

// withPhoto показывает экран с его фото. Telegram не знает file_id (сменили токен бота): фото загружается заново
// из базы и экран показывается ещё раз; не вышло, экран идёт без фото, абонент не остаётся без ответа.
func (b *Bot) withPhoto(ctx context.Context, screen string, show func(fileID string) error) error {
	p, err := b.core.ScreenPhotoFor(ctx, screen)
	if err != nil {
		if !errors.Is(err, core.ErrNotFound) {
			b.log.Warn("фото экрана не прочитано", "screen", screen, "err", err)
		}
		return show("")
	}
	err = show(p.FileID)
	var te *tg.Error
	if !errors.As(err, &te) || !te.IsBadFile() {
		return err
	}
	fresh, rerr := b.core.RefreshScreenPhoto(ctx, p.Screen, p.FileID)
	if rerr != nil {
		b.log.Warn("фото экрана не загружено заново", "screen", p.Screen, "err", rerr)
		return show("")
	}
	return show(fresh)
}
