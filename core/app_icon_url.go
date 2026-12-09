package core

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"
)

// appIconPath это адрес иконки кабинета, её отдаёт сервер (api.Manifest).
const appIconPath = "/app/icon.png"

// IconVersion это версия своей иконки для адреса и ETag: время загрузки и размер.
func IconVersion(data []byte, at time.Time) string {
	return strconv.FormatInt(at.Unix(), 36) + "-" + strconv.Itoa(len(data))
}

// DefaultIconVersion это версия иконки по умолчанию: её рисуют акцент и фон светлой стороны палитры. По приставке
// default- кабинет отличает её от своей иконки владельца (web/src/app/ui/logo.ts, customIcon).
func DefaultIconVersion(p Palette) string {
	return "default-" + strings.TrimPrefix(p.Light.Accent, "#") + "-" + strings.TrimPrefix(p.Light.Bg, "#")
}

// AppIconURL это адрес иконки кабинета с версией: новая иконка или палитра дают новый адрес, и браузер с телефоном
// не берут старую картинку из кэша. Сбой базы: адрес без версии, иконку браузер сверит по ETag.
func (c *Core) AppIconURL(ctx context.Context) string {
	data, at, err := c.store.AppIcon(ctx)
	switch {
	case errors.Is(err, ErrNotFound):
		return appIconPath + "?v=" + DefaultIconVersion(c.Palette())
	case err != nil:
		c.log.Warn("иконка кабинета не прочитана, адрес без версии", "err", err)
		return appIconPath
	}
	return appIconPath + "?v=" + IconVersion(data, at)
}
